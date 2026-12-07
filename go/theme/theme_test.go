package theme

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func write(t *testing.T, dir, name, s string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(s), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestReadingRules(t *testing.T) {
	dir := t.TempDir()
	st := &Store{Dir: dir}
	s, status := st.Load()
	if status != StatusMissing || s != Defaults() {
		t.Fatalf("missing: %v %+v", status, s)
	}
	if _, err := os.Stat(filepath.Join(dir, FileName)); err == nil {
		t.Fatal("reading created the file")
	}

	for _, broken := range []string{"{", "[]", "null", `"x"`, strings.Repeat(" ", MaxFileSize+1)} {
		write(t, dir, FileName, broken)
		if s, status := st.Load(); status != StatusBroken || s != Defaults() {
			t.Fatalf("broken %q: %v %+v", broken[:min(len(broken), 8)], status, s)
		}
	}

	// Field by field: a bad value is that field's default, the rest still counts.
	write(t, dir, FileName, `{"version":1,"appearance":"dim","source":"custom","custom":"#ABCDEF","tint":"yes","seed":"red","future":{"a":1}}`)
	s, status = st.Load()
	want := Settings{Appearance: AppearanceSystem, Source: SourceCustom, Custom: "#abcdef", Tint: true}
	if status != StatusOK || s != want {
		t.Fatalf("fields: %v %+v", status, s)
	}

	// Newer: defaults, and never written.
	newer := `{"version":2,"appearance":"dark","source":"custom","custom":"#ff0000"}`
	write(t, dir, FileName, newer)
	if s, status := st.Load(); status != StatusNewer || s != Defaults() {
		t.Fatalf("newer: %v %+v", status, s)
	}
	if !st.State().Locked {
		t.Fatal("newer file should show as locked")
	}
	src := SourceApp
	if _, err := st.Update(true, func(s *Settings) bool { return (Change{Source: &src}).apply(s) == nil }); err != ErrNewer {
		t.Fatalf("update of a newer file: %v", err)
	}
	if b, _ := os.ReadFile(filepath.Join(dir, FileName)); string(b) != newer {
		t.Fatal("newer file was rewritten")
	}
}

func TestWritingKeepsUnknownFieldsAndSkipsNoChange(t *testing.T) {
	dir := t.TempDir()
	st := &Store{Dir: dir}
	write(t, dir, FileName, `{"version":1,"source":"app","zeta":[1,2],"alpha":{"x":"y"}}`)
	dark := AppearanceDark
	if _, err := st.Update(true, func(s *Settings) bool { return (Change{Appearance: &dark}).apply(s) == nil }); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(filepath.Join(dir, FileName))
	for _, want := range []string{`"appearance": "dark"`, `"source": "app"`, `"zeta": [1,2]`, `"alpha": {"x":"y"}`, `"version": 1`} {
		if !strings.Contains(string(b), want) {
			t.Fatalf("missing %s in\n%s", want, b)
		}
	}
	if st, _ := os.Stat(filepath.Join(dir, FileName)); st.Mode().Perm() != 0o600 {
		t.Fatalf("mode %v", st.Mode().Perm())
	}
	written, err := st.Update(true, func(s *Settings) bool { return (Change{Appearance: &dark}).apply(s) == nil })
	if err != nil || written {
		t.Fatalf("same value written again: %v %v", written, err)
	}
	// Broken file: a resolver leaves it, the user replaces it.
	write(t, dir, FileName, "{oops")
	if w, _ := st.Update(false, func(s *Settings) bool { s.Seed = "#123456"; return true }); w {
		t.Fatal("resolver wrote over a broken file")
	}
	if w, err := st.Update(true, func(s *Settings) bool { return (Change{Appearance: &dark}).apply(s) == nil }); !w || err != nil {
		t.Fatalf("user change over a broken file: %v %v", w, err)
	}
	if bad := (Change{Custom: ptr("blue")}).apply(&Settings{}); bad == nil {
		t.Fatal("invalid colour accepted")
	}
}

func ptr[T any](v T) *T { return &v }

// Two processes, each adding one to a counter kept in the custom colour 200 times: no change may be lost.
func TestLockAcrossProcesses(t *testing.T) {
	if os.Getenv("GOOB_THEME_HELPER") != "" {
		return
	}
	dir := t.TempDir()
	const n = 100
	var wg sync.WaitGroup
	errs := make(chan error, 2)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			cmd := exec.Command(os.Args[0], "-test.run=^TestHelperIncrement$")
			cmd.Env = append(os.Environ(), "GOOB_THEME_HELPER=1", "GOOB_THEME_DIR="+dir, "GOOB_THEME_N="+strconv.Itoa(n))
			if out, err := cmd.CombinedOutput(); err != nil {
				errs <- fmt.Errorf("%v: %s", err, out)
			}
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatal(err)
	}
	s, _ := (&Store{Dir: dir}).Load()
	if s.Custom != fmt.Sprintf("#%06x", 2*n) {
		t.Fatalf("counter %s, want %d", s.Custom, 2*n)
	}
}

func TestHelperIncrement(t *testing.T) {
	if os.Getenv("GOOB_THEME_HELPER") == "" {
		t.Skip("helper for TestLockAcrossProcesses")
	}
	st := &Store{Dir: os.Getenv("GOOB_THEME_DIR")}
	n, _ := strconv.Atoi(os.Getenv("GOOB_THEME_N"))
	for i := 0; i < n; i++ {
		_, err := st.Update(true, func(s *Settings) bool {
			v, _ := strconv.ParseInt(strings.TrimPrefix(s.Custom, "#"), 16, 32)
			s.Custom = fmt.Sprintf("#%06x", v+1)
			return true
		})
		if err != nil {
			t.Fatal(err)
		}
	}
}

// fakeInputs: an accent and a wallpaper path set by the test; counts how often the picture is decoded.
type fakeInputs struct {
	mu        sync.Mutex
	accent    string
	wallpaper string
	decodes   atomic.Int32
}

func (f *fakeInputs) Accent() (string, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.accent, f.accent != ""
}
func (f *fakeInputs) Wallpaper() (string, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.wallpaper, f.wallpaper != ""
}
func (f *fakeInputs) WallpaperSeed(p string) (string, bool) {
	f.decodes.Add(1)
	return seedFromFile(p)
}
func (f *fakeInputs) set(accent, wallpaper string) {
	f.mu.Lock()
	f.accent, f.wallpaper = accent, wallpaper
	f.mu.Unlock()
}

// fixture writes a generated picture: mostly one colour, with a band of grey.
func fixture(t *testing.T, path string, main color.RGBA) {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 320, 200))
	for y := 0; y < 200; y++ {
		for x := 0; x < 320; x++ {
			c := main
			if y > 140 {
				c = color.RGBA{90, 90, 90, 255}
			}
			img.Set(x, y, c)
		}
	}
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
}

type recorder struct {
	mu     sync.Mutex
	states []State
	ch     chan State
}

func newRecorder() *recorder { return &recorder{ch: make(chan State, 64)} }
func (r *recorder) on(s State) {
	r.mu.Lock()
	r.states = append(r.states, s)
	r.mu.Unlock()
	r.ch <- s
}
func (r *recorder) wait(t *testing.T, what string, ok func(State) bool) State {
	t.Helper()
	deadline := time.After(5 * time.Second)
	for {
		select {
		case s := <-r.ch:
			if ok(s) {
				return s
			}
		case <-deadline:
			t.Fatalf("timed out waiting for %s", what)
		}
	}
}

func TestTwoServicesFollowEachOther(t *testing.T) {
	dir := t.TempDir()
	in := &fakeInputs{}
	wp := filepath.Join(t.TempDir(), "picture.png")
	fixture(t, wp, color.RGBA{40, 110, 200, 255})
	in.set("#ff9500", wp)

	ra, rb := newRecorder(), newRecorder()
	a := NewService(Options{Dir: dir, Inputs: in, OnChange: ra.on, Interval: 200 * time.Millisecond})
	defer Shutdown(a)
	b := NewService(Options{Dir: dir, Inputs: in, OnChange: rb.on, Interval: 200 * time.Millisecond})
	defer Shutdown(b)

	// Default source: the wallpaper. Both resolve; the picture is blue.
	s := rb.wait(t, "wallpaper seed", func(s State) bool { return s.Seed != "" })
	if s.Source != SourceWallpaper || !blueish(s.Seed) {
		t.Fatalf("wallpaper seed %+v", s)
	}
	decodesAfterFirst := in.decodes.Load()

	// A change in one app reaches the other.
	start := time.Now()
	if err := a.Set(Change{Source: ptr(SourceCustom), Custom: ptr("#c2185b")}); err != nil {
		t.Fatal(err)
	}
	rb.wait(t, "custom in b", func(s State) bool { return s.Seed == "#c2185b" })
	t.Logf("change seen by the other service after %v", time.Since(start))

	// Back to the wallpaper: the earlier seed is still valid, nothing is decoded again.
	if err := b.Set(Change{Source: ptr(SourceWallpaper)}); err != nil {
		t.Fatal(err)
	}
	ra.wait(t, "wallpaper again in a", func(s State) bool { return s.Source == SourceWallpaper && blueish(s.Seed) })
	if d := in.decodes.Load(); d != decodesAfterFirst {
		t.Fatalf("picture decoded again (%d → %d)", decodesAfterFirst, d)
	}

	// New wallpaper: found again, by whichever notices first.
	wp2 := filepath.Join(t.TempDir(), "other.png")
	fixture(t, wp2, color.RGBA{200, 60, 40, 255})
	in.set("#ff9500", wp2)
	ra.wait(t, "new wallpaper", func(s State) bool { return s.Seed != "" && !blueish(s.Seed) })

	// No wallpaper: the accent. Neither: no seed (each app's own accent).
	in.set("#28cd41", "")
	rb.wait(t, "accent fallback", func(s State) bool { return s.Seed == "#28cd41" })
	in.set("", "")
	rb.wait(t, "no seed", func(s State) bool { return s.Seed == "" })

	// System source follows the accent.
	in.set("#af52de", "")
	if err := a.Set(Change{Source: ptr(SourceSystem)}); err != nil {
		t.Fatal(err)
	}
	rb.wait(t, "system accent", func(s State) bool { return s.Source == SourceSystem && s.Seed == "#af52de" })

	// External: external.json, read as given; a broken one is ignored.
	if err := a.Set(Change{Source: ptr(SourceExternal)}); err != nil {
		t.Fatal(err)
	}
	rb.wait(t, "external without a file", func(s State) bool { return s.Source == SourceExternal && s.Seed == "" })
	write(t, dir, ExternalName, `{"version":1,"seed":"#6D5E0F","light":{"accent":"#5a4c00","nope":"#000000","bg":"bad"}}`)
	s = rb.wait(t, "external palette", func(s State) bool { return s.External != nil })
	if s.Seed != "#6d5e0f" || s.External.Light["accent"] != "#5a4c00" || len(s.External.Light) != 1 || s.External.Dark != nil {
		t.Fatalf("external %+v %+v", s, s.External)
	}
}

func blueish(h string) bool {
	if len(h) != 7 {
		return false
	}
	r, _ := strconv.ParseUint(h[1:3], 16, 8)
	b, _ := strconv.ParseUint(h[5:7], 16, 8)
	return b > r+40
}

// Two services resolving the same change at once write the file once (the second finds it done).
func TestConcurrentResolversWriteOnce(t *testing.T) {
	for round := 0; round < 5; round++ {
		dir := t.TempDir()
		in := &fakeInputs{accent: "#007aff"}
		write(t, dir, FileName, `{"version":1,"source":"system"}`)
		var wg sync.WaitGroup
		var writes atomic.Int32
		for i := 0; i < 4; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				st := &Store{Dir: dir}
				from, find := resolveInput(in, SourceSystem)
				seed := find()
				w, err := st.Update(false, func(s *Settings) bool {
					if s.SeedFrom == from && s.Seed == seed {
						return false
					}
					s.Seed, s.SeedFrom = seed, from
					return true
				})
				if err != nil {
					t.Error(err)
				}
				if w {
					writes.Add(1)
				}
			}()
		}
		wg.Wait()
		if writes.Load() != 1 {
			t.Fatalf("round %d: %d writes", round, writes.Load())
		}
	}
}

func TestFolderOverride(t *testing.T) {
	t.Setenv(EnvFolder, "/tmp/somewhere")
	if d, _ := Folder(); d != "/tmp/somewhere" {
		t.Fatal(d)
	}
}

// appearanceInputs adds the system's light or dark preference (AppearanceInput), as Linux's inputs have.
type appearanceInputs struct {
	fakeInputs
	appearance atomic.Value // string
}

func (f *appearanceInputs) Appearance() string { v, _ := f.appearance.Load().(string); return v }

// The system's preference is in State from the start, follows changes, and survives changes to the file.
func TestSystemAppearance(t *testing.T) {
	dir := t.TempDir()
	in := &appearanceInputs{}
	in.appearance.Store("dark")
	r := newRecorder()
	svc := NewService(Options{Dir: dir, Inputs: in, OnChange: r.on, Interval: 50 * time.Millisecond})
	defer Shutdown(svc)
	if s := svc.Get(); s.System != AppearanceDark {
		t.Fatalf("at start: %+v", s)
	}
	in.appearance.Store("light")
	r.wait(t, "light", func(s State) bool { return s.System == AppearanceLight })
	if err := svc.Set(Change{Source: ptr(SourceCustom), Custom: ptr("#c2185b")}); err != nil {
		t.Fatal(err)
	}
	if s := r.wait(t, "custom", func(s State) bool { return s.Seed == "#c2185b" }); s.System != AppearanceLight {
		t.Fatalf("file change lost the system appearance: %+v", s)
	}
	in.appearance.Store("bogus") // anything else is no preference
	r.wait(t, "none", func(s State) bool { return s.System == "" })

	// Inputs without the method (macOS, Windows): never set.
	plain := NewService(Options{Dir: dir, Inputs: &fakeInputs{}, Interval: 50 * time.Millisecond})
	defer Shutdown(plain)
	if s := plain.Get(); s.System != "" {
		t.Fatalf("plain inputs: %+v", s)
	}
}
