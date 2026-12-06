package theme

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

type vector struct {
	Seed  string `json:"seed"`
	Tint  bool   `json:"tint"`
	Light struct{ Accent, AccentText string }
	Dark  struct{ Accent, AccentText string }
}

func loadVectors(t *testing.T, path string) []vector {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var v []vector
	if err := json.Unmarshal(data, &v); err != nil {
		t.Fatal(err)
	}
	return v
}

// Derive gives exactly the hex values the JavaScript paletteFromSeed gives.
func TestDeriveMatchesJavaScript(t *testing.T) {
	vs := loadVectors(t, "testdata/derived_vectors.json")
	if len(vs) < 600 {
		t.Fatalf("only %d vectors", len(vs))
	}
	bad := 0
	for _, v := range vs {
		d, ok := Derive(v.Seed, v.Tint)
		if !ok || d.For != v.Seed || d.Tint != v.Tint {
			t.Fatalf("%s: %+v", v.Seed, d)
		}
		if d.Light.Accent != v.Light.Accent || d.Light.AccentText != v.Light.AccentText ||
			d.Dark.Accent != v.Dark.Accent || d.Dark.AccentText != v.Dark.AccentText {
			bad++
			if bad <= 10 {
				t.Errorf("%s tint=%v: Go light %s/%s dark %s/%s, JS light %s/%s dark %s/%s", v.Seed, v.Tint,
					d.Light.Accent, d.Light.AccentText, d.Dark.Accent, d.Dark.AccentText,
					v.Light.Accent, v.Light.AccentText, v.Dark.Accent, v.Dark.AccentText)
			}
		}
		if d.Light.OnAccent != "#ffffff" || d.Dark.OnAccent != "#ffffff" {
			t.Errorf("%s: onAccent %+v", v.Seed, d)
		}
	}
	if bad > 0 {
		t.Errorf("%d of %d differ", bad, len(vs))
	}
}

// The committed vectors are what the JavaScript makes now (skipped without node).
func TestVectorsAreCurrent(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is not on PATH")
	}
	out := filepath.Join(t.TempDir(), "v.json")
	cmd := exec.Command(node, "testdata/derived_js.mjs", out)
	if b, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, b)
	}
	got, _ := os.ReadFile(out)
	want, _ := os.ReadFile("testdata/derived_vectors.json")
	if !bytes.Equal(got, want) {
		t.Error("testdata/derived_vectors.json is out of date: run `node testdata/derived_js.mjs` in go/theme")
	}
}

func TestDeriveRejectsNonColours(t *testing.T) {
	for _, s := range []string{"", "red", "#12345", "#gggggg"} {
		if _, ok := Derive(s, true); ok {
			t.Errorf("%q", s)
		}
	}
	if d, ok := Derive("#6D5E0F", true); !ok || d.For != "#6d5e0f" {
		t.Errorf("upper case: %+v", d)
	}
}
