package theme

import (
	"bytes"
	"encoding/json"
	"sort"
)

// The `derived` block of theme.json (contracts/theme.md, "Apps that can't run the palette code"): for native apps
// that can't run paletteFromSeed, the writer stores what it makes of the seed in force. This file fills it and
// repairs it; the Store does that under the same lock and skip-when-unchanged rules as every other write.
//
//   - A write that leaves a seed in force keeps a block that is already right for that seed and tint (so writers
//     on different GoobKit versions don't take turns rewriting each other's numbers) and otherwise makes a new one.
//   - A write that leaves no seed in force (source `app`, or a wallpaper not found yet) removes the block.
//   - Noticing a missing, stale or malformed block while a seed is in force is a repair: Store.Update with a
//     function that changes nothing still writes the block. "Stale" means `for` or `tint` differ from what is in
//     force, or a colour is missing or not #rrggbb; it never means "different numbers from mine".
//   - Fields inside the block that this version doesn't know are kept when it is rewritten.

const derivedKey = "derived"

// seedInForce is the seed the file's settings put in force (stateOf, with external.json read when it matters).
func (s *Store) seedInForce(f file) string {
	var ext *External
	if f.settings.Source == SourceExternal {
		ext = s.External()
	}
	return stateOf(f, ext).Seed
}

func asObject(raw json.RawMessage) map[string]json.RawMessage {
	if len(raw) == 0 {
		return nil
	}
	var m map[string]json.RawMessage
	if json.Unmarshal(raw, &m) != nil {
		return nil
	}
	return m
}

func colourOK(raw json.RawMessage) bool {
	var s string
	return json.Unmarshal(raw, &s) == nil && hexPattern.MatchString(s)
}

func coloursOK(raw json.RawMessage) bool {
	m := asObject(raw)
	if m == nil {
		return false
	}
	for _, k := range []string{"accent", "accentText", "onAccent"} {
		if !colourOK(m[k]) {
			return false
		}
	}
	return true
}

// derivedValid says whether the block is right for the seed and tint in force.
func derivedValid(raw json.RawMessage, seed string, tint bool) bool {
	m := asObject(raw)
	if m == nil {
		return false
	}
	var from string
	var t bool
	if json.Unmarshal(m["for"], &from) != nil || NormalizeHex(from) != seed || json.Unmarshal(m["tint"], &t) != nil || t != tint {
		return false
	}
	return coloursOK(m["light"]) && coloursOK(m["dark"])
}

// objectJSON writes an object with the given fields first, in order, then the others sorted by name (compact).
func objectJSON(first []string, vals map[string]json.RawMessage) json.RawMessage {
	var b bytes.Buffer
	b.WriteByte('{')
	n := 0
	put := func(k string) {
		if n > 0 {
			b.WriteByte(',')
		}
		n++
		kb, _ := json.Marshal(k)
		b.Write(kb)
		b.WriteByte(':')
		b.Write(vals[k])
	}
	known := map[string]bool{}
	for _, k := range first {
		known[k] = true
		put(k)
	}
	var rest []string
	for k := range vals {
		if !known[k] {
			rest = append(rest, k)
		}
	}
	sort.Strings(rest)
	for _, k := range rest {
		var c bytes.Buffer
		if json.Compact(&c, vals[k]) != nil {
			continue
		}
		vals[k] = c.Bytes()
		put(k)
	}
	b.WriteByte('}')
	return b.Bytes()
}

func jsonOf(v any) json.RawMessage { b, _ := json.Marshal(v); return b }

// buildDerived makes the block for d, keeping the fields of old that this version doesn't know.
func buildDerived(old json.RawMessage, d Derived) json.RawMessage {
	top := asObject(old)
	if top == nil {
		top = map[string]json.RawMessage{}
	}
	colours := func(prev json.RawMessage, c Colours) json.RawMessage {
		m := asObject(prev)
		if m == nil {
			m = map[string]json.RawMessage{}
		}
		m["accent"], m["accentText"], m["onAccent"] = jsonOf(c.Accent), jsonOf(c.AccentText), jsonOf(c.OnAccent)
		return objectJSON([]string{"accent", "accentText", "onAccent"}, m)
	}
	top["for"], top["tint"] = jsonOf(d.For), jsonOf(d.Tint)
	top["light"], top["dark"] = colours(top["light"], d.Light), colours(top["dark"], d.Dark)
	return objectJSON([]string{"for", "tint", "light", "dark"}, top)
}

// syncDerived brings f's block in line with the seed in force. changed says the settings were just changed (a
// write is happening anyway): then a block with no seed behind it is removed. Otherwise only a missing or stale
// block, with a seed in force, is repaired.
func (s *Store) syncDerived(f *file, changed bool) (modified bool) {
	seed := s.seedInForce(*f)
	cur := f.raw[derivedKey]
	if seed == "" {
		if _, has := f.raw[derivedKey]; has && changed {
			delete(f.raw, derivedKey)
			return true
		}
		return false
	}
	if derivedValid(cur, seed, f.settings.Tint) {
		return false
	}
	if d, ok := Derive(seed, f.settings.Tint); ok {
		f.raw[derivedKey] = buildDerived(cur, d)
		return true
	}
	return false
}

// DerivedNeedsRepair says whether theme.json is readable and writable, has a seed in force, and lacks a right block.
func (s *Store) derivedNeedsRepair() bool {
	f := s.read()
	if f.status != StatusOK {
		return false
	}
	seed := s.seedInForce(f)
	return seed != "" && !derivedValid(f.raw[derivedKey], seed, f.settings.Tint)
}
