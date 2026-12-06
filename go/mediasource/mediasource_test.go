//go:build goobdev

package mediasource

import (
	"bufio"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// --- pure helpers ---

func TestKey(t *testing.T) {
	for id, want := range map[string]string{"dev.goob.music": "91e8eccd5bd6", "dev.goob.testsource": "66142996c677"} {
		if got := Key(id); got != want {
			t.Errorf("Key(%q) = %s, want %s", id, got, want)
		}
	}
}

func TestValidIDAndFits(t *testing.T) {
	if !ValidID("dev.goob.music") || ValidID("") || ValidID("a b") || ValidID(strings.Repeat("a", 129)) || !ValidID(strings.Repeat("a", 128)) {
		t.Error("ValidID")
	}
	if !Fits("dev.goob.music", "dev.goob.music") || !Fits("dev.goob.music.radio", "dev.goob.music") ||
		Fits("dev.goob.musicbox", "dev.goob.music") || Fits("dev.goob", "dev.goob.music") {
		t.Error("Fits")
	}
}

func TestCut(t *testing.T) {
	if got := Cut("a\tb\nc\x00", 300); got != "a b c " {
		t.Errorf("control characters: %q", got)
	}
	s := strings.Repeat("日", 200) // 3 bytes each
	got := Cut(s, 300)
	if len(got) != 300 || !strings.HasPrefix(s, got) {
		t.Errorf("cut at %d bytes", len(got))
	}
	if got := Cut("ab日", 4); got != "ab" {
		t.Errorf("mid-character cut: %q", got)
	}
	if got := Cut("a\xffb", 10); got != "a�b" {
		t.Errorf("invalid UTF-8: %q", got)
	}
}

func TestWindow(t *testing.T) {
	ip := func(i int) *int { return &i }
	cases := []struct {
		total  int
		cur    *int
		off, n int
	}{
		{0, nil, 0, 0}, {150, ip(140), 0, 150}, {200, ip(199), 0, 200}, {300, nil, 0, 200}, {300, ip(10), 0, 200},
		{300, ip(100), 50, 200}, {300, ip(290), 100, 200}, {1000, ip(500), 450, 200},
	}
	for _, c := range cases {
		off, n := window(c.total, c.cur)
		if off != c.off || n != c.n {
			t.Errorf("window(%d, %v) = %d, %d; want %d, %d", c.total, c.cur, off, n, c.off, c.n)
		}
	}
}

func TestStateClean(t *testing.T) {
	now := NowMs()
	d := 100.0
	s := State{Playback: Playing, Track: &Track{ID: "x", Title: strings.Repeat("t", 400), Duration: &d},
		Position: 150, PositionAt: now + 60_000, Rate: 0}.clean(now)
	if s.PositionAt != now || s.Position != 100 || s.Rate != 1 || len(s.Track.Title) != 300 {
		t.Errorf("clean: %+v", s)
	}
	s = State{Playback: "weird", Track: &Track{ID: "x"}}.clean(now)
	if s.Playback != Stopped || s.Track != nil {
		t.Errorf("unknown playback becomes stopped with no track: %+v", s)
	}
}

func TestLyricsClean(t *testing.T) {
	l := Lyrics{TrackID: "a", Synced: true, Lines: []LyricLine{
		{T: 1, Text: "Hello world", Words: []Word{{T: 1.2, Text: "Hello "}, {T: 1.5, Text: "world"}}},
		{T: 2, Text: "Mismatch", Words: []Word{{T: 2, Text: "Mis"}}},
	}}.clean()
	if len(l.Lines[0].Words) != 2 || l.Lines[0].T != 1.2 {
		t.Errorf("words kept and line starts with its first word: %+v", l.Lines[0])
	}
	if l.Lines[1].Words != nil {
		t.Error("words that don't add up to the line are dropped")
	}
	many := Lyrics{TrackID: "a", Synced: true}
	for i := 0; i < 1500; i++ {
		text := strings.Repeat("w ", 150)
		var words []Word
		for j := 0; j < 150; j++ {
			words = append(words, Word{T: float64(i), Text: "w "})
		}
		many.Lines = append(many.Lines, LyricLine{T: float64(i), Text: text, Words: words})
	}
	c := many.clean()
	if len(c.Lines) != MaxLyricLines {
		t.Errorf("lines: %d", len(c.Lines))
	}
	data, _ := json.Marshal(c.event())
	if len(data) >= MaxLine || c.Lines[0].Words != nil {
		t.Errorf("over 1 MiB the words go: %d bytes", len(data))
	}
	plain, _ := json.Marshal(Lyrics{TrackID: "a", Lines: []LyricLine{{T: 5, Text: "x"}}}.clean().event())
	if strings.Contains(string(plain), `"t"`) {
		t.Errorf("unsynced lines carry no times: %s", plain)
	}
}

// --- a source in a temporary folder ---

type fakeHandler struct {
	mu       sync.Mutex
	commands []Command
	delay    time.Duration
	art      *Artwork
}

func (h *fakeHandler) Command(ctx context.Context, c Command) (map[string]any, error) {
	if h.delay > 0 {
		select {
		case <-time.After(h.delay):
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	h.mu.Lock()
	h.commands = append(h.commands, c)
	h.mu.Unlock()
	switch c.Type {
	case "playQueueItem":
		if c.ItemID != "t1" {
			return nil, Errorf(CodeStale, "The queue has changed")
		}
	case "playItems":
		return PlayItemsReply(PlayItemsResult{Found: len(c.PlayItems.Items)}), nil
	}
	return nil, nil
}

func (h *fakeHandler) Artwork(ctx context.Context, id string, maxSize int) (*Artwork, error) {
	if id == "none" {
		return nil, nil
	}
	return h.art, nil
}

func (h *fakeHandler) got() []Command {
	h.mu.Lock()
	defer h.mu.Unlock()
	return append([]Command(nil), h.commands...)
}

var allCaps = []string{"play", "pause", "next", "previous", "seek", "queue", "lyrics", "artwork", "playItems", "shuffle", "repeat", "volume", "rate"}

func shortDir(t *testing.T) string {
	// socket paths are short: macOS's temporary folder is too deep for sun_path
	d, err := os.MkdirTemp("/tmp", "ms")
	if err != nil {
		t.Fatal(err)
	}
	os.Chmod(d, 0o700)
	t.Cleanup(func() { os.RemoveAll(d) })
	return d
}

func serve(t *testing.T, h *fakeHandler, caps []string) *Source {
	t.Helper()
	if h == nil {
		h = &fakeHandler{}
	}
	s, err := Serve(Config{ID: "dev.goob.music", Name: "GoobMusic", Kind: KindLibrary, Capabilities: caps,
		Handler: h, Folder: shortDir(t), Checker: SameUserOnly()})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

func dial(t *testing.T, s *Source) *Client {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	c, w, err := Dial(ctx, s.Folder(), "dev.goob.music", SameUserOnly(), nil, ConsumerInfo{ID: "dev.goob.bar", Name: "GoobBar"})
	if err != nil {
		t.Fatal(err)
	}
	if w.Protocol != 1 || w.Source.ID != "dev.goob.music" || w.Kind != KindLibrary {
		t.Fatalf("welcome: %+v", w)
	}
	t.Cleanup(func() { c.Close() })
	return c
}

func req(t *testing.T, c *Client, m map[string]any) map[string]any {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	r, err := c.Request(ctx, m)
	if err != nil {
		t.Fatalf("%v: %v", m["type"], err)
	}
	return r
}

func next(t *testing.T, c *Client, typ string) map[string]any {
	t.Helper()
	timeout := time.After(3 * time.Second)
	for {
		select {
		case m, ok := <-c.Events():
			if !ok {
				t.Fatalf("closed while waiting for %s", typ)
			}
			if m["type"] == typ {
				return m
			}
		case <-timeout:
			t.Fatalf("no %s event", typ)
		}
	}
}

// raw is a bare connection for broken input.
type raw struct {
	nc *net.UnixConn
	r  *bufio.Reader
}

func dialRaw(t *testing.T, s *Source) *raw {
	t.Helper()
	nc, err := net.DialUnix("unix", nil, &net.UnixAddr{Name: s.SocketPath(), Net: "unix"})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { nc.Close() })
	return &raw{nc, bufio.NewReader(nc)}
}

func (r *raw) send(line string) { r.nc.Write([]byte(line + "\n")) }

func (r *raw) read(t *testing.T) map[string]any {
	t.Helper()
	r.nc.SetReadDeadline(time.Now().Add(3 * time.Second))
	line, err := r.r.ReadBytes('\n')
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	var m map[string]any
	json.Unmarshal(line, &m)
	return m
}

func (r *raw) closed(t *testing.T) bool {
	t.Helper()
	r.nc.SetReadDeadline(time.Now().Add(3 * time.Second))
	for {
		_, err := r.r.ReadBytes('\n')
		if err != nil {
			var ne net.Error
			return !(errors.As(err, &ne) && ne.Timeout())
		}
	}
}

const hello = `{"type":"hello","id":1,"protocols":[1],"consumer":{"id":"dev.goob.bar","name":"GoobBar"}}`

// --- files in the runtime folder ---

func TestFilesAndLifecycle(t *testing.T) {
	dir := shortDir(t)
	// leftovers from a crash are cleared once the lock is ours
	os.WriteFile(filepath.Join(dir, "91e8eccd5bd6.json"), []byte("old"), 0o600)
	os.WriteFile(filepath.Join(dir, "91e8eccd5bd6.sock"), []byte("old"), 0o600)
	cfg := Config{ID: "dev.goob.music", Name: "GoobMusic", Kind: KindLibrary, Handler: &fakeHandler{}, Folder: dir, Checker: SameUserOnly()}
	s, err := Serve(cfg)
	if err != nil {
		t.Fatal(err)
	}
	d, err := ReadDescriptor(dir, "dev.goob.music")
	if err != nil || d.Name != "GoobMusic" || d.Kind != "library" || d.Socket != "91e8eccd5bd6.sock" || d.PID != os.Getpid() || len(d.Protocols) != 1 {
		t.Fatalf("descriptor: %+v %v", d, err)
	}
	for _, f := range []string{"91e8eccd5bd6.json", "91e8eccd5bd6.sock", "91e8eccd5bd6.lock"} {
		fi, err := os.Lstat(filepath.Join(dir, f))
		if err != nil || fi.Mode().Perm() != 0o600 {
			t.Errorf("%s: %v %v", f, fi.Mode(), err)
		}
	}
	// a second copy finds the lock held
	if _, err := Serve(cfg); !errors.Is(err, ErrRunning) {
		t.Errorf("second copy: %v", err)
	}
	s.Close()
	for _, f := range []string{"91e8eccd5bd6.json", "91e8eccd5bd6.sock"} {
		if _, err := os.Lstat(filepath.Join(dir, f)); err == nil {
			t.Errorf("%s left after Close", f)
		}
	}
	// the lock was released
	s2, err := Serve(cfg)
	if err != nil {
		t.Fatal(err)
	}
	s2.Close()
}

func TestIDClash(t *testing.T) {
	dir := shortDir(t)
	fl := filesFor(dir, "dev.goob.music")
	release, err := lockFile(fl.lock)
	if err != nil {
		t.Fatal(err)
	}
	defer release()
	os.WriteFile(fl.desc, []byte(`{"contract":"goob.media-source","id":"dev.other.thing"}`), 0o600)
	_, err = Serve(Config{ID: "dev.goob.music", Handler: &fakeHandler{}, Folder: dir, Checker: SameUserOnly()})
	var clash ErrIDClash
	if !errors.As(err, &clash) || clash.Other != "dev.other.thing" {
		t.Errorf("want a clash with dev.other.thing, got %v", err)
	}
}

func TestPathTooLong(t *testing.T) {
	dir := filepath.Join(shortDir(t), strings.Repeat("x", 110))
	os.MkdirAll(dir, 0o700)
	_, err := Serve(Config{ID: "dev.goob.music", Handler: &fakeHandler{}, Folder: dir, Checker: SameUserOnly()})
	if !errors.Is(err, ErrPathTooLong) {
		t.Errorf("got %v", err)
	}
}

// --- handshake and broken input ---

func TestHelloRefusals(t *testing.T) {
	s := serve(t, nil, allCaps)
	cases := []struct {
		line, code string
		re         bool
	}{
		{`{"type":"hello","id":1,"consumer":{"id":"dev.goob.bar","name":"GoobBar"}}`, CodeInvalid, true},
		{`{"type":"hello","id":1,"protocols":[1]}`, CodeInvalid, true},
		{`{"type":"hello","id":1,"protocols":[],"consumer":{"id":"dev.goob.bar","name":"x"}}`, CodeInvalid, true},
		{`{"type":"hello","id":1,"protocols":[1.5],"consumer":{"id":"dev.goob.bar","name":"x"}}`, CodeInvalid, true},
		{`{"type":"hello","id":1,"protocols":[2,3],"consumer":{"id":"dev.goob.bar","name":"x"}}`, CodeProtocol, true},
		{`{"type":"getState","id":7}`, CodeProtocol, true},
		{`{"type":"subscribe","topics":["state"]}`, CodeProtocol, false},
	}
	for _, c := range cases {
		r := dialRaw(t, s)
		r.send(c.line)
		m := r.read(t)
		if m["type"] != "error" || m["code"] != c.code || (m["re"] != nil) != c.re {
			t.Errorf("%s: got %v", c.line, m)
		}
		if c.code == CodeProtocol && strings.Contains(c.line, "hello") {
			if sup, _ := m["supported"].([]any); len(sup) != 1 || sup[0] != 1.0 {
				t.Errorf("supported: %v", m["supported"])
			}
		}
		if !r.closed(t) {
			t.Errorf("%s: connection left open", c.line)
		}
	}
}

func TestBrokenInputCloses(t *testing.T) {
	s := serve(t, nil, allCaps)
	for name, line := range map[string]string{
		"not json":   `{"type":`,
		"not object": `[1,2]`,
		"no type":    `{"id":3}`,
		"too long":   `{"type":"ping","id":2,"x":"` + strings.Repeat("a", MaxLine+10) + `"}`,
	} {
		r := dialRaw(t, s)
		r.send(hello)
		if m := r.read(t); m["type"] != "welcome" {
			t.Fatalf("%s: %v", name, m)
		}
		r.send(line)
		if !r.closed(t) {
			t.Errorf("%s: connection left open", name)
		}
	}
}

func TestWrongFieldsStayOpen(t *testing.T) {
	s := serve(t, nil, allCaps)
	c := dial(t, s)
	for _, m := range []map[string]any{
		{"type": "seek", "position": "far"},
		{"type": "setVolume", "volume": 2},
		{"type": "setRepeat", "mode": "sometimes"},
		{"type": "playQueueItem", "index": 1.5, "itemId": "x"},
		{"type": "getQueue", "offset": "a"},
		{"type": "playItems", "items": []any{map[string]any{"artist": "no title"}}, "start": 0},
		{"type": "playItems", "items": []any{map[string]any{"title": "a"}}, "start": 3},
		{"type": "subscribe", "topics": "state"},
	} {
		if r := req(t, c, m); r["code"] != CodeInvalid {
			t.Errorf("%v: %v", m, r)
		}
	}
	if r := req(t, c, map[string]any{"type": "hello", "protocols": []int{1}, "consumer": map[string]string{"id": "dev.goob.bar", "name": "x"}}); r["code"] != CodeProtocol {
		t.Errorf("second hello: %v", r)
	}
	if r := req(t, c, map[string]any{"type": "fly"}); r["code"] != CodeUnsupported {
		t.Errorf("unknown request: %v", r)
	}
	c.WriteRaw([]byte(`{"type":"pause"}` + "\n")) // an event: nothing answers it
	if r := req(t, c, map[string]any{"type": "ping"}); r["type"] != "ok" {
		t.Errorf("still open: %v", r)
	}
}

// --- subscriptions and pushes ---

func TestSubscribe(t *testing.T) {
	s := serve(t, nil, []string{"play", "pause", "queue"})
	d := 200.0
	s.PublishState(State{Playback: Playing, Track: &Track{ID: "t1", Title: "One", Duration: &d}, Position: 3, PositionAt: NowMs(), Rate: 1})
	c := dial(t, s)
	if r := req(t, c, map[string]any{"type": "subscribe", "topics": []string{"state", "lyrics"}}); r["code"] != CodeUnsupported {
		t.Errorf("lyrics without the capability: %v", r)
	}
	if r := req(t, c, map[string]any{"type": "subscribe", "topics": []string{"state", "queue"}}); r["type"] != "ok" {
		t.Fatal(r)
	}
	st := next(t, c, "state")
	if tr, _ := st["track"].(map[string]any); tr["title"] != "One" || st["playback"] != "playing" {
		t.Errorf("current state at once: %v", st)
	}
	q := next(t, c, "queue")
	if q["total"] != 0.0 || q["current"] != nil {
		t.Errorf("empty queue: %v", q)
	}
	// replacing the set: state stops
	req(t, c, map[string]any{"type": "subscribe", "topics": []string{}})
	s.PublishState(State{Playback: Paused, Rate: 1})
	select {
	case m := <-c.Events():
		t.Errorf("pushed after unsubscribing: %v", m)
	case <-time.After(300 * time.Millisecond):
	}
	if r := req(t, c, map[string]any{"type": "getState"}); r["type"] != "state" || r["playback"] != "paused" {
		t.Errorf("getState: %v", r)
	}
}

func TestStateCoalesced(t *testing.T) {
	s := serve(t, nil, allCaps)
	c := dial(t, s)
	req(t, c, map[string]any{"type": "subscribe", "topics": []string{"state"}})
	next(t, c, "state")
	start := time.Now()
	for i := 1; i <= 100; i++ {
		s.PublishState(State{Playback: Playing, Position: float64(i), Rate: 1})
		time.Sleep(5 * time.Millisecond)
	}
	elapsed := time.Since(start)
	n, last := 0, 0.0
	deadline := time.After(time.Second)
loop:
	for {
		select {
		case m := <-c.Events():
			n++
			last = m["position"].(float64)
			if last == 100 {
				break loop
			}
		case <-deadline:
			break loop
		}
	}
	limit := int(elapsed/StateInterval) + 2
	if n > limit || last != 100 {
		t.Errorf("%d states in %v (limit %d), last %v", n, elapsed, limit, last)
	}
}

func TestQueue(t *testing.T) {
	s := serve(t, nil, allCaps)
	items := make([]Track, 300)
	for i := range items {
		items[i] = Track{ID: "t" + string(rune('a'+i%26)), Title: "Song"}
	}
	cur := 120
	s.PublishQueue(QueueSnapshot{Revision: 7, Current: &cur, Items: items})
	c := dial(t, s)
	req(t, c, map[string]any{"type": "subscribe", "topics": []string{"queue"}})
	q := next(t, c, "queue")
	if q["offset"] != 70.0 || q["total"] != 300.0 || q["current"] != 120.0 || len(q["items"].([]any)) != 200 || q["revision"] != 7.0 {
		t.Errorf("window: offset %v total %v current %v items %d", q["offset"], q["total"], q["current"], len(q["items"].([]any)))
	}
	p := req(t, c, map[string]any{"type": "getQueue", "offset": 248, "limit": 200})
	if p["offset"] != 248.0 || len(p["items"].([]any)) != 52 {
		t.Errorf("page: %v %d", p["offset"], len(p["items"].([]any)))
	}
	p = req(t, c, map[string]any{"type": "getQueue", "offset": 0, "limit": 5000})
	if len(p["items"].([]any)) != 200 {
		t.Errorf("limit capped at 200: %d", len(p["items"].([]any)))
	}
}

func TestLyricsPush(t *testing.T) {
	s := serve(t, nil, allCaps)
	c := dial(t, s)
	req(t, c, map[string]any{"type": "subscribe", "topics": []string{"lyrics"}})
	s.PublishLyrics(Lyrics{TrackID: "t1", Synced: true, Lines: []LyricLine{{T: 1, Text: "Hi there", Words: []Word{{T: 1, Text: "Hi "}, {T: 1.4, Text: "there"}}}}})
	l := next(t, c, "lyrics")
	lines := l["lines"].([]any)
	if l["trackId"] != "t1" || len(lines) != 1 || len(lines[0].(map[string]any)["words"].([]any)) != 2 {
		t.Errorf("lyrics: %v", l)
	}
}

// --- commands ---

func TestCommands(t *testing.T) {
	h := &fakeHandler{art: &Artwork{Mime: "image/png", Width: 2, Height: 2, Data: []byte{1, 2, 3}}}
	s := serve(t, h, allCaps)
	c := dial(t, s)
	for _, m := range []map[string]any{
		{"type": "play"}, {"type": "pause"}, {"type": "togglePlay"}, {"type": "next"}, {"type": "previous"},
		{"type": "seek", "position": 12.5}, {"type": "setShuffle", "on": true}, {"type": "setRepeat", "mode": "all"},
		{"type": "setVolume", "volume": 0.25}, {"type": "setRate", "rate": 1.5}, {"type": "playQueueItem", "index": 0, "itemId": "t1"},
	} {
		if r := req(t, c, m); r["type"] != "ok" {
			t.Errorf("%v: %v", m, r)
		}
	}
	got := h.got()
	if len(got) != 11 || got[5].Position != 12.5 || !got[6].On || got[7].Mode != "all" || got[8].Volume != 0.25 || got[9].Rate != 1.5 || got[0].Consumer.Name != "GoobBar" {
		t.Errorf("handler saw %+v", got)
	}
	for i, typ := range []string{"play", "pause", "togglePlay", "next", "previous", "seek"} {
		if got[i].Type != typ {
			t.Errorf("order: %d is %s", i, got[i].Type)
		}
	}
	if r := req(t, c, map[string]any{"type": "playQueueItem", "index": 0, "itemId": "zz"}); r["code"] != CodeStale {
		t.Errorf("stale: %v", r)
	}
	r := req(t, c, map[string]any{"type": "playItems", "items": []any{map[string]any{"title": "A"}, map[string]any{"title": "B", "id": "x"}},
		"start": 1, "position": 3, "paused": true, "from": "dev.goob.music"})
	if r["type"] != "ok" || r["found"] != 2.0 || r["missing"] != 0.0 || r["started"] != 0.0 {
		t.Errorf("playItems: %v", r)
	}
	last := h.got()[len(h.got())-1].PlayItems
	if !last.OwnIDs || last.Start != 1 || last.Position != 3 || !last.Paused {
		t.Errorf("playItems parsed: %+v", last)
	}
	a := req(t, c, map[string]any{"type": "getArtwork", "artworkId": "al-1", "maxSize": 300})
	if data, _ := base64.StdEncoding.DecodeString(a["data"].(string)); a["type"] != "artwork" || len(data) != 3 || a["mime"] != "image/png" {
		t.Errorf("artwork: %v", a)
	}
	if r := req(t, c, map[string]any{"type": "getArtwork", "artworkId": "none"}); r["code"] != CodeNotFound {
		t.Errorf("no artwork: %v", r)
	}
	h.art = &Artwork{Mime: "image/png", Data: make([]byte, MaxArtworkBytes+1)}
	if r := req(t, c, map[string]any{"type": "getArtwork", "artworkId": "big"}); r["code"] != CodeInternal {
		t.Errorf("too large: %v", r)
	}
}

func TestUnsupportedWithoutCapability(t *testing.T) {
	s := serve(t, nil, []string{"play", "pause"})
	c := dial(t, s)
	for _, m := range []map[string]any{{"type": "next"}, {"type": "seek", "position": 1}, {"type": "getQueue"},
		{"type": "getArtwork", "artworkId": "a"}, {"type": "setRate", "rate": 2}, {"type": "playItems", "items": []any{map[string]any{"title": "a"}}, "start": 0}} {
		if r := req(t, c, m); r["code"] != CodeUnsupported {
			t.Errorf("%v: %v", m["type"], r)
		}
	}
	if r := req(t, c, map[string]any{"type": "togglePlay"}); r["type"] != "ok" {
		t.Errorf("togglePlay with play and pause: %v", r)
	}
}

func TestBusyAtDeadline(t *testing.T) {
	old := deadlineFor
	deadlineFor = func(string) time.Duration { return 200 * time.Millisecond }
	defer func() { deadlineFor = old }()
	h := &fakeHandler{delay: time.Second}
	s := serve(t, h, allCaps)
	c := dial(t, s)
	if r := req(t, c, map[string]any{"type": "next"}); r["code"] != CodeBusy {
		t.Errorf("slow command: %v", r)
	}
	time.Sleep(1200 * time.Millisecond)
	if len(h.got()) != 0 {
		t.Error("a command answered busy was carried out later")
	}
}

// --- slow consumers and the consumer list ---

func TestSlowConsumerDropped(t *testing.T) {
	s := serve(t, nil, allCaps)
	// a consumer that subscribes and then stops reading
	slow := dialRaw(t, s)
	slow.send(hello)
	slow.read(t)
	slow.send(`{"type":"subscribe","id":2,"topics":["lyrics"]}`)
	slow.read(t)
	good := dial(t, s)
	req(t, good, map[string]any{"type": "subscribe", "topics": []string{"lyrics"}})
	big := strings.Repeat("x", 290)
	lines := make([]LyricLine, 300)
	for i := range lines {
		lines[i] = LyricLine{T: float64(i), Text: big}
	}
	received := 0
	done := make(chan struct{})
	go func() {
		for range good.Events() {
			received++
			if received == 400 {
				break
			}
		}
		close(done)
	}()
	for i := 0; i < 400; i++ {
		s.PublishLyrics(Lyrics{TrackID: "t", Synced: true, Lines: lines})
	}
	select {
	case <-done:
	case <-time.After(10 * time.Second):
		t.Fatalf("the reading consumer got %d of 400", received)
	}
	if !slow.closed(t) {
		t.Error("the consumer that stopped reading wasn't disconnected")
	}
	if n := len(s.Consumers()); n != 1 {
		t.Errorf("consumers left: %d", n)
	}
}

func TestConsumersChanged(t *testing.T) {
	ch := make(chan []ConsumerInfo, 10)
	s, err := Serve(Config{ID: "dev.goob.music", Name: "GoobMusic", Kind: KindLibrary, Handler: &fakeHandler{}, Folder: shortDir(t),
		Checker: SameUserOnly(), ConsumersChanged: func(c []ConsumerInfo) { ch <- c }})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	c := dial(t, s)
	if l := <-ch; len(l) != 1 || l[0].Name != "GoobBar" {
		t.Errorf("after hello: %v", l)
	}
	c.Close()
	select {
	case l := <-ch:
		if len(l) != 0 {
			t.Errorf("after close: %v", l)
		}
	case <-time.After(3 * time.Second):
		t.Error("no change after the consumer left")
	}
}

// --- the folder ---

func TestFolderChecks(t *testing.T) {
	base := shortDir(t)
	good := filepath.Join(base, "run")
	if _, err := ensureFolder(good); err != nil {
		t.Fatal(err)
	}
	if _, err := ensureFolder(good); err != nil {
		t.Errorf("an existing folder is fine: %v", err)
	}
	link := filepath.Join(base, "link")
	os.Symlink(good, link)
	if _, err := ensureFolder(link); !errors.Is(err, ErrFolderUnusable) {
		t.Errorf("symbolic link: %v", err)
	}
	wide := filepath.Join(base, "wide")
	os.Mkdir(wide, 0o755)
	os.Chmod(wide, 0o755)
	if _, err := ensureFolder(wide); !errors.Is(err, ErrFolderUnusable) {
		t.Errorf("open to others: %v", err)
	}
}
