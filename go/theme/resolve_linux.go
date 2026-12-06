//go:build linux

package theme

// Written from the XDG desktop portal, GNOME and KDE Plasma documentation. Built, not run.

import (
	"bufio"
	"fmt"
	"math"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/godbus/dbus/v5"
)

type systemInputs struct{}

// Accent asks the desktop portal for org.freedesktop.appearance accent-color: three doubles 0–1 (GNOME 47+,
// KDE Plasma 6). Desktops without it have no accent colour here.
func (systemInputs) Accent() (string, bool) {
	conn, err := dbus.SessionBus() // shared connection, not closed
	if err != nil {
		return "", false
	}
	obj := conn.Object("org.freedesktop.portal.Desktop", "/org/freedesktop/portal/desktop")
	var v dbus.Variant
	call := obj.Call("org.freedesktop.portal.Settings.ReadOne", 0, "org.freedesktop.appearance", "accent-color")
	if call.Err != nil {
		// Older portals have only Read, which wraps the value in one more variant.
		call = obj.Call("org.freedesktop.portal.Settings.Read", 0, "org.freedesktop.appearance", "accent-color")
		if call.Err != nil {
			return "", false
		}
	}
	if call.Store(&v) != nil {
		return "", false
	}
	for i := 0; i < 2; i++ {
		if inner, ok := v.Value().(dbus.Variant); ok {
			v = inner
		}
	}
	var rgb []float64
	switch t := v.Value().(type) {
	case []any:
		for _, x := range t {
			if f, ok := x.(float64); ok {
				rgb = append(rgb, f)
			}
		}
	case []float64:
		rgb = t
	}
	if len(rgb) != 3 {
		return "", false
	}
	for _, c := range rgb {
		if c < 0 || c > 1 || math.IsNaN(c) {
			return "", false // the portal's "not set" is out of range
		}
	}
	to := func(c float64) int { return int(math.Round(c * 255)) }
	return fmt.Sprintf("#%02x%02x%02x", to(rgb[0]), to(rgb[1]), to(rgb[2])), true
}

func (systemInputs) Wallpaper() (string, bool) {
	desktop := strings.ToUpper(os.Getenv("XDG_CURRENT_DESKTOP"))
	if strings.Contains(desktop, "KDE") {
		if p, ok := kdeWallpaper(); ok {
			return p, true
		}
	}
	return gnomeWallpaper()
}

func (systemInputs) WallpaperSeed(path string) (string, bool) { return seedFromFile(path) }

func gsettings(schema, key string) string {
	ctx := exec.Command("gsettings", "get", schema, key)
	done := make(chan struct{})
	var out []byte
	var err error
	go func() { out, err = ctx.Output(); close(done) }()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		ctx.Process.Kill()
		return ""
	}
	if err != nil {
		return ""
	}
	return strings.Trim(strings.TrimSpace(string(out)), "'\"")
}

// gnomeWallpaper reads org.gnome.desktop.background picture-uri, or picture-uri-dark when the desktop is dark.
func gnomeWallpaper() (string, bool) {
	key := "picture-uri"
	if gsettings("org.gnome.desktop.interface", "color-scheme") == "prefer-dark" {
		key = "picture-uri-dark"
	}
	p := fileFromURI(gsettings("org.gnome.desktop.background", key))
	if p == "" && key != "picture-uri" {
		p = fileFromURI(gsettings("org.gnome.desktop.background", "picture-uri"))
	}
	return p, p != ""
}

func fileFromURI(s string) string {
	if s == "" {
		return ""
	}
	if strings.HasPrefix(s, "file://") {
		u, err := url.Parse(s)
		if err != nil {
			return ""
		}
		s = u.Path
	}
	if !filepath.IsAbs(s) {
		return ""
	}
	return s
}

// kdeWallpaper reads Image= in a [Containments][…][Wallpaper][org.kde.image][General] group of
// ~/.config/plasma-org.kde.plasma.desktop-appletsrc. The value is a file, or a wallpaper package folder whose
// pictures are in contents/images/ (the largest is taken).
func kdeWallpaper() (string, bool) {
	cfg := os.Getenv("XDG_CONFIG_HOME")
	if !filepath.IsAbs(cfg) {
		home, _ := os.UserHomeDir()
		cfg = filepath.Join(home, ".config")
	}
	f, err := os.Open(filepath.Join(cfg, "plasma-org.kde.plasma.desktop-appletsrc"))
	if err != nil {
		return "", false
	}
	defer f.Close()
	in := false
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if strings.HasPrefix(line, "[") {
			in = strings.HasPrefix(line, "[Containments]") && strings.HasSuffix(line, "[Wallpaper][org.kde.image][General]")
			continue
		}
		if !in || !strings.HasPrefix(line, "Image=") {
			continue
		}
		p := fileFromURI(strings.TrimPrefix(line, "Image="))
		if p == "" {
			continue
		}
		if st, err := os.Stat(p); err == nil && st.IsDir() {
			p = largestImage(filepath.Join(p, "contents", "images"))
		}
		if p != "" {
			return p, true
		}
	}
	return "", false
}

func largestImage(dir string) string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return ""
	}
	type cand struct {
		path string
		size int64
	}
	var cs []cand
	for _, e := range entries {
		ext := strings.ToLower(filepath.Ext(e.Name()))
		if ext != ".jpg" && ext != ".jpeg" && ext != ".png" {
			continue
		}
		if info, err := e.Info(); err == nil {
			cs = append(cs, cand{filepath.Join(dir, e.Name()), info.Size()})
		}
	}
	if len(cs) == 0 {
		return ""
	}
	sort.Slice(cs, func(i, j int) bool { return cs[i].size > cs[j].size })
	return cs[0].path
}
