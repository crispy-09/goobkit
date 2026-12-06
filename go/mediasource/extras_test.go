//go:build goobdev

package mediasource

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// likeHandler adds the handler-side stale checks of a real source to fakeHandler.
type likeHandler struct{ fakeHandler }

func (h *likeHandler) Command(ctx context.Context, c Command) (map[string]any, error) {
	if c.Type == "setLiked" && c.TrackID == "gone" {
		return nil, Errorf(CodeStale, "That track isn't playing")
	}
	if (c.Type == "moveQueueItem" || c.Type == "removeQueueItem") && c.ItemID == "q-gone" {
		return nil, Errorf(CodeStale, "The queue has changed")
	}
	return h.fakeHandler.Command(ctx, c)
}

func serveWith(t *testing.T, h Handler, caps []string, mod func(*Config)) *Source {
	t.Helper()
	cfg := Config{ID: "dev.goob.music", Name: "GoobMusic", Kind: KindLibrary, Capabilities: caps,
		Handler: h, Folder: shortDir(t), Checker: SameUserOnly()}
	if mod != nil {
		mod(&cfg)
	}
	s, err := Serve(cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

func bp(b bool) *bool { return &b }

func code(r map[string]any) any { return r["code"] }

// --- like ---

func TestLike(t *testing.T) {
	h := &likeHandler{}
	s := serveWith(t, h, append([]string{"like"}, allCaps...), nil)
	s.PublishState(State{Playback: Playing, Track: &Track{ID: "t1", Title: "One", Liked: bp(true)}, Rate: 1})
	c := dial(t, s)
	req(t, c, map[string]any{"type": "subscribe", "topics": []string{"state"}})
	st := next(t, c, "state")
	if tr := st["track"].(map[string]any); tr["liked"] != true {
		t.Errorf("liked in state.track: %v", tr)
	}
	s.PublishState(State{Playback: Playing, Track: &Track{ID: "t1", Title: "One"}, Rate: 1})
	time.Sleep(150 * time.Millisecond)
	if r := req(t, c, map[string]any{"type": "getState"}); r["track"].(map[string]any)["liked"] != nil {
		t.Errorf("unknown is left out: %v", r["track"])
	}
	ctx := context.Background()
	if err := c.SetLiked(ctx, true, "t1"); err != nil {
		t.Fatal(err)
	}
	if err := c.SetLiked(ctx, false, ""); err != nil {
		t.Fatal(err)
	}
	got := h.got()
	if len(got) != 2 || !got[0].Liked || got[0].TrackID != "t1" || got[1].Liked || got[1].TrackID != "" {
		t.Errorf("handler saw %+v", got)
	}
	// stale: not the playing track (the source's own check against what it published), and the handler's
	var e *Error
	if err := c.SetLiked(ctx, true, "t0"); !errors.As(err, &e) || e.Code != CodeStale {
		t.Errorf("another track: %v", err)
	}
	s.PublishState(State{Playback: Playing, Track: &Track{ID: "gone", Title: "x"}, Rate: 1})
	if err := c.SetLiked(ctx, true, "gone"); !errors.As(err, &e) || e.Code != CodeStale {
		t.Errorf("handler stale: %v", err)
	}
	s.PublishState(State{Playback: Stopped, Rate: 1})
	if err := c.SetLiked(ctx, true, "t1"); !errors.As(err, &e) || e.Code != CodeStale {
		t.Errorf("nothing playing: %v", err)
	}
	if n := len(h.got()); n != 2 {
		t.Errorf("a stale request reached the handler: %d commands", n)
	}
	for _, m := range []map[string]any{{"type": "setLiked"}, {"type": "setLiked", "liked": "yes"}, {"type": "setLiked", "liked": true, "trackId": 5}} {
		if r := req(t, c, m); code(r) != CodeInvalid {
			t.Errorf("%v: %v", m, r)
		}
	}
}

func TestLikeNotDeclared(t *testing.T) {
	s := serve(t, nil, allCaps)
	s.PublishState(State{Playback: Playing, Track: &Track{ID: "t1", Title: "One", Liked: bp(true)}, Rate: 1})
	s.PublishQueue(QueueSnapshot{Items: []Track{{ID: "t1", Title: "One", Liked: bp(true)}}})
	c := dial(t, s)
	if r := req(t, c, map[string]any{"type": "setLiked", "liked": true}); code(r) != CodeUnsupported {
		t.Errorf("setLiked: %v", r)
	}
	if r := req(t, c, map[string]any{"type": "getState"}); r["track"].(map[string]any)["liked"] != nil {
		t.Errorf("a source without `like` never sends liked: %v", r["track"])
	}
	q := req(t, c, map[string]any{"type": "getQueue"})
	if q["items"].([]any)[0].(map[string]any)["liked"] != nil {
		t.Errorf("nor in the queue: %v", q)
	}
}

// --- queue edits ---

func queueOf(ids ...string) QueueSnapshot {
	q := QueueSnapshot{Revision: 1}
	for _, id := range ids {
		q.Items = append(q.Items, Track{ID: id, Title: id})
	}
	return q
}

func TestQueueEdit(t *testing.T) {
	h := &likeHandler{}
	s := serveWith(t, h, append([]string{"queueEdit"}, allCaps...), nil)
	s.PublishQueue(queueOf("a", "b", "c", "q-gone"))
	c := dial(t, s)
	ctx := context.Background()
	if err := c.MoveQueueItem(ctx, 0, "a", 2); err != nil {
		t.Fatal(err)
	}
	if err := c.RemoveQueueItem(ctx, 1, "b"); err != nil {
		t.Fatal(err)
	}
	if err := c.ClearQueue(ctx); err != nil {
		t.Fatal(err)
	}
	got := h.got()
	if len(got) != 3 || got[0].Type != "moveQueueItem" || got[0].Index != 0 || got[0].ItemID != "a" || got[0].To != 2 ||
		got[1].Type != "removeQueueItem" || got[1].Index != 1 || got[1].ItemID != "b" || got[2].Type != "clearQueue" {
		t.Errorf("handler saw %+v", got)
	}
	var e *Error
	stale := func(name string, err error) {
		t.Helper()
		if !errors.As(err, &e) || e.Code != CodeStale {
			t.Errorf("%s: %v", name, err)
		}
	}
	stale("wrong id at index", c.MoveQueueItem(ctx, 1, "a", 0))
	stale("index past the end", c.RemoveQueueItem(ctx, 9, "a"))
	stale("handler's own check", c.RemoveQueueItem(ctx, 3, "q-gone")) // the library passes it, the handler refuses
	if n := len(h.got()); n != 3 {
		t.Errorf("a stale request reached the handler: %d commands", n)
	}
	// a queue that changed elsewhere but still has the item at that place is not stale
	s.PublishQueue(queueOf("x", "a", "y"))
	if err := c.RemoveQueueItem(ctx, 1, "a"); err != nil {
		t.Errorf("the id is the whole test: %v", err)
	}
	if r := req(t, c, map[string]any{"type": "moveQueueItem", "index": 1, "itemId": "a", "to": 3}); code(r) != CodeInvalid {
		t.Errorf("to outside the queue: %v", r)
	}
	for _, m := range []map[string]any{{"type": "moveQueueItem", "index": 0, "itemId": "x"}, {"type": "moveQueueItem", "index": 0, "itemId": "x", "to": -1},
		{"type": "removeQueueItem", "index": 0}, {"type": "removeQueueItem", "itemId": "x"}, {"type": "removeQueueItem", "index": 1.5, "itemId": "x"}} {
		if r := req(t, c, m); code(r) != CodeInvalid {
			t.Errorf("%v: %v", m, r)
		}
	}
}

func TestQueueEditNotDeclared(t *testing.T) {
	// without queueEdit; and queueEdit without queue
	for _, caps := range [][]string{allCaps, {"queueEdit", "play"}} {
		s := serve(t, nil, caps)
		c := dial(t, s)
		for _, m := range []map[string]any{{"type": "moveQueueItem", "index": 0, "itemId": "a", "to": 1},
			{"type": "removeQueueItem", "index": 0, "itemId": "a"}, {"type": "clearQueue"}} {
			if r := req(t, c, m); code(r) != CodeUnsupported {
				t.Errorf("%v with %v: %v", m["type"], caps, r)
			}
		}
		c.Close()
		s.Close()
	}
}

// --- show ---

func TestShow(t *testing.T) {
	h := &likeHandler{}
	s := serveWith(t, h, append([]string{"show"}, allCaps...), nil)
	c := dial(t, s)
	if err := c.Show(context.Background()); err != nil {
		t.Fatal(err)
	}
	if got := h.got(); len(got) != 1 || got[0].Type != "show" || got[0].Toggle {
		t.Errorf("handler saw %+v", got)
	}
	// toggle: passed on; anything but a bool is invalid and doesn't reach the handler
	if err := c.ToggleShow(context.Background()); err != nil {
		t.Fatal(err)
	}
	if got := h.got(); len(got) != 2 || got[1].Type != "show" || !got[1].Toggle {
		t.Errorf("handler saw %+v", got)
	}
	if r := req(t, c, map[string]any{"type": "show", "toggle": "yes"}); code(r) != CodeInvalid {
		t.Errorf("toggle \"yes\": %v", r)
	}
	if len(h.got()) != 2 {
		t.Errorf("handler saw %+v", h.got())
	}
	c.Close()
	s.Close()
	// not declared: unsupported, and the handler isn't asked
	h2 := &likeHandler{}
	s2 := serveWith(t, h2, allCaps, nil)
	c2 := dial(t, s2)
	var e *Error
	if err := c2.Show(context.Background()); !errors.As(err, &e) || e.Code != CodeUnsupported {
		t.Errorf("show without the capability: %v", err)
	}
	if len(h2.got()) != 0 {
		t.Errorf("handler saw %+v", h2.got())
	}
}

// --- levels ---

func playingState() State {
	return State{Playback: Playing, Track: &Track{ID: "t1", Title: "One"}, Rate: 1}
}

func bands(n int, v float64) []float64 {
	b := make([]float64, n)
	for i := range b {
		b[i] = v
	}
	return b
}

func recv(t *testing.T, c *Client) Levels {
	t.Helper()
	select {
	case l, ok := <-c.Levels():
		if !ok {
			t.Fatal("closed")
		}
		return l
	case <-time.After(2 * time.Second):
		t.Fatal("no levels")
	}
	return Levels{}
}

func noLevels(t *testing.T, c *Client, d time.Duration) {
	t.Helper()
	select {
	case l := <-c.Levels():
		t.Errorf("unexpected levels %+v", l)
	case <-time.After(d):
	}
}

func TestLevelsNotDeclared(t *testing.T) {
	s := serve(t, nil, allCaps)
	c := dial(t, s)
	if err := c.Subscribe(context.Background(), "levels"); err == nil || err.(*Error).Code != CodeUnsupported {
		t.Errorf("topic without the capability: %v", err)
	}
	s.PublishState(playingState())
	if s.PublishLevels(0, bands(8, 0.5)) || s.LevelsWanted() {
		t.Error("a source without the capability sends nothing")
	}
}

func TestLevels(t *testing.T) {
	var mu sync.Mutex
	var calls []bool
	s := serveWith(t, &fakeHandler{}, []string{"levels"}, func(c *Config) {
		c.LevelsListening = func(on bool) { mu.Lock(); calls = append(calls, on); mu.Unlock() }
	})
	c, w := dial2(t, s)
	if !w.Has(CapLevels) || w.Has(CapLike) {
		t.Errorf("capabilities: %v", w.Capabilities)
	}
	ctx := context.Background()
	// nobody listening, nothing playing
	if s.LevelsWanted() || s.PublishLevels(0, bands(8, 1)) {
		t.Error("wanted or sent with no subscriber")
	}
	if err := c.Subscribe(ctx, "levels"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, func() bool { mu.Lock(); defer mu.Unlock(); return len(calls) == 1 && calls[0] })
	if s.LevelsWanted() || s.PublishLevels(0, bands(8, 1)) {
		t.Error("wanted or sent while nothing plays")
	}
	noLevels(t, c, 50*time.Millisecond)
	s.PublishState(playingState())
	if !s.LevelsWanted() {
		t.Fatal("not wanted while someone listens and sound plays")
	}
	// bad counts and values
	if s.PublishLevels(0, bands(7, 1)) || s.PublishLevels(0, bands(65, 1)) {
		t.Error("band count outside 8 to 64 was sent")
	}
	in := bands(12, 0.5)
	in[0], in[1], in[2] = -3, 7, 0.25
	at := NowMs() + 40
	if !s.PublishLevels(at, in) {
		t.Fatal("not sent")
	}
	l := recv(t, c)
	if l.At != at || len(l.Bands) != 12 || l.Bands[0] != 0 || l.Bands[1] != 1 || l.Bands[2] != 0.25 || l.Bands[3] != 0.5 {
		t.Errorf("levels: %+v", l)
	}
	time.Sleep(levelInterval + 5*time.Millisecond)
	if s.PublishLevels(0, bands(8, 1)) {
		t.Error("a changed band count was sent")
	}
	// the state topic and the levels topic are separate: no state pushed to this subscriber
	// playback stops: one all-zero message, then nothing
	time.Sleep(levelInterval)
	s.PublishState(State{Playback: Paused, Track: playingState().Track, Rate: 1})
	z := recv(t, c)
	if !z.Silent() || len(z.Bands) != 12 {
		t.Errorf("final message: %+v", z)
	}
	if s.PublishLevels(0, bands(12, 1)) {
		t.Error("sent while paused")
	}
	noLevels(t, c, 100*time.Millisecond)
	// stopping again, or stopping without levels sent, sends no second zero
	s.PublishState(State{Playback: Stopped, Rate: 1})
	noLevels(t, c, 100*time.Millisecond)
	// unsubscribing ends the work
	if err := c.Subscribe(ctx, "state"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, func() bool { mu.Lock(); defer mu.Unlock(); return len(calls) == 2 && !calls[1] })
	s.PublishState(playingState())
	if s.LevelsWanted() {
		t.Error("wanted after the last subscriber left")
	}
	// getState carries no levels
	if r := req(t, c, map[string]any{"type": "getState"}); r["bands"] != nil || r["type"] != "state" {
		t.Errorf("getState: %v", r)
	}
}

func TestLevelsStopWithinSpacing(t *testing.T) {
	s := serveWith(t, &fakeHandler{}, []string{"levels"}, nil)
	c, _ := dial2(t, s)
	c.Subscribe(context.Background(), "levels")
	s.PublishState(playingState())
	waitFor(t, s.LevelsWanted)
	if !s.PublishLevels(0, bands(8, 0.9)) {
		t.Fatal("not sent")
	}
	recv(t, c)
	s.PublishState(State{Playback: Paused, Rate: 1}) // at once after a levels message: the zero waits its turn
	z := recv(t, c)
	if !z.Silent() {
		t.Errorf("%+v", z)
	}
}

func TestLevelsRateAndSubscribers(t *testing.T) {
	s := serveWith(t, &fakeHandler{}, []string{"levels", "queue"}, nil)
	a, _ := dial2(t, s)
	b, _ := dial2(t, s)
	a.Subscribe(context.Background(), "levels")
	b.Subscribe(context.Background(), "state")
	s.PublishState(playingState())
	waitFor(t, s.LevelsWanted)
	var got atomic.Int32
	go func() {
		for range a.Levels() {
			got.Add(1)
		}
	}()
	var sent []time.Time
	end := time.Now().Add(1100 * time.Millisecond)
	for time.Now().Before(end) {
		if s.PublishLevels(0, bands(16, 0.3)) {
			sent = append(sent, time.Now())
		}
		time.Sleep(time.Millisecond)
	}
	if len(sent) > 33 || len(sent) < 20 {
		t.Errorf("%d levels messages in 1.1 s", len(sent))
	}
	for i := 30; i < len(sent); i++ {
		if sent[i].Sub(sent[i-30]) < time.Second {
			t.Errorf("31 messages within a second at %d", i)
			break
		}
	}
	time.Sleep(200 * time.Millisecond)
	if got := int(got.Load()); got != len(sent) {
		t.Errorf("subscriber got %d of %d", got, len(sent))
	}
	noLevels(t, b, 50*time.Millisecond) // b isn't subscribed to levels
}

func TestClientChecksLevels(t *testing.T) {
	c := &Client{}
	ok := func(m map[string]any) bool { _, ok := c.checkLevels(m); return ok }
	bad := map[string]any{"at": 1.0, "bands": []any{1.0, 2.0}}
	if ok(bad) {
		t.Error("two bands")
	}
	raw := func(n int, v any) map[string]any {
		b := make([]any, n)
		for i := range b {
			b[i] = v
		}
		return map[string]any{"at": 5.0, "bands": b}
	}
	l, good := c.checkLevels(raw(8, 3.0))
	if !good || l.Bands[0] != 1 {
		t.Errorf("clamped: %+v %v", l, good)
	}
	if ok(raw(9, 0.5)) || !ok(raw(8, -1.0)) {
		t.Error("band count is constant per connection")
	}
	if ok(raw(8, "x")) || ok(map[string]any{"bands": raw(8, 1.0)["bands"]}) || ok(raw(65, 1.0)) {
		t.Error("garbage accepted")
	}
}

// A consumer that stops reading must not delay state for the others, must not be disconnected for levels, and
// gets no backlog of levels.
func TestLevelsSlowConsumer(t *testing.T) {
	old := levelInterval
	levelInterval = 0 // push as hard as possible
	t.Cleanup(func() { levelInterval = old })
	s := serveWith(t, &fakeHandler{}, []string{"levels"}, nil)
	slow := dialRaw(t, s)
	slow.send(hello)
	slow.read(t)
	slow.send(`{"type":"subscribe","id":2,"topics":["state","levels"]}`)
	slow.read(t)
	slow.read(t) // the current state
	fast, _ := dial2(t, s)
	fast.Subscribe(context.Background(), "state", "levels")
	next(t, fast, "state")
	s.PublishState(playingState())
	waitFor(t, s.LevelsWanted)

	stop := make(chan struct{})
	var fastGot int
	var wg sync.WaitGroup
	wg.Add(1)
	go func() { // keep the fast consumer's levels channel drained
		defer wg.Done()
		for {
			select {
			case <-fast.Levels():
				fastGot++
			case <-stop:
				return
			}
		}
	}()
	sent := 0
	big := bands(64, 0.7)
	for i := 0; i < 30000; i++ {
		if s.PublishLevels(0, big) {
			sent++
		}
		if i%1000 == 0 {
			s.mu.Lock()
			for c := range s.conns {
				if n := len(c.out); n > 1 {
					t.Errorf("a levels message was queued behind others: backlog %d", n)
				}
			}
			s.mu.Unlock()
		}
	}
	// state while levels are being hammered: reaches the fast consumer in good time
	start := time.Now()
	s.PublishState(State{Playback: Playing, Track: &Track{ID: "t2", Title: "Two"}, Rate: 1})
	deadline := time.After(2 * time.Second)
	for found := false; !found; {
		select {
		case m := <-fast.Events():
			if m["type"] == "state" {
				if tr, _ := m["track"].(map[string]any); tr != nil && tr["id"] == "t2" {
					found = true
				}
			}
		case <-deadline:
			t.Fatal("state was delayed behind levels")
		}
	}
	if d := time.Since(start); d > time.Second {
		t.Errorf("state took %v", d)
	}
	close(stop)
	wg.Wait()
	if n := len(s.Consumers()); n != 2 {
		t.Fatalf("a consumer was disconnected: %d left", n)
	}
	// the slow one reads on: it gets fewer levels than were sent, its connection is alive, and it ends with the
	// latest state
	slow.nc.SetReadDeadline(time.Now().Add(3 * time.Second))
	levels, sawLatest := 0, false
	for !sawLatest {
		m := slow.read(t)
		switch m["type"] {
		case "levels":
			levels++
		case "state":
			if tr, _ := m["track"].(map[string]any); tr != nil && tr["id"] == "t2" {
				sawLatest = true
			}
		}
	}
	if levels >= sent {
		t.Errorf("the slow consumer got %d of %d levels messages", levels, sent)
	}
	t.Logf("sent %d, slow consumer read %d, fast consumer %d", sent, levels, fastGot)
	slow.send(`{"type":"ping","id":9}`)
	for {
		if m := slow.read(t); m["type"] == "ok" {
			break
		}
	}
}

func dial2(t *testing.T, s *Source) (*Client, *Welcome) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	c, w, err := Dial(ctx, s.Folder(), "dev.goob.music", SameUserOnly(), nil, ConsumerInfo{ID: "dev.goob.bar", Name: "GoobBar"})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { c.Close() })
	return c, w
}

func waitFor(t *testing.T, f func() bool) {
	t.Helper()
	for i := 0; i < 200; i++ {
		if f() {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("condition not reached")
}
