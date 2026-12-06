package theme

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func readFile(t *testing.T, dir string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(dir, FileName))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func readDerived(t *testing.T, dir string) (map[string]json.RawMessage, Derived, bool) {
	t.Helper()
	var top map[string]json.RawMessage
	if err := json.Unmarshal(readFile(t, dir), &top); err != nil {
		t.Fatal(err)
	}
	raw, ok := top[derivedKey]
	if !ok {
		return top, Derived{}, false
	}
	var d Derived
	if err := json.Unmarshal(raw, &d); err != nil {
		t.Fatal(err)
	}
	return top, d, true
}

func setCustom(seed string, tint bool) func(*Settings) bool {
	return func(s *Settings) bool { s.Source, s.Custom, s.Tint = SourceCustom, seed, tint; return true }
}

func TestDerivedWrittenWithTheSeed(t *testing.T) {
	dir := t.TempDir()
	st := &Store{Dir: dir}
	for _, tint := range []bool{true, false} {
		if _, err := st.Update(true, setCustom("#c2185b", tint)); err != nil {
			t.Fatal(err)
		}
		_, d, ok := readDerived(t, dir)
		want, _ := Derive("#c2185b", tint)
		if !ok || d != want {
			t.Errorf("tint %v: %+v, want %+v", tint, d, want)
		}
	}
	// a seed that changes brings a new block; the colour source `app` has none
	st.Update(true, setCustom("#0d8090", false))
	if _, d, _ := readDerived(t, dir); d.For != "#0d8090" || d.Tint {
		t.Errorf("new seed: %+v", d)
	}
	st.Update(true, func(s *Settings) bool { s.Source = SourceApp; return true })
	if _, _, ok := readDerived(t, dir); ok {
		t.Error("source app has no derived block")
	}
	// the wording of the file: for, tint, light, dark; one line each colour set
	st.Update(true, setCustom("#c2185b", true))
	if !strings.Contains(string(readFile(t, dir)), `"derived": {"for":"#c2185b","tint":true,"light":{"accent":"`) {
		t.Errorf("layout:\n%s", readFile(t, dir))
	}
}

func TestDerivedWithNoSeedYet(t *testing.T) {
	dir := t.TempDir()
	st := &Store{Dir: dir}
	// wallpaper with nothing found yet: no seed, no block, and a repair doesn't create the file
	if w, err := st.Update(false, func(*Settings) bool { return false }); w || err != nil {
		t.Errorf("repair with no file: %v %v", w, err)
	}
	if _, err := os.Stat(filepath.Join(dir, FileName)); err == nil {
		t.Error("a repair created theme.json")
	}
	st.Update(true, func(s *Settings) bool { s.Tint = false; return true })
	if _, _, ok := readDerived(t, dir); ok {
		t.Error("a block without a seed")
	}
	// the wallpaper's seed is found: block made by the same write
	st.Update(false, func(s *Settings) bool { s.Seed, s.SeedFrom = "#2e7d4f", "wallpaper:0123456789ab"; return true })
	if _, d, ok := readDerived(t, dir); !ok || d.For != "#2e7d4f" {
		t.Errorf("wallpaper seed: %+v", d)
	}
}

func TestDerivedStaleBlockRepaired(t *testing.T) {
	dir := t.TempDir()
	st := &Store{Dir: dir}
	good, _ := Derive("#3a6ea5", true)
	cases := map[string]string{
		"missing":    ``,
		"other seed": `,"derived":{"for":"#000000","tint":true,"light":{"accent":"#111111","accentText":"#111111","onAccent":"#ffffff"},"dark":{"accent":"#111111","accentText":"#111111","onAccent":"#ffffff"}}`,
		"other tint": `,"derived":{"for":"#3a6ea5","tint":false,"light":{"accent":"#111111","accentText":"#111111","onAccent":"#ffffff"},"dark":{"accent":"#111111","accentText":"#111111","onAccent":"#ffffff"}}`,
		"no colours": `,"derived":{"for":"#3a6ea5","tint":true,"light":{"accent":"#111111"},"dark":{}}`,
		"bad colour": `,"derived":{"for":"#3a6ea5","tint":true,"light":{"accent":"red","accentText":"#111111","onAccent":"#ffffff"},"dark":{"accent":"#111111","accentText":"#111111","onAccent":"#ffffff"}}`,
		"not object": `,"derived":5`,
	}
	for name, extra := range cases {
		body := `{"version":1,"appearance":"dark","source":"custom","custom":"#3a6ea5","tint":true` + extra + `}`
		os.WriteFile(filepath.Join(dir, FileName), []byte(body), 0o600)
		written, err := st.Update(false, func(*Settings) bool { return false })
		if err != nil || !written {
			t.Errorf("%s: written %v, %v", name, written, err)
			continue
		}
		if _, d, ok := readDerived(t, dir); !ok || d != good {
			t.Errorf("%s: %+v", name, d)
		}
		// repaired once: noticing it again changes nothing
		if w, _ := st.Update(false, func(*Settings) bool { return false }); w {
			t.Errorf("%s: written twice", name)
		}
	}
	// a block that is right for the seed and tint is left alone, even if its numbers aren't the ones this version
	// makes (another GoobKit version made them): no writer takes the other's numbers back
	other := `{"version":1,"source":"custom","custom":"#3a6ea5","tint":true,"derived":{"for":"#3A6EA5","tint":true,` +
		`"light":{"accent":"#111111","accentText":"#222222","onAccent":"#ffffff"},"dark":{"accent":"#333333","accentText":"#444444","onAccent":"#ffffff"}}}`
	os.WriteFile(filepath.Join(dir, FileName), []byte(other), 0o600)
	if w, _ := st.Update(false, func(*Settings) bool { return false }); w {
		t.Error("a valid block from another version was rewritten by a repair")
	}
	st.Update(true, func(s *Settings) bool { s.Appearance = AppearanceLight; return true })
	if _, d, _ := readDerived(t, dir); d.Light.Accent != "#111111" {
		t.Errorf("a write for another setting replaced a valid block: %+v", d)
	}
}

func TestDerivedKeepsUnknownFields(t *testing.T) {
	dir := t.TempDir()
	st := &Store{Dir: dir}
	body := `{"version":1,"source":"custom","custom":"#3a6ea5","tint":true,"zeta":{"a":[1,2]},"alpha":"x",` +
		`"derived":{"for":"#000000","tint":true,"extra":{"k":1},"light":{"accent":"#111111","accentText":"#111111","onAccent":"#ffffff","hint":7},"dark":{}}}`
	os.WriteFile(filepath.Join(dir, FileName), []byte(body), 0o600)
	if w, err := st.Update(false, func(*Settings) bool { return false }); !w || err != nil {
		t.Fatal(w, err)
	}
	top, d, _ := readDerived(t, dir)
	want, _ := Derive("#3a6ea5", true)
	if d != want {
		t.Errorf("derived %+v", d)
	}
	if string(top["zeta"]) != `{"a":[1,2]}` || string(top["alpha"]) != `"x"` {
		t.Errorf("top-level unknown fields: %s %s", top["zeta"], top["alpha"])
	}
	var inner map[string]json.RawMessage
	json.Unmarshal(top[derivedKey], &inner)
	var light map[string]json.RawMessage
	json.Unmarshal(inner["light"], &light)
	if string(inner["extra"]) != `{"k":1}` || string(light["hint"]) != "7" {
		t.Errorf("unknown fields inside the block: %s", top[derivedKey])
	}
}

func TestDerivedNewerFileNeverRewritten(t *testing.T) {
	dir := t.TempDir()
	body := `{"version":2,"source":"custom","custom":"#3a6ea5","tint":true,"future":true}` + "\n"
	path := filepath.Join(dir, FileName)
	os.WriteFile(path, []byte(body), 0o600)
	st := &Store{Dir: dir}
	if _, err := st.Update(false, func(*Settings) bool { return false }); !errors.Is(err, ErrNewer) {
		t.Errorf("repair: %v", err)
	}
	if _, err := st.Update(true, setCustom("#000000", true)); !errors.Is(err, ErrNewer) {
		t.Errorf("write: %v", err)
	}
	if st.derivedNeedsRepair() {
		t.Error("a newer file is not for repairing")
	}
	svc := NewService(Options{Dir: dir, Inputs: &fakeInputs{}, Interval: 50 * time.Millisecond})
	time.Sleep(400 * time.Millisecond)
	Shutdown(svc)
	if got := readFile(t, dir); string(got) != body {
		t.Errorf("rewritten:\n%s", got)
	}
}

func TestDerivedTwoWritersAtOnce(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, FileName), []byte(`{"version":1,"source":"custom","custom":"#9b3fd0","tint":true,"keep":1}`), 0o600)
	var writes atomic.Int32
	var wg sync.WaitGroup
	for i := 0; i < 12; i++ { // each with its own Store, as separate apps have
		wg.Add(1)
		go func() {
			defer wg.Done()
			st := &Store{Dir: dir}
			w, err := st.Update(false, func(*Settings) bool { return false })
			if err != nil {
				t.Error(err)
			}
			if w {
				writes.Add(1)
			}
		}()
	}
	wg.Wait()
	if n := writes.Load(); n != 1 {
		t.Errorf("%d writers wrote the repair, want 1", n)
	}
	top, d, _ := readDerived(t, dir)
	if want, _ := Derive("#9b3fd0", true); d != want || string(top["keep"]) != "1" {
		t.Errorf("%+v %s", d, top["keep"])
	}
	// writers changing the seed at once: whatever order they ran in, the file holds one coherent state
	seeds := []string{"#c2185b", "#0d8090", "#2e7d4f", "#5856d6", "#d0451b", "#b07d12"}
	for _, s := range seeds {
		wg.Add(1)
		go func() {
			defer wg.Done()
			(&Store{Dir: dir}).Update(true, setCustom(s, true))
		}()
	}
	wg.Wait()
	st := &Store{Dir: dir}
	set, _ := st.Load()
	if _, d, _ := readDerived(t, dir); d.For != set.Custom {
		t.Errorf("derived is for %s, the file's seed is %s", d.For, set.Custom)
	}
	if st.derivedNeedsRepair() {
		t.Error("left stale")
	}
}

// The service repairs a stale block it notices, once, and not when it only reads.
func TestDerivedServiceRepairs(t *testing.T) {
	stale := `{"version":1,"source":"custom","custom":"#c2185b","tint":true,"derived":{"for":"#000000","tint":true,"light":{},"dark":{}}}`
	for _, noResolve := range []bool{false, true} {
		dir := t.TempDir()
		os.WriteFile(filepath.Join(dir, FileName), []byte(stale), 0o600)
		svc := NewService(Options{Dir: dir, Inputs: &fakeInputs{}, NoResolve: noResolve, Interval: 50 * time.Millisecond})
		want, _ := Derive("#c2185b", true)
		ok := false
		for i := 0; i < 60 && !ok; i++ {
			time.Sleep(25 * time.Millisecond)
			_, d, _ := readDerived(t, dir)
			ok = d == want
		}
		Shutdown(svc)
		if ok == noResolve {
			t.Errorf("NoResolve=%v: repaired=%v", noResolve, ok)
		}
	}
	// an app that changes the colour in the file by hand (another tool) is followed: the new seed gets its block
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, FileName), []byte(stale), 0o600)
	svc := NewService(Options{Dir: dir, Inputs: &fakeInputs{}, Interval: 50 * time.Millisecond})
	defer Shutdown(svc)
	if err := svc.Set(Change{Custom: ptr("#0d8090")}); err != nil {
		t.Fatal(err)
	}
	if _, d, _ := readDerived(t, dir); d.For != "#0d8090" {
		t.Errorf("after Set: %+v", d)
	}
}

// With the colour from external.json, the block follows external.json's seed, also when that file changes.
func TestDerivedExternal(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, ExternalName), []byte(`{"version":1,"seed":"#6d5e0f"}`), 0o600)
	st := &Store{Dir: dir}
	st.Update(true, func(s *Settings) bool { s.Source = SourceExternal; return true })
	if _, d, _ := readDerived(t, dir); d.For != "#6d5e0f" {
		t.Errorf("%+v", d)
	}
	os.WriteFile(filepath.Join(dir, ExternalName), []byte(`{"version":1,"seed":"#2e7d4f"}`), 0o600)
	if !st.derivedNeedsRepair() {
		t.Error("external.json changed: stale")
	}
	st.Update(false, func(*Settings) bool { return false })
	if _, d, _ := readDerived(t, dir); d.For != "#2e7d4f" {
		t.Errorf("%+v", d)
	}
}
