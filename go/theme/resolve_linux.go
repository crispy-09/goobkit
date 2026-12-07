//go:build linux

package theme

// Written from the XDG desktop portal, GNOME and KDE Plasma documentation. The portal's accent colour and colour
// scheme were run on Linux (Hyprland) against a stand-in portal; the GNOME and KDE wallpaper paths have not been run.

import (
	"bufio"
	"context"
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

// portalSetting reads one org.freedesktop.appearance setting from the desktop portal, unwrapped. ReadOne is the
// current method; older portals have only Read, which wraps the value in one more variant.
func portalSetting(key string) (any, bool) {
	conn, err := dbus.SessionBus() // shared connection, not closed
	if err != nil {
		return nil, false
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	obj := conn.Object("org.freedesktop.portal.Desktop", "/org/freedesktop/portal/desktop")
	var v dbus.Variant
	call := obj.CallWithContext(ctx, "org.freedesktop.portal.Settings.ReadOne", 0, "org.freedesktop.appearance", key)
	if call.Err != nil {
		call = obj.CallWithContext(ctx, "org.freedesktop.portal.Settings.Read", 0, "org.freedesktop.appearance", key)
		if call.Err != nil {
			return nil, false
		}
	}
	if call.Store(&v) != nil {
		return nil, false
	}
	for i := 0; i < 2; i++ {
		if inner, ok := v.Value().(dbus.Variant); ok {
			v = inner
		}
	}
	return v.Value(), true
}

// Accent asks the desktop portal for org.freedesktop.appearance accent-color: three doubles 0–1 (GNOME 47+,
// KDE Plasma 6). Desktops without it have no accent colour here.
func (systemInputs) Accent() (string, bool) {
	val, ok := portalSetting("accent-color")
	if !ok {
		return "", false
	}
	var rgb []float64
	switch t := val.(type) {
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

// Appearance asks the desktop portal for org.freedesktop.appearance color-scheme: 1 prefers dark, 2 prefers light,
// 0 no preference. WebKitGTK on GTK 3 doesn't follow it (only a dark GTK theme), so the apps apply it themselves.
func (systemInputs) Appearance() string {
	val, ok := portalSetting("color-scheme")
	if !ok {
		return ""
	}
	switch n, _ := val.(uint32); n {
	case 1:
		return AppearanceDark
	case 2:
		return AppearanceLight
	}
	return ""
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
