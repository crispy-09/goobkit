package mediasource

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net"
	"os"
	"runtime"
	"sort"
	"sync"
	"sync/atomic"
	"time"
)

// Handler carries out what consumers ask a source to do. Every method is called with a context that ends at the
// contract's reply deadline (5 s; getArtwork 10 s; playItems 15 s): a handler that sees it ended must not carry the
// command out afterwards (the consumer has already been told `busy`).
type Handler interface {
	// Command carries out a command (play, pause, togglePlay, next, previous, seek, setShuffle, setRepeat,
	// setVolume, setRate, playQueueItem, playItems, and with their capabilities setLiked, moveQueueItem,
	// removeQueueItem, clearQueue, show). setLiked with a TrackID and the queue edits and playQueueItem with an ItemID
	// must be checked against the source's own current state: return Errorf(CodeStale, …) and do nothing when the
	// track or the item no longer fits. (For setLiked and the queue edits the Source has already refused what
	// doesn't fit what it last published, but only the handler knows the truth between two publishes.) The returned fields are added to the `ok` reply (playItems:
	// PlayItemsReply). Return an *Error to choose the error code.
	Command(ctx context.Context, c Command) (map[string]any, error)
	// Artwork returns the artwork with the source's own id, scaled to fit maxSize (0: the source's choice) and
	// MaxArtworkBytes.
	Artwork(ctx context.Context, id string, maxSize int) (*Artwork, error)
}

// Command is a validated request from a consumer.
type Command struct {
	Type      string
	Position  float64    // seek
	On        bool       // setShuffle
	Mode      string     // setRepeat: off, all, one
	Volume    float64    // setVolume, 0 to 1
	Rate      float64    // setRate
	Index     int        // playQueueItem, moveQueueItem, removeQueueItem
	ItemID    string     // playQueueItem, moveQueueItem, removeQueueItem
	To        int        // moveQueueItem: the index the item ends up at
	Liked     bool       // setLiked
	TrackID   string     // setLiked: "" when the consumer named no track
	Toggle    bool       // show: hide the window instead when it is already in front
	PlayItems *PlayItems // playItems
	Consumer  ConsumerInfo
}

// PlayItem is one item of a playItems request. Only Title is sure to be set.
type PlayItem struct {
	ID       string            `json:"id,omitempty"`
	Title    string            `json:"title"`
	Artist   string            `json:"artist,omitempty"`
	Album    string            `json:"album,omitempty"`
	Duration *float64          `json:"duration,omitempty"`
	External map[string]string `json:"external,omitempty"`
}

// PlayItems is a hand-over request. IDs may be used only when OwnIDs is true (`from` is this source's id).
type PlayItems struct {
	Items    []PlayItem
	From     string
	OwnIDs   bool
	Start    int
	Position float64
	Paused   bool
}

// PlayItemsResult is what a playItems `ok` reply carries.
type PlayItemsResult struct{ Found, Missing, Pending, Started int }

// PlayItemsReply is the reply fields for a playItems result.
func PlayItemsReply(r PlayItemsResult) map[string]any {
	return map[string]any{"found": r.Found, "missing": r.Missing, "pending": r.Pending, "started": r.Started}
}

// Device is another device a consumer can move music to and from (the `devices` request): a phone GoobLink is
// linked to, say. ID is the consumer's own name for it.
type Device struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Kind      string `json:"kind,omitempty"` // "phone", "computer", …; for the icon, grants nothing
	Reachable bool   `json:"reachable"`      // music can be moved to or from it now
	Playing   bool   `json:"playing"`        // it plays something now
}

// OfferedDevice is a device as a source sees it: with the consumer that offered it, and Via, which names that
// consumer's connection for Move.
type OfferedDevice struct {
	Device
	Consumer ConsumerInfo
	Via      string
}

// ConsumerInfo is a connected consumer, as it named itself in `hello` (on macOS its id is verified).
type ConsumerInfo struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// Config describes a source.
type Config struct {
	ID           string // the source id (must fit this program's signing identifier on macOS)
	Name         string // shown in pickers, at most 100 bytes
	Kind         string // library, streaming, system
	Capabilities []string
	Handler      Handler

	Folder    string            // the runtime folder; "" finds it with RuntimeFolder
	Checker   Checker           // nil: SystemChecker
	Consumers map[string]string // allowlist, identifier → name; nil: KnownConsumers
	// ConsumersChanged is called (on its own goroutine) when a consumer has said hello or gone.
	ConsumersChanged func([]ConsumerInfo)
	// DevicesChanged is called (on its own goroutine, one call at a time, with the list as it is then) when a
	// consumer offers other devices or changes them (`devices`, with the `devices` capability), and when a consumer
	// that offered some goes. Source.Devices answers the same at any moment.
	DevicesChanged func([]OfferedDevice)
	Logf           func(format string, args ...any)
	// LevelsListening is called (on its own goroutine, one call at a time, always with the latest value) when the
	// first consumer subscribes to `levels` (true) and when the last one goes or unsubscribes (false). A source
	// with the `levels` capability starts and stops computing sound levels from it. Optional;
	// Source.LevelsWanted answers the same question at any moment.
	LevelsListening func(listening bool)
}

// Source serves one source id. Its methods are safe from any goroutine.
type Source struct {
	cfg     Config
	files   files
	release func()
	ln      *net.UnixListener
	caps    map[string]bool

	ctx         context.Context // cancelled by Close: every handler call's context derives from it
	cancel      context.CancelFunc
	inflight    sync.WaitGroup // handler calls in progress; Close waits for them
	live        atomic.Int32   // connections open, checked or not (at most MaxConnections)
	helloWithin time.Duration

	mu        sync.Mutex
	closed    bool
	conns     map[*conn]bool
	state     State
	haveState bool
	queue     QueueSnapshot
	lyrics    *Lyrics
	stateSent time.Time
	stateWait *time.Timer
	notifyMu  sync.Mutex
	devMu     sync.Mutex
	connSeq   int

	// levels (all guarded by mu)
	levelsBands     int         // the band count of this source, fixed by its first levels message
	levelsLast      time.Time   // when the last levels message went out
	levelsLive      bool        // non-zero levels have gone out since the last all-zero message
	levelsTimer     *time.Timer // a deferred final all-zero message
	levelsListening bool        // someone is subscribed to `levels`
	levelsCalled    bool        // the value LevelsListening was last called with (guarded by lvNotifyMu)
	lvNotifyMu      sync.Mutex
	levelsBad       bool // an invalid levels message was logged already
}

// levelInterval is the least time between two levels messages (a variable so tests can change it). A little over
// 1/30 s, so no window of a second holds more than 30.
var levelInterval = time.Second/LevelsPerSecond + time.Millisecond

// levelSlack is how early a levels message may be and still go out (it then takes the next slot).
const levelSlack = 5 * time.Millisecond

// Serve starts a source: finds the runtime folder, takes the lock, clears its own leftovers, binds the socket, and
// only then writes the descriptor. Close undoes it in the contract's order.
func Serve(cfg Config) (*Source, error) {
	if !ValidID(cfg.ID) {
		return nil, fmt.Errorf("not a valid source id: %q", cfg.ID)
	}
	if cfg.Handler == nil {
		return nil, errors.New("no handler")
	}
	if cfg.Checker == nil {
		cfg.Checker = SystemChecker()
	}
	if cfg.Consumers == nil {
		cfg.Consumers = KnownConsumers
	}
	if cfg.Logf == nil {
		cfg.Logf = func(string, ...any) {}
	}
	cfg.Name = Cut(cfg.Name, capName)
	if err := cfg.Checker.Ready(); err != nil {
		return nil, err
	}
	// A source serves only ids that fit its signing identifier (check 3 as the source sees it), whatever checker
	// it was given. On macOS a program without a signing identity doesn't serve at all (goobdev builds aside).
	if me := OwnSigner(); me.Kind != Unsigned {
		if !Fits(cfg.ID, me.Identifier) {
			return nil, fmt.Errorf("this program is signed as %s and can't serve %s", me.Identifier, cfg.ID)
		}
	} else if runtime.GOOS == "darwin" && !devTrust {
		return nil, ErrNotSigned
	}
	if cfg.Folder == "" {
		f, err := RuntimeFolder()
		if err != nil {
			return nil, err
		}
		cfg.Folder = f
	}
	fl := filesFor(cfg.Folder, cfg.ID)
	if !socketPathOK(fl.sock) {
		return nil, ErrPathTooLong
	}
	release, err := lockFile(fl.lock)
	if err != nil {
		if errors.Is(err, ErrRunning) {
			if other := descriptorID(fl.desc); other != "" && other != cfg.ID {
				return nil, ErrIDClash{Other: other}
			}
		}
		return nil, err
	}
	// With the lock, leftovers under this key are our own, from an earlier run.
	os.Remove(fl.desc)
	os.Remove(fl.sock)
	ln, err := net.ListenUnix("unix", &net.UnixAddr{Name: fl.sock, Net: "unix"})
	if err != nil {
		release()
		return nil, err
	}
	ln.SetUnlinkOnClose(false)
	if err := os.Chmod(fl.sock, 0o600); err != nil {
		ln.Close()
		os.Remove(fl.sock)
		release()
		return nil, err
	}
	s := &Source{cfg: cfg, files: fl, release: release, ln: ln, conns: map[*conn]bool{}, caps: map[string]bool{}}
	s.ctx, s.cancel = context.WithCancel(context.Background())
	s.helloWithin = helloWithin
	for _, c := range cfg.Capabilities {
		s.caps[c] = true
	}
	desc, _ := json.MarshalIndent(map[string]any{
		"contract": Contract, "protocols": Protocols, "id": cfg.ID, "name": cfg.Name, "kind": cfg.Kind,
		"socket": fl.sockNm, "pid": os.Getpid(),
	}, "", "  ")
	if err := writeAtomic(fl.tmp, fl.desc, desc); err != nil {
		ln.Close()
		os.Remove(fl.sock)
		release()
		return nil, err
	}
	go s.accept()
	return s, nil
}

func descriptorID(path string) string {
	data, err := os.ReadFile(path)
	if err != nil || len(data) > MaxDescriptor {
		return ""
	}
	var d struct {
		ID string `json:"id"`
	}
	if json.Unmarshal(data, &d) != nil {
		return ""
	}
	return d.ID
}

// Folder is the runtime folder the source serves in.
func (s *Source) Folder() string { return s.cfg.Folder }

// SocketPath is the source's socket.
func (s *Source) SocketPath() string { return s.files.sock }

// enter starts a handler call; false once the source is closing. Each true is matched by s.inflight.Done().
func (s *Source) enter() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return false
	}
	s.inflight.Add(1)
	return true
}

// Close stops serving: the descriptor goes first, then the socket, then the lock; every consumer is disconnected,
// and Close returns only when no handler call is running any more (their contexts are cancelled), so the owner can
// shut down what the handler uses.
func (s *Source) Close() error {
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return nil
	}
	s.closed = true
	conns := make([]*conn, 0, len(s.conns))
	for c := range s.conns {
		conns = append(conns, c)
	}
	if s.stateWait != nil {
		s.stateWait.Stop()
	}
	if s.levelsTimer != nil {
		s.levelsTimer.Stop()
	}
	s.mu.Unlock()
	os.Remove(s.files.desc)
	s.ln.Close()
	os.Remove(s.files.sock)
	s.release()
	s.cancel()
	for _, c := range conns {
		c.close("source quit")
	}
	s.inflight.Wait()
	return nil
}

func (s *Source) accept() {
	allowed := sortedKeys(s.cfg.Consumers)
	for {
		nc, err := s.ln.AcceptUnix()
		if err != nil {
			if errors.Is(err, net.ErrClosed) {
				return
			}
			var ne net.Error
			if errors.As(err, &ne) && ne.Timeout() {
				continue
			}
			time.Sleep(50 * time.Millisecond)
			continue
		}
		if s.live.Add(1) > MaxConnections {
			s.live.Add(-1)
			s.cfg.Logf("refused a connection: %d are open already", MaxConnections)
			nc.Close()
			continue
		}
		go func() {
			defer s.live.Add(-1)
			// checks 1 and 2, before a single message is read
			peer, err := s.cfg.Checker.Check(nc, allowed)
			if err != nil {
				var r *Refused
				if errors.As(err, &r) && r.UpdatedWhileRunning != "" {
					s.cfg.Logf("refused %s: it was updated while it was running; quit and reopen it", s.cfg.Consumers[r.UpdatedWhileRunning])
				} else {
					s.cfg.Logf("refused a consumer: %v", err)
				}
				nc.Close()
				return
			}
			c := newConn(s, nc, peer)
			s.mu.Lock()
			s.connSeq++
			c.key = fmt.Sprintf("c%d", s.connSeq)
			if s.closed {
				s.mu.Unlock()
				nc.Close()
				return
			}
			s.conns[c] = true
			s.mu.Unlock()
			c.run()
		}()
	}
}

// Consumers lists the consumers that have said hello, sorted by name.
func (s *Source) Consumers() []ConsumerInfo {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.consumersLocked()
}

func (s *Source) consumersLocked() []ConsumerInfo {
	var out []ConsumerInfo
	for c := range s.conns {
		if c.greeted {
			out = append(out, c.consumer)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Name != out[j].Name {
			return out[i].Name < out[j].Name
		}
		return out[i].ID < out[j].ID
	})
	return out
}

func (s *Source) consumersChanged() {
	if s.cfg.ConsumersChanged == nil {
		return
	}
	go func() {
		s.notifyMu.Lock() // one call at a time, each with the list as it is then
		defer s.notifyMu.Unlock()
		s.cfg.ConsumersChanged(s.Consumers())
	}()
}

func (s *Source) drop(c *conn) {
	s.mu.Lock()
	was := s.conns[c] && c.greeted
	offered := s.conns[c] && len(c.devices) > 0
	delete(s.conns, c)
	s.levelsListenersLocked()
	s.mu.Unlock()
	if was {
		s.consumersChanged()
	}
	if offered {
		s.devicesChanged()
	}
}

// Devices lists the devices the connected consumers offer, by consumer name and then in the order each gave.
func (s *Source) Devices() []OfferedDevice {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []OfferedDevice
	for c := range s.conns {
		for _, d := range c.devices {
			out = append(out, OfferedDevice{Device: d, Consumer: c.consumer, Via: c.key})
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Consumer.Name != out[j].Consumer.Name {
			return out[i].Consumer.Name < out[j].Consumer.Name
		}
		return out[i].Via < out[j].Via
	})
	return out
}

// Move asks the consumer behind via to move music between this source and one of its devices: to is MoveToDevice
// (what this source plays goes there) or MoveToSource (what the device plays comes here). Send it only when the
// user asked for it in the source's own window or menu. It fails if that consumer is gone or doesn't offer the
// device; whether the music moved shows in the state that follows.
func (s *Source) Move(via, device, to string) error {
	if to != MoveToDevice && to != MoveToSource {
		return fmt.Errorf("move: to is %q or %q", MoveToDevice, MoveToSource)
	}
	s.mu.Lock()
	var target *conn
	for c := range s.conns {
		if c.key == via {
			for _, d := range c.devices {
				if d.ID == device {
					target = c
				}
			}
		}
	}
	s.mu.Unlock()
	if target == nil {
		return errors.New("move: no consumer offers that device now")
	}
	target.send(map[string]any{"type": "move", "device": device, "to": to})
	return nil
}

func (s *Source) devicesChanged() {
	if s.cfg.DevicesChanged == nil {
		return
	}
	go func() {
		s.devMu.Lock()
		defer s.devMu.Unlock()
		s.cfg.DevicesChanged(s.Devices())
	}()
}

// PublishState sets the state. It reaches consumers at once, or, when one was sent less than 100 ms ago, as the
// latest value 100 ms after that one (the contract's coalescing). Publish on every change that matters, never to
// tick the position.
func (s *Source) PublishState(st State) {
	s.mu.Lock()
	defer s.mu.Unlock()
	wasSound := s.soundLocked()
	s.state = st
	s.haveState = true
	if wasSound && !s.soundLocked() {
		s.levelsStopLocked()
	}
	if s.closed || s.stateWait != nil {
		return // a send is already scheduled; it will carry this value
	}
	wait := StateInterval - time.Since(s.stateSent)
	if wait <= 0 {
		s.broadcastStateLocked()
		return
	}
	s.stateWait = time.AfterFunc(wait, func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		s.stateWait = nil
		if !s.closed {
			s.broadcastStateLocked()
		}
	})
}

func (s *Source) currentStateLocked() State {
	if !s.haveState {
		return State{Playback: Stopped, Rate: 1, PositionAt: NowMs()}.clean(NowMs())
	}
	st := s.state.clean(NowMs())
	if !s.caps[CapLike] && st.Track != nil {
		st.Track.Liked = nil
	}
	return st
}

func (s *Source) stateEventLocked() map[string]any {
	return withType("state", s.currentStateLocked())
}

func (s *Source) broadcastStateLocked() {
	s.stateSent = time.Now()
	msg := encode(s.stateEventLocked())
	for c := range s.conns {
		if c.subscribed("state") {
			c.sendRaw(msg)
		}
	}
}

// PublishQueue sets the whole queue (in play order). Consumers subscribed to `queue` get the new window.
func (s *Source) PublishQueue(q QueueSnapshot) {
	items := make([]Track, len(q.Items))
	for i, t := range q.Items {
		items[i] = t.clean()
		if !s.caps[CapLike] {
			items[i].Liked = nil
		}
	}
	q.Items = items
	s.mu.Lock()
	defer s.mu.Unlock()
	s.queue = q
	msg := encode(s.queue.windowEvent())
	for c := range s.conns {
		if c.subscribed("queue") {
			c.sendRaw(msg)
		}
	}
}

// PublishLyrics sets the current track's lyrics (Lines empty when there are none). Send it on every track change
// and when lyrics arrive late.
func (s *Source) PublishLyrics(l Lyrics) {
	cl := l.clean()
	s.mu.Lock()
	defer s.mu.Unlock()
	s.lyrics = &cl
	msg := encode(cl.event())
	for c := range s.conns {
		if c.subscribed("lyrics") {
			c.sendRaw(msg)
		}
	}
}

// topicEventLocked is the current value of a topic, or nil when there is nothing to send.
func (s *Source) topicEventLocked(topic string) []byte {
	switch topic {
	case "state":
		return encode(s.stateEventLocked())
	case "queue":
		return encode(s.queue.windowEvent())
	case "lyrics":
		if s.lyrics == nil {
			return nil
		}
		return encode(s.lyrics.event())
	}
	return nil
}

// withType turns a struct into a message with `type` set.
func withType(t string, v any) map[string]any {
	data, _ := json.Marshal(v)
	m := map[string]any{}
	json.Unmarshal(data, &m)
	m["type"] = t
	return m
}

func encode(m map[string]any) []byte {
	data, err := json.Marshal(m)
	if err != nil {
		data, _ = json.Marshal(map[string]any{"type": "error", "code": CodeInternal, "message": "Couldn't encode a message"})
	}
	return append(data, '\n')
}

var _ = fs.ErrNotExist

// staleCheck checks setLiked and the queue edits against what the source last published: a request that names a
// track or item that isn't there is `stale`, and an edit's `to` outside the queue is `invalid`. (The handler still
// checks against its own state.) Nil when the command may go on.
func (s *Source) staleCheck(cmd Command) *Error {
	s.mu.Lock()
	defer s.mu.Unlock()
	switch cmd.Type {
	case "setLiked":
		if cmd.TrackID == "" {
			return nil
		}
		st := s.currentStateLocked()
		if st.Track == nil || st.Track.ID != Cut(cmd.TrackID, capID) {
			return Errorf(CodeStale, "That track isn't playing any more")
		}
	case "moveQueueItem", "removeQueueItem":
		items := s.queue.Items
		if cmd.Index >= len(items) || items[cmd.Index].ID != Cut(cmd.ItemID, capID) {
			return Errorf(CodeStale, "The queue has changed")
		}
		if cmd.Type == "moveQueueItem" && cmd.To >= len(items) {
			return Errorf(CodeInvalid, "to is an index in the queue")
		}
	}
	return nil
}
