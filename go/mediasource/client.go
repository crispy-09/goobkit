package mediasource

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"time"
)

// Descriptor is a source's descriptor file.
type Descriptor struct {
	Contract  string `json:"contract"`
	Protocols []int  `json:"protocols"`
	ID        string `json:"id"`
	Name      string `json:"name"`
	Kind      string `json:"kind"`
	Socket    string `json:"socket"`
	PID       int    `json:"pid"`
}

// ReadDescriptor reads and checks the descriptor of id in folder by the contract's rules (valid JSON, at most
// 64 KiB, the contract, a valid id whose key is the file name, socket <key>.sock, a non-empty protocols list).
func ReadDescriptor(folder, id string) (*Descriptor, error) {
	fl := filesFor(folder, id)
	fi, err := os.Lstat(fl.desc)
	if err != nil {
		return nil, err
	}
	if fi.Size() > MaxDescriptor || !fi.Mode().IsRegular() {
		return nil, errors.New("descriptor too large or not a file")
	}
	data, err := os.ReadFile(fl.desc)
	if err != nil {
		return nil, err
	}
	var d Descriptor
	if err := json.Unmarshal(data, &d); err != nil {
		return nil, err
	}
	if d.Contract != Contract || !ValidID(d.ID) || d.ID != id || Key(d.ID) != fl.key || d.Socket != fl.sockNm || len(d.Protocols) == 0 {
		return nil, errors.New("descriptor doesn't follow the contract")
	}
	return &d, nil
}

// Welcome is a source's welcome.
type Welcome struct {
	Protocol     int          `json:"protocol"`
	Source       ConsumerInfo `json:"source"`
	Kind         string       `json:"-"`
	Capabilities []string     `json:"capabilities"`
}

// Client is a consumer's connection to one source. It is a small consumer for tests and tools; it doesn't
// reconnect.
type Client struct {
	nc      *net.UnixConn
	mu      sync.Mutex
	next    int
	waiting map[int]chan map[string]any
	events  chan map[string]any
	levels  chan Levels
	done    chan struct{}
	err     error

	lvBands int // the band count of this connection's levels, fixed by the first valid message
}

// Levels is a `levels` message: At is when this sound reaches the output (Unix ms, as positionAt), Bands holds
// 8 to 64 values from low to high frequency, each 0 to 1. A message of all zeros means the sound stopped.
type Levels struct {
	At    int64
	Bands []float64
}

// Has says whether the source declared the capability.
func (w *Welcome) Has(capability string) bool { return slices.Contains(w.Capabilities, capability) }

// Dial connects to the source id in folder as consumer me: checks 1 and 2 (with checker, against allowed
// signing identifiers; none given means id itself), hello, and check 3 on the welcome.
func Dial(ctx context.Context, folder, id string, checker Checker, allowed []string, me ConsumerInfo) (*Client, *Welcome, error) {
	if len(allowed) == 0 {
		// the known sources (and in goobdev builds the development ones); a source signed as one of them, or below
		// one ("dev.goob.music.x"), passes check 2, and check 3 then holds its welcome to that identifier
		allowed = sortedKeys(KnownSources)
		if devTrust {
			allowed = append(allowed, sortedKeys(DevSources)...)
		}
	}
	if err := checker.Ready(); err != nil {
		return nil, nil, err
	}
	d, err := ReadDescriptor(folder, id)
	if err != nil {
		return nil, nil, err
	}
	if !slices.ContainsFunc(d.Protocols, func(p int) bool { return slices.Contains(Protocols, p) }) {
		return nil, nil, errors.New(d.Name + " speaks another version of the protocol")
	}
	var dl net.Dialer
	raw, err := dl.DialContext(ctx, "unix", filepath.Join(folder, d.Socket))
	if err != nil {
		return nil, nil, err
	}
	nc := raw.(*net.UnixConn)
	peer, err := checker.Check(nc, allowed)
	if err != nil {
		nc.Close()
		return nil, nil, err
	}
	c := &Client{nc: nc, waiting: map[int]chan map[string]any{}, events: make(chan map[string]any, 256), levels: make(chan Levels, 4), done: make(chan struct{})}
	go c.read()
	r, err := c.Request(ctx, map[string]any{"type": "hello", "protocols": Protocols, "consumer": me})
	if err != nil {
		c.Close()
		return nil, nil, err
	}
	if r["type"] != "welcome" {
		c.Close()
		return nil, nil, fmt.Errorf("refused: %v %v", r["code"], r["message"])
	}
	data, _ := json.Marshal(r)
	var w Welcome
	json.Unmarshal(data, &w)
	if src, ok := r["source"].(map[string]any); ok {
		w.Kind, _ = src["kind"].(string)
	}
	// check 3
	if w.Source.ID != d.ID || (peer.Identifier != "" && !Fits(w.Source.ID, peer.Identifier)) {
		c.Close()
		return nil, nil, errors.New("doesn't match its signature")
	}
	if !slices.Contains(Protocols, w.Protocol) {
		c.Close()
		return nil, nil, errors.New("chose a protocol this consumer doesn't speak")
	}
	return c, &w, nil
}

func (c *Client) read() {
	r := bufio.NewReaderSize(c.nc, 64<<10)
	defer func() {
		c.mu.Lock()
		for id, ch := range c.waiting {
			close(ch)
			delete(c.waiting, id)
		}
		c.mu.Unlock()
		close(c.events)
		close(c.levels)
		close(c.done)
	}()
	for {
		line, err := readLine(r)
		if err != nil {
			c.err = err
			return
		}
		var m map[string]any
		if json.Unmarshal(line, &m) != nil {
			c.err = errors.New("the source sent a line that isn't JSON")
			c.nc.Close()
			return
		}
		if re, ok := m["re"].(float64); ok {
			c.mu.Lock()
			ch := c.waiting[int(re)]
			delete(c.waiting, int(re))
			c.mu.Unlock()
			if ch != nil {
				ch <- m
			}
			continue
		}
		if m["type"] == "levels" {
			if l, ok := c.checkLevels(m); ok {
				select {
				case c.levels <- l: // the display wants the newest: a full channel drops this one
				default:
				}
			}
			continue
		}
		select {
		case c.events <- m:
		default: // a test that doesn't read its events drops them
		}
	}
}

// Request sends a request (an id is added) and waits for its reply.
func (c *Client) Request(ctx context.Context, m map[string]any) (map[string]any, error) {
	c.mu.Lock()
	c.next++
	id := c.next
	ch := make(chan map[string]any, 1)
	c.waiting[id] = ch
	c.mu.Unlock()
	body := map[string]any{}
	for k, v := range m {
		body[k] = v
	}
	body["id"] = id
	data, _ := json.Marshal(body)
	c.nc.SetWriteDeadline(time.Now().Add(5 * time.Second))
	if _, err := c.nc.Write(append(data, '\n')); err != nil {
		return nil, err
	}
	select {
	case r, ok := <-ch:
		if !ok {
			return nil, errClosed
		}
		return r, nil
	case <-ctx.Done():
		c.mu.Lock()
		delete(c.waiting, id)
		c.mu.Unlock()
		return nil, ctx.Err()
	}
}

// WriteRaw sends a line as it is (tests of broken input).
func (c *Client) WriteRaw(line []byte) error {
	_, err := c.nc.Write(line)
	return err
}

// Events are the pushed messages (state, queue, lyrics); closed when the connection ends.
func (c *Client) Events() <-chan map[string]any { return c.events }

// Done is closed when the connection has ended.
func (c *Client) Done() <-chan struct{} { return c.done }

// Close ends the connection.
func (c *Client) Close() error { return c.nc.Close() }

// Levels are the `levels` messages (after Subscribe with "levels"), checked: at least 8 and at most 64 bands, the
// same number every time on this connection, values clamped to 0–1; others are dropped. A consumer that falls behind
// loses messages here rather than the connection: the channel holds a few. Closed when the connection ends.
func (c *Client) Levels() <-chan Levels { return c.levels }

func (c *Client) checkLevels(m map[string]any) (Levels, bool) {
	raw, ok := m["bands"].([]any)
	at, okAt := m["at"].(float64)
	if !ok || !okAt || len(raw) < LevelsMin || len(raw) > LevelsMax || (c.lvBands != 0 && c.lvBands != len(raw)) {
		return Levels{}, false
	}
	l := Levels{At: int64(at), Bands: make([]float64, len(raw))}
	for i, v := range raw {
		f, ok := v.(float64)
		if !ok {
			return Levels{}, false
		}
		l.Bands[i] = clamp01(f)
	}
	c.lvBands = len(raw)
	return l, true
}

// Silent says whether every band is 0: the final message when sound stops.
func (l Levels) Silent() bool {
	for _, b := range l.Bands {
		if b != 0 {
			return false
		}
	}
	return true
}

// Subscribe sets the topics (replacing the earlier set, as the contract says), e.g. "state", "queue", "levels".
func (c *Client) Subscribe(ctx context.Context, topics ...string) error {
	if topics == nil {
		topics = []string{}
	}
	return c.do(ctx, map[string]any{"type": "subscribe", "topics": topics})
}

// SetLiked likes or unlikes the playing track. trackID may be "" (no check); otherwise an *Error with code
// CodeStale comes back when that track isn't playing any more.
func (c *Client) SetLiked(ctx context.Context, liked bool, trackID string) error {
	m := map[string]any{"type": "setLiked", "liked": liked}
	if trackID != "" {
		m["trackId"] = trackID
	}
	return c.do(ctx, m)
}

// MoveQueueItem moves the item at index (whose id the consumer saw as itemID) so that it ends at index to.
// *Error CodeStale when the queue no longer has that item there.
func (c *Client) MoveQueueItem(ctx context.Context, index int, itemID string, to int) error {
	return c.do(ctx, map[string]any{"type": "moveQueueItem", "index": index, "itemId": itemID, "to": to})
}

// RemoveQueueItem removes the item at index, with the same check.
func (c *Client) RemoveQueueItem(ctx context.Context, index int, itemID string) error {
	return c.do(ctx, map[string]any{"type": "removeQueueItem", "index": index, "itemId": itemID})
}

// ClearQueue removes everything after the playing item.
func (c *Client) ClearQueue(ctx context.Context) error {
	return c.do(ctx, map[string]any{"type": "clearQueue"})
}

// Show asks the source to bring its own window to the front (capability `show`). Only on the user's action.
func (c *Client) Show(ctx context.Context) error {
	return c.do(ctx, map[string]any{"type": "show"})
}

// ToggleShow asks the source to bring its window to the front, or to hide it when it is already in front
// (`show` with `toggle`). Only on the user's action. A source from before `toggle` shows the window either way.
func (c *Client) ToggleShow(ctx context.Context) error {
	return c.do(ctx, map[string]any{"type": "show", "toggle": true})
}

// do sends a request and turns an error reply into an *Error (check Code against the Code constants).
func (c *Client) do(ctx context.Context, m map[string]any) error {
	r, err := c.Request(ctx, m)
	if err != nil {
		return err
	}
	if r["type"] == "error" {
		code, _ := r["code"].(string)
		msg, _ := r["message"].(string)
		return &Error{Code: code, Message: msg}
	}
	return nil
}

// OfferDevices tells the source which other devices this consumer can move music to and from (`devices`, when the
// welcome lists the `devices` capability), replacing what it offered before; nil or empty withdraws them.
func (c *Client) OfferDevices(ctx context.Context, devices []Device) error {
	if devices == nil {
		devices = []Device{}
	}
	return c.do(ctx, map[string]any{"type": "devices", "devices": devices})
}

// Move is a source's `move` event: the user asked, in the source's window, for music to move between the source
// and the consumer's device (To: MoveToDevice or MoveToSource).
type Move struct {
	Device string
	To     string
}

// ParseMove reads a `move` event from Events; ok is false for any other message or a malformed one.
func ParseMove(ev map[string]any) (Move, bool) {
	if ev["type"] != "move" {
		return Move{}, false
	}
	d, _ := ev["device"].(string)
	to, _ := ev["to"].(string)
	if d == "" || (to != MoveToDevice && to != MoveToSource) {
		return Move{}, false
	}
	return Move{Device: d, To: to}, true
}
