// Package theme is the Go side of the suite theme contract (contracts/theme.md in GoobKit): the shared config
// folder, reading theme.json with the contract's rules, locked atomic writes that keep fields it doesn't know,
// watching for changes, and finding the seed colour from the desktop picture or the system accent.
//
// Apps bind a *Service to their frontend (Wails), which draws the colours with @goobkit/ui.
package theme

import (
	"bytes"
	"encoding/json"
	"errors"
	"regexp"
	"sort"
	"strings"
)

// Version is the contract version this package reads and writes.
const Version = 1

// MaxFileSize is the largest theme.json or external.json a reader accepts.
const MaxFileSize = 64 << 10

// Colour sources.
const (
	SourceWallpaper = "wallpaper"
	SourceSystem    = "system"
	SourceCustom    = "custom"
	SourceExternal  = "external"
	SourceApp       = "app"
)

// Appearances.
const (
	AppearanceSystem = "system"
	AppearanceLight  = "light"
	AppearanceDark   = "dark"
)

var (
	sources     = []string{SourceWallpaper, SourceSystem, SourceCustom, SourceExternal, SourceApp}
	appearances = []string{AppearanceSystem, AppearanceLight, AppearanceDark}
	hexPattern  = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)
	fromPattern = regexp.MustCompile(`^[a-z]+:[0-9a-f]{12}$|^[a-z]+:none$`)
)

// ErrNewer is returned by writes when theme.json was written by a newer version of the contract.
var ErrNewer = errors.New("The appearance was set by a newer version of a Goob app")

// ErrBusy is returned when another app held the lock for longer than the wait.
var ErrBusy = errors.New("Another Goob app is changing the appearance")

// Settings are the fields of theme.json.
type Settings struct {
	Appearance string // system | light | dark
	Source     string // wallpaper | system | custom | external | app
	Custom     string // #rrggbb or ""
	Tint       bool
	Seed       string // #rrggbb or "": found for wallpaper / system
	SeedFrom   string // "<source>:<fingerprint>"
}

// Defaults are the settings with no file: colour from the desktop picture, tinted, following the system's light/dark.
func Defaults() Settings {
	return Settings{Appearance: AppearanceSystem, Source: SourceWallpaper, Tint: true}
}

// Status says how theme.json was read.
type Status int

const (
	StatusOK      Status = iota
	StatusMissing        // no file: defaults
	StatusBroken         // not JSON, not an object, too large: defaults
	StatusNewer          // a higher version: defaults, never written
)

// NormalizeHex returns "#rrggbb" in lower case, or "" for anything else.
func NormalizeHex(v string) string {
	if !hexPattern.MatchString(v) {
		return ""
	}
	return strings.ToLower(v)
}

func oneOf(v string, list []string) bool {
	for _, x := range list {
		if v == x {
			return true
		}
	}
	return false
}

// file is theme.json as read: the settings, and every field as it was (to keep unknown ones when writing).
type file struct {
	settings Settings
	raw      map[string]json.RawMessage
	status   Status
}

// parse applies the reading rules: whole-file defaults for broken or newer files, field-by-field defaults otherwise.
func parse(data []byte, missing bool) file {
	f := file{settings: Defaults(), raw: map[string]json.RawMessage{}}
	if missing {
		f.status = StatusMissing
		return f
	}
	if len(data) > MaxFileSize {
		f.status = StatusBroken
		return f
	}
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil || raw == nil {
		f.status = StatusBroken
		return f
	}
	var version float64
	if v, ok := raw["version"]; ok {
		if json.Unmarshal(v, &version) == nil && version > Version {
			f.status = StatusNewer
			return f
		}
	}
	f.raw = raw
	str := func(key string) string {
		var s string
		if v, ok := raw[key]; ok {
			_ = json.Unmarshal(v, &s)
		}
		return s
	}
	s := &f.settings
	if v := str("appearance"); oneOf(v, appearances) {
		s.Appearance = v
	}
	if v := str("source"); oneOf(v, sources) {
		s.Source = v
	}
	s.Custom = NormalizeHex(str("custom"))
	if v, ok := raw["tint"]; ok {
		var b bool
		if json.Unmarshal(v, &b) == nil {
			s.Tint = b
		}
	}
	s.Seed = NormalizeHex(str("seed"))
	if v := str("seedFrom"); fromPattern.MatchString(v) {
		s.SeedFrom = v
	}
	return f
}

// encode writes the known fields in a readable order, then the unknown ones as they were (sorted by name).
func (f file) encode() []byte {
	s := f.settings
	known := []struct {
		key string
		val any
		set bool
	}{
		{"version", Version, true},
		{"appearance", s.Appearance, true},
		{"source", s.Source, true},
		{"custom", s.Custom, s.Custom != ""},
		{"tint", s.Tint, true},
		{"seed", s.Seed, s.Seed != ""},
		{"seedFrom", s.SeedFrom, s.SeedFrom != ""},
		{derivedKey, f.raw[derivedKey], len(f.raw[derivedKey]) > 0},
	}
	isKnown := map[string]bool{}
	var b bytes.Buffer
	b.WriteString("{\n")
	first := true
	put := func(k string, v []byte) {
		if !first {
			b.WriteString(",\n")
		}
		first = false
		kb, _ := json.Marshal(k)
		b.WriteString("  ")
		b.Write(kb)
		b.WriteString(": ")
		b.Write(v)
	}
	for _, k := range known {
		isKnown[k.key] = true
		if !k.set {
			continue
		}
		v, _ := json.Marshal(k.val)
		put(k.key, v)
	}
	var rest []string
	for k := range f.raw {
		if !isKnown[k] {
			rest = append(rest, k)
		}
	}
	sort.Strings(rest)
	for _, k := range rest {
		var c bytes.Buffer
		if json.Compact(&c, f.raw[k]) != nil {
			continue
		}
		put(k, c.Bytes())
	}
	b.WriteString("\n}\n")
	return b.Bytes()
}

// External is external.json: a palette written by another tool (matugen).
type External struct {
	Seed  string            `json:"seed"`
	Light map[string]string `json:"light,omitempty"`
	Dark  map[string]string `json:"dark,omitempty"`
}

// ExternalRoles are the tokens external.json may set.
var ExternalRoles = []string{"accent", "accent-text", "bg", "surface", "raised", "separator", "fill", "field"}

// parseExternal reads external.json; nil when it is missing, broken, newer, or has no seed.
func parseExternal(data []byte) *External {
	if len(data) == 0 || len(data) > MaxFileSize {
		return nil
	}
	var raw struct {
		Version float64        `json:"version"`
		Seed    string         `json:"seed"`
		Light   map[string]any `json:"light"`
		Dark    map[string]any `json:"dark"`
	}
	if json.Unmarshal(data, &raw) != nil || raw.Version > Version {
		return nil
	}
	e := &External{Seed: NormalizeHex(raw.Seed)}
	if e.Seed == "" {
		return nil
	}
	roles := func(in map[string]any) map[string]string {
		out := map[string]string{}
		for _, r := range ExternalRoles {
			if s, ok := in[r].(string); ok {
				if h := NormalizeHex(s); h != "" {
					out[r] = h
				}
			}
		}
		if len(out) == 0 {
			return nil
		}
		return out
	}
	e.Light, e.Dark = roles(raw.Light), roles(raw.Dark)
	return e
}

// State is what the frontend gets: the settings, the seed in effect, and whether the file can be changed.
type State struct {
	Appearance string    `json:"appearance"`
	Source     string    `json:"source"`
	Custom     string    `json:"custom"`
	Tint       bool      `json:"tint"`
	Seed       string    `json:"seed"`     // the colour in effect, "" for none (the app's own accent)
	External   *External `json:"external"` // external.json when the source is external and it is usable
	Locked     bool      `json:"locked"`   // written by a newer version: shown, not changed
	// System is the system's light or dark preference ("dark", "light"), only where the web view doesn't follow it
	// by itself (Linux); empty elsewhere and when there is none. Not part of the file: each app reads it.
	System string `json:"system"`
}

// stateOf works out the seed in effect for the settings, as contracts/theme.md, "Colour sources", says.
func stateOf(f file, ext *External) State {
	s := f.settings
	st := State{Appearance: s.Appearance, Source: s.Source, Custom: s.Custom, Tint: s.Tint, Locked: f.status == StatusNewer}
	switch s.Source {
	case SourceCustom:
		st.Seed = s.Custom
	case SourceWallpaper, SourceSystem:
		if strings.HasPrefix(s.SeedFrom, s.Source+":") {
			st.Seed = s.Seed
		}
	case SourceExternal:
		if ext != nil {
			st.External = ext
			st.Seed = ext.Seed
		}
	}
	return st
}

// Change is a change the user makes; nil fields stay as they are.
type Change struct {
	Appearance *string `json:"appearance,omitempty"`
	Source     *string `json:"source,omitempty"`
	Custom     *string `json:"custom,omitempty"`
	Tint       *bool   `json:"tint,omitempty"`
}

var errInvalid = errors.New("That isn't a valid appearance setting")

func (c Change) apply(s *Settings) error {
	if c.Appearance != nil {
		if !oneOf(*c.Appearance, appearances) {
			return errInvalid
		}
		s.Appearance = *c.Appearance
	}
	if c.Source != nil {
		if !oneOf(*c.Source, sources) {
			return errInvalid
		}
		s.Source = *c.Source
	}
	if c.Custom != nil {
		h := NormalizeHex(*c.Custom)
		if h == "" {
			return errInvalid
		}
		s.Custom = h
	}
	if c.Tint != nil {
		s.Tint = *c.Tint
	}
	return nil
}
