package mediasource

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"math"
	"net"
	"runtime"
	"sync"
	"time"
)

// conn is one consumer's connection. Everything is kept per connection: agreed version, topics, replies owed and
// the backlog of unsent messages.
type conn struct {
	s    *Source
	nc   *net.UnixConn
	peer Peer

	out       chan []byte // the backlog: a consumer more than MaxBehind messages behind is disconnected
	done      chan struct{}
	closeOnce sync.Once
	cmds      chan func() // commands, carried out one at a time in the order they arrived
	artwork   chan struct{}

	// guarded by s.mu
	greeted  bool
	protocol int
	topics   map[string]bool
	consumer ConsumerInfo
	devices  []Device // what this consumer offered (`devices`)
	key      string   // names this connection in OfferedDevice.Via
}

func newConn(s *Source, nc *net.UnixConn, peer Peer) *conn {
	return &conn{s: s, nc: nc, peer: peer, out: make(chan []byte, MaxBehind), done: make(chan struct{}),
		cmds: make(chan func(), MaxBehind), artwork: make(chan struct{}, 4), topics: map[string]bool{}}
}

// subscribed is called with s.mu held.
func (c *conn) subscribed(topic string) bool { return c.greeted && c.topics[topic] }

// sendRaw queues one encoded line. Never blocks: a full backlog disconnects the consumer.
func (c *conn) sendRaw(line []byte) {
	select {
	case <-c.done:
	case c.out <- line:
	default:
		go c.close("fell more than 64 messages behind")
	}
}

func (c *conn) send(m map[string]any) { c.sendRaw(encode(m)) }

// sendDroppable queues a line only when nothing else waits for this consumer; otherwise it is dropped. It never
// disconnects and never fills the backlog (levels).
func (c *conn) sendDroppable(line []byte) {
	if len(c.out) > 0 {
		return
	}
	select {
	case <-c.done:
	case c.out <- line:
	default:
	}
}

func (c *conn) close(why string) {
	c.closeOnce.Do(func() {
		close(c.done)
		c.nc.Close()
		c.s.mu.Lock()
		name := c.consumer.Name
		c.s.mu.Unlock()
		c.s.cfg.Logf("consumer %q disconnected: %s", name, why)
		c.s.drop(c)
	})
}

// helloWithin is HelloWithin (a variable so tests can shorten it).
var helloWithin = HelloWithin

func (c *conn) run() {
	go c.writer()
	go c.commands()
	hello := time.AfterFunc(c.s.helloWithin, func() {
		c.s.mu.Lock()
		greeted := c.greeted
		c.s.mu.Unlock()
		if !greeted {
			c.close("sent no hello")
		}
	})
	defer hello.Stop()
	err := c.reader()
	switch {
	case errors.Is(err, errRefused):
		// the refusal is queued: the writer closes the connection once it has gone out
		select {
		case c.out <- nil:
		default:
			c.close("refused")
		}
		select {
		case <-c.done:
		case <-time.After(2 * time.Second):
			c.close("refused")
		}
	case err != nil && !errors.Is(err, io.EOF) && !errors.Is(err, net.ErrClosed):
		c.close(err.Error())
	default:
		c.close("closed the connection")
	}
}

var errRefused = errors.New("refused")

func (c *conn) writer() {
	w := bufio.NewWriter(c.nc)
	for {
		select {
		case <-c.done:
			return
		case line := <-c.out:
			if line == nil { // what was queued before has been written: close
				w.Flush()
				c.close("refused")
				return
			}
			c.nc.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if _, err := w.Write(line); err != nil {
				c.close("write failed")
				return
			}
			// flush when nothing else is waiting, so bursts go out together
			if len(c.out) == 0 {
				if err := w.Flush(); err != nil {
					c.close("write failed")
					return
				}
			}
		}
	}
}

func (c *conn) commands() {
	for {
		select {
		case <-c.done:
			return
		case f := <-c.cmds:
			f()
		}
	}
}

var errTooLong = errors.New("a line longer than 1 MiB")

// readLine reads one line of at most MaxLine bytes. A longer one is an error, without reading the rest of it.
func readLine(r *bufio.Reader) ([]byte, error) {
	var buf []byte
	for {
		frag, err := r.ReadSlice('\n')
		if len(buf)+len(frag) > MaxLine+1 {
			return nil, errTooLong
		}
		buf = append(buf, frag...)
		if err == nil {
			return buf[:len(buf)-1], nil
		}
		if !errors.Is(err, bufio.ErrBufferFull) {
			if err == io.EOF && len(buf) > 0 {
				return nil, io.ErrUnexpectedEOF
			}
			return nil, err
		}
	}
}

func (c *conn) reader() error {
	r := bufio.NewReaderSize(c.nc, 64<<10)
	for {
		line, err := readLine(r)
		if err != nil {
			return err
		}
		if len(bytes.TrimSpace(line)) == 0 {
			continue
		}
		// a line that isn't a JSON object with a string `type` closes the connection
		var m map[string]json.RawMessage
		if json.Unmarshal(line, &m) != nil || m == nil {
			return errors.New("sent a line that isn't a JSON object")
		}
		var typ string
		if raw, ok := m["type"]; !ok || json.Unmarshal(raw, &typ) != nil || typ == "" {
			return errors.New("sent a message without a type")
		}
		if !c.handle(typ, m) {
			return errRefused
		}
	}
}

// msgID returns the message's id when it is a string or a number, else nil (an event).
func msgID(m map[string]json.RawMessage) json.RawMessage {
	raw, ok := m["id"]
	if !ok {
		return nil
	}
	var v any
	if json.Unmarshal(raw, &v) != nil {
		return nil
	}
	switch v.(type) {
	case string, float64:
		return raw
	}
	return nil
}

func reply(id json.RawMessage, body map[string]any) map[string]any {
	body["re"] = id
	return body
}

func errReply(id json.RawMessage, code, message string) map[string]any {
	return reply(id, map[string]any{"type": "error", "code": code, "message": message})
}

// handle deals with one message; false means close the connection.
func (c *conn) handle(typ string, m map[string]json.RawMessage) bool {
	id := msgID(m)
	s := c.s
	s.mu.Lock()
	greeted := c.greeted
	s.mu.Unlock()

	if !greeted {
		if typ != "hello" {
			e := map[string]any{"type": "error", "code": CodeProtocol, "message": "Say hello first"}
			if id != nil {
				e["re"] = id
			}
			c.send(e)
			return false
		}
		return c.hello(id, m)
	}
	if id == nil {
		return true // an event from a consumer, or a request without a usable id: nothing answers it
	}
	switch typ {
	case "hello":
		c.send(errReply(id, CodeProtocol, "Already said hello"))
	case "subscribe":
		c.subscribe(id, m)
	case "ping":
		c.send(reply(id, map[string]any{"type": "ok"}))
	case "getState":
		s.mu.Lock()
		st := s.stateEventLocked()
		s.mu.Unlock()
		c.send(reply(id, st))
	case "getQueue":
		if !s.caps[CapQueue] {
			c.send(errReply(id, CodeUnsupported, "This source has no queue"))
			return true
		}
		off, okO := optInt(m, "offset", 0)
		lim, okL := optInt(m, "limit", MaxQueueWindow)
		if !okO || !okL || off < 0 || lim < 0 {
			c.send(errReply(id, CodeInvalid, "offset and limit are whole numbers"))
			return true
		}
		s.mu.Lock()
		q := s.queue.page(off, lim)
		s.mu.Unlock()
		c.send(reply(id, q))
	case "getArtwork":
		c.getArtwork(id, m)
	case "devices":
		c.offerDevices(id, m)
	default:
		cmd, need, err := parseCommand(typ, m)
		if err != nil {
			var e *Error
			errors.As(err, &e)
			c.send(errReply(id, e.Code, e.Message))
			return true
		}
		for _, n := range need {
			if !s.caps[n] {
				c.send(errReply(id, CodeUnsupported, "This source can't do that"))
				return true
			}
		}
		if e := s.staleCheck(cmd); e != nil {
			c.send(errReply(id, e.Code, e.Message))
			return true
		}
		if cmd.PlayItems != nil {
			cmd.PlayItems.OwnIDs = cmd.PlayItems.From == s.cfg.ID
		}
		s.mu.Lock()
		cmd.Consumer = c.consumer
		s.mu.Unlock()
		c.command(id, cmd)
	}
	return true
}

// deadlineFor is the contract's reply time for a request (a variable so tests can shorten it).
var deadlineFor = func(typ string) time.Duration {
	switch typ {
	case "getArtwork":
		return 10 * time.Second
	case "playItems":
		return 15 * time.Second
	}
	return defaultReplyLimit
}

// command queues cmd behind earlier commands and replies when it is done, or `busy` at the deadline.
func (c *conn) command(id json.RawMessage, cmd Command) {
	ctx, cancel := context.WithTimeout(c.s.ctx, deadlineFor(cmd.Type))
	result := make(chan map[string]any, 1)
	job := func() {
		if ctx.Err() != nil {
			return // it waited too long behind other commands; the consumer was told busy
		}
		if !c.s.enter() {
			return
		}
		defer c.s.inflight.Done()
		fields, err := c.s.cfg.Handler.Command(ctx, cmd)
		result <- answer(id, fields, err)
	}
	select {
	case c.cmds <- job:
	default:
		cancel()
		c.send(errReply(id, CodeBusy, "Too many commands at once"))
		return
	}
	go func() {
		defer cancel()
		select {
		case r := <-result:
			c.send(r)
		case <-ctx.Done():
			c.send(errReply(id, CodeBusy, "That took too long"))
		case <-c.done:
		}
	}()
}

func answer(id json.RawMessage, fields map[string]any, err error) map[string]any {
	if err != nil {
		var e *Error
		if errors.As(err, &e) {
			return errReply(id, e.Code, e.Message)
		}
		return errReply(id, CodeInternal, "Something went wrong")
	}
	body := map[string]any{"type": "ok"}
	for k, v := range fields {
		if k != "type" && k != "re" {
			body[k] = v
		}
	}
	return reply(id, body)
}

func (c *conn) getArtwork(id json.RawMessage, m map[string]json.RawMessage) {
	if !c.s.caps[CapArtwork] {
		c.send(errReply(id, CodeUnsupported, "This source has no artwork"))
		return
	}
	art, ok := str(m, "artworkId")
	size, okS := optInt(m, "maxSize", 0)
	if !ok || art == "" || !okS || size < 0 {
		c.send(errReply(id, CodeInvalid, "artworkId is needed"))
		return
	}
	select {
	case c.artwork <- struct{}{}:
	default:
		c.send(errReply(id, CodeBusy, "Too many artwork requests at once"))
		return
	}
	go func() {
		defer func() { <-c.artwork }()
		ctx, cancel := context.WithTimeout(c.s.ctx, deadlineFor("getArtwork"))
		defer cancel()
		result := make(chan map[string]any, 1)
		if !c.s.enter() {
			return
		}
		go func() {
			defer c.s.inflight.Done()
			a, err := c.s.cfg.Handler.Artwork(ctx, art, size)
			switch {
			case err != nil:
				result <- answer(id, nil, err)
			case a == nil || len(a.Data) == 0:
				result <- errReply(id, CodeNotFound, "No such artwork")
			case len(a.Data) > MaxArtworkBytes:
				result <- errReply(id, CodeInternal, "The artwork is too large")
			default:
				result <- reply(id, map[string]any{"type": "artwork", "mime": a.Mime, "width": a.Width,
					"height": a.Height, "data": a.Data}) // []byte encodes as base64
			}
		}()
		select {
		case r := <-result:
			c.send(r)
		case <-ctx.Done():
			c.send(errReply(id, CodeBusy, "The artwork took too long"))
		case <-c.done:
		}
	}()
}

// hello validates the handshake and replies welcome, or refuses (false: close).
func (c *conn) hello(id json.RawMessage, m map[string]json.RawMessage) bool {
	s := c.s
	var protos []json.Number
	var consumer struct {
		ID   *string `json:"id"`
		Name *string `json:"name"`
	}
	usable := id != nil
	if raw, ok := m["protocols"]; ok {
		dec := json.NewDecoder(bytes.NewReader(raw))
		dec.UseNumber()
		if dec.Decode(&protos) != nil {
			usable = false
		}
	}
	list := map[int]bool{}
	for _, p := range protos {
		n, err := p.Int64()
		if err != nil || n < 1 || n > math.MaxInt32 || list[int(n)] {
			usable = false
			break
		}
		list[int(n)] = true
	}
	if len(list) == 0 {
		usable = false
	}
	if raw, ok := m["consumer"]; !ok || json.Unmarshal(raw, &consumer) != nil || consumer.ID == nil || consumer.Name == nil || !ValidID(*consumer.ID) {
		usable = false
	}
	if !usable {
		e := map[string]any{"type": "error", "code": CodeInvalid, "message": "hello needs a list of protocols and a consumer with id and name"}
		if id != nil {
			e["re"] = id
		}
		c.send(e)
		return false
	}
	// consumer.id is verified wherever the system gives an identifier (macOS): it must fit the identifier the
	// signature check found. On macOS a peer without one is only possible in goobdev builds.
	if c.peer.Identifier != "" && !Fits(*consumer.ID, c.peer.Identifier) {
		c.send(errReply(id, CodeDenied, "consumer.id isn't the identifier this program is signed with"))
		return false
	}
	if c.peer.Identifier == "" && runtime.GOOS == "darwin" && !devTrust {
		c.send(errReply(id, CodeDenied, "This program's signature couldn't be checked"))
		return false
	}
	chosen := 0
	for _, p := range Protocols {
		if list[p] && p > chosen {
			chosen = p
		}
	}
	if chosen == 0 {
		c.send(reply(id, map[string]any{"type": "error", "code": CodeProtocol,
			"message": "This source speaks another version of the protocol", "supported": Protocols}))
		return false
	}
	caps := s.cfg.Capabilities
	if caps == nil {
		caps = []string{}
	}
	s.mu.Lock()
	c.greeted = true
	c.protocol = chosen
	c.consumer = ConsumerInfo{ID: *consumer.ID, Name: Cut(*consumer.Name, capName)}
	c.send(reply(id, map[string]any{"type": "welcome", "protocol": chosen,
		"source":       map[string]any{"id": s.cfg.ID, "name": s.cfg.Name, "kind": s.cfg.Kind},
		"capabilities": caps}))
	s.mu.Unlock()
	s.consumersChanged()
	return true
}

// subscribe replaces the set of topics; topics newly in the set get their current value at once.
func (c *conn) subscribe(id json.RawMessage, m map[string]json.RawMessage) {
	var topics []string
	raw, ok := m["topics"]
	if !ok || json.Unmarshal(raw, &topics) != nil || topics == nil && string(raw) != "[]" {
		c.send(errReply(id, CodeInvalid, "topics must be a list of names"))
		return
	}
	s := c.s
	need := map[string]string{"state": "", "queue": CapQueue, "lyrics": CapLyrics, "levels": CapLevels}
	for _, t := range topics {
		capName, known := need[t]
		if !known || (capName != "" && !s.caps[capName]) {
			c.send(errReply(id, CodeUnsupported, "No topic "+Cut(t, 40)))
			return
		}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	next := map[string]bool{}
	for _, t := range topics {
		next[t] = true
	}
	var added []string
	for _, t := range []string{"state", "queue", "lyrics"} {
		if next[t] && !c.topics[t] {
			added = append(added, t)
		}
	}
	c.topics = next
	defer s.levelsListenersLocked()
	c.send(reply(id, map[string]any{"type": "ok"}))
	for _, t := range added {
		if line := s.topicEventLocked(t); line != nil {
			c.sendRaw(line)
		}
	}
}

// parseCommand validates a command's fields; need lists the capabilities it requires.
func parseCommand(typ string, m map[string]json.RawMessage) (Command, []string, error) {
	cmd := Command{Type: typ}
	bad := func(msg string) (Command, []string, error) { return cmd, nil, Errorf(CodeInvalid, msg) }
	switch typ {
	case "play":
		return cmd, []string{CapPlay}, nil
	case "pause":
		return cmd, []string{CapPause}, nil
	case "togglePlay":
		return cmd, []string{CapPlay, CapPause}, nil
	case "next":
		return cmd, []string{CapNext}, nil
	case "previous":
		return cmd, []string{CapPrevious}, nil
	case "seek":
		p, ok := num(m, "position")
		if !ok {
			return bad("position is needed, in seconds")
		}
		cmd.Position = math.Max(0, p)
		return cmd, []string{CapSeek}, nil
	case "setShuffle":
		b, ok := boolean(m, "on")
		if !ok {
			return bad("on is needed")
		}
		cmd.On = b
		return cmd, []string{CapShuffle}, nil
	case "setRepeat":
		s, ok := str(m, "mode")
		if !ok || (s != "off" && s != "all" && s != "one") {
			return bad("mode is off, all or one")
		}
		cmd.Mode = s
		return cmd, []string{CapRepeat}, nil
	case "setVolume":
		v, ok := num(m, "volume")
		if !ok || v < 0 || v > 1 {
			return bad("volume is from 0 to 1")
		}
		cmd.Volume = v
		return cmd, []string{CapVolume}, nil
	case "setRate":
		v, ok := num(m, "rate")
		if !ok || v <= 0 || v > 16 {
			return bad("rate must be a positive number")
		}
		cmd.Rate = v
		return cmd, []string{CapRate}, nil
	case "playQueueItem":
		i, okI := optInt(m, "index", -1)
		item, okS := str(m, "itemId")
		if !okI || i < 0 || !okS {
			return bad("index and itemId are needed")
		}
		cmd.Index, cmd.ItemID = i, item
		return cmd, []string{CapQueue}, nil
	case "setLiked":
		b, ok := boolean(m, "liked")
		if !ok {
			return bad("liked is true or false")
		}
		cmd.Liked = b
		if _, has := m["trackId"]; has {
			t, ok := str(m, "trackId")
			if !ok || t == "" {
				return bad("trackId is a track id")
			}
			cmd.TrackID = t
		}
		return cmd, []string{CapLike}, nil
	case "moveQueueItem", "removeQueueItem":
		i, okI := optInt(m, "index", -1)
		item, okS := str(m, "itemId")
		if !okI || i < 0 || !okS {
			return bad("index and itemId are needed")
		}
		cmd.Index, cmd.ItemID = i, item
		if typ == "moveQueueItem" {
			to, okT := optInt(m, "to", -1)
			if _, has := m["to"]; !has || !okT || to < 0 {
				return bad("to is an index in the queue")
			}
			cmd.To = to
		}
		return cmd, []string{CapQueueEdit, CapQueue}, nil
	case "clearQueue":
		return cmd, []string{CapQueueEdit, CapQueue}, nil
	case "show":
		if _, has := m["toggle"]; has {
			b, ok := boolean(m, "toggle")
			if !ok {
				return bad("toggle is true or false")
			}
			cmd.Toggle = b
		}
		return cmd, []string{CapShow}, nil
	case "playItems":
		p, err := parsePlayItems(m)
		if err != nil {
			return bad(err.Error())
		}
		cmd.PlayItems = p
		return cmd, []string{CapPlayItems}, nil
	}
	return cmd, nil, Errorf(CodeUnsupported, "Not supported by this source")
}

func parsePlayItems(m map[string]json.RawMessage) (*PlayItems, error) {
	var items []json.RawMessage
	if raw, ok := m["items"]; !ok || json.Unmarshal(raw, &items) != nil || len(items) < 1 || len(items) > MaxPlayItems {
		return nil, errors.New("items: 1 to 200 tracks, each with a title")
	}
	p := &PlayItems{Items: make([]PlayItem, len(items))}
	for i, raw := range items {
		var it PlayItem
		var probe map[string]json.RawMessage
		if json.Unmarshal(raw, &probe) != nil || json.Unmarshal(raw, &it) != nil || it.Title == "" {
			return nil, errors.New("items: 1 to 200 tracks, each with a title")
		}
		it.ID = Cut(it.ID, capID)
		it.Title = Cut(it.Title, capText)
		it.Artist = Cut(it.Artist, capText)
		it.Album = Cut(it.Album, capText)
		p.Items[i] = it
	}
	start, ok := optInt(m, "start", -1)
	if !ok || start < 0 || start >= len(items) {
		return nil, errors.New("start is the index of an item")
	}
	p.Start = start
	if _, has := m["position"]; has {
		pos, ok := num(m, "position")
		if !ok {
			return nil, errors.New("position is in seconds")
		}
		p.Position = math.Max(0, pos)
	}
	if _, has := m["paused"]; has {
		b, ok := boolean(m, "paused")
		if !ok {
			return nil, errors.New("paused is true or false")
		}
		p.Paused = b
	}
	if _, has := m["from"]; has {
		f, ok := str(m, "from")
		if !ok {
			return nil, errors.New("from is a source id")
		}
		p.From = f
	}
	return p, nil
}

func num(m map[string]json.RawMessage, k string) (float64, bool) {
	raw, ok := m[k]
	if !ok {
		return 0, false
	}
	var f float64
	if json.Unmarshal(raw, &f) != nil || math.IsNaN(f) || math.IsInf(f, 0) {
		return 0, false
	}
	return f, true
}

// optInt reads a whole number; absent gives def. A fractional or non-number value is not ok.
func optInt(m map[string]json.RawMessage, k string, def int) (int, bool) {
	if _, has := m[k]; !has {
		return def, true
	}
	f, ok := num(m, k)
	if !ok || f != math.Trunc(f) || math.Abs(f) > math.MaxInt32 {
		return 0, false
	}
	return int(f), true
}

func str(m map[string]json.RawMessage, k string) (string, bool) {
	raw, ok := m[k]
	if !ok {
		return "", false
	}
	var s string
	if json.Unmarshal(raw, &s) != nil {
		return "", false
	}
	return s, true
}

func boolean(m map[string]json.RawMessage, k string) (bool, bool) {
	raw, ok := m[k]
	if !ok {
		return false, false
	}
	var b bool
	if json.Unmarshal(raw, &b) != nil {
		return false, false
	}
	return b, true
}

// offerDevices takes a consumer's `devices` request: the devices it can move music to and from, replacing what it
// offered before.
func (c *conn) offerDevices(id json.RawMessage, m map[string]json.RawMessage) {
	s := c.s
	if !s.caps[CapDevices] {
		c.send(errReply(id, CodeUnsupported, "This source doesn't show other devices"))
		return
	}
	var raw []struct {
		ID        *string `json:"id"`
		Name      *string `json:"name"`
		Kind      string  `json:"kind"`
		Reachable *bool   `json:"reachable"`
		Playing   bool    `json:"playing"`
	}
	v, ok := m["devices"]
	if !ok || json.Unmarshal(v, &raw) != nil || len(raw) > MaxDevices {
		c.send(errReply(id, CodeInvalid, "devices is a list of at most 8 devices"))
		return
	}
	list := make([]Device, 0, len(raw))
	seen := map[string]bool{}
	for _, d := range raw {
		if d.ID == nil || *d.ID == "" || len(*d.ID) > capID || seen[*d.ID] || d.Name == nil || d.Reachable == nil {
			c.send(errReply(id, CodeInvalid, "each device needs a distinct id, a name and reachable"))
			return
		}
		seen[*d.ID] = true
		list = append(list, Device{ID: *d.ID, Name: Cut(*d.Name, capName), Kind: Cut(d.Kind, capName), Reachable: *d.Reachable, Playing: d.Playing})
	}
	s.mu.Lock()
	c.devices = list
	s.mu.Unlock()
	c.send(reply(id, map[string]any{"type": "ok"}))
	s.devicesChanged()
}
