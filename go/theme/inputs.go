package theme

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"os"
	"strings"
)

// Inputs are where the seed for the "system" and "wallpaper" sources comes from. SystemInputs is this system's;
// tests and tools pass their own.
type Inputs interface {
	// Accent is the system's accent colour as "#rrggbb".
	Accent() (string, bool)
	// Wallpaper is the path of the desktop picture. Cheap: called every few seconds.
	Wallpaper() (string, bool)
	// WallpaperSeed decodes the picture and finds its seed. Called only when the picture has changed.
	WallpaperSeed(path string) (string, bool)
}

// AppearanceInput is an optional part of Inputs: the system's light or dark preference, for a system whose web view
// doesn't follow it by itself (Linux: WebKitGTK on GTK 3 follows only the GTK theme, not the desktop's dark style).
// It returns "dark", "light", or "" when the system states no preference or can't be asked. Cheap: called every
// few seconds.
type AppearanceInput interface {
	Appearance() string
}

// SystemInputs returns this system's accent colour and wallpaper (see resolve_<system>.go).
func SystemInputs() Inputs { return systemInputs{} }

// seedFromFile decodes a JPEG, PNG or GIF and finds its seed (Linux, Windows; macOS uses ImageIO).
func seedFromFile(path string) (string, bool) {
	f, err := os.Open(path)
	if err != nil {
		return "", false
	}
	defer f.Close()
	img, _, err := image.Decode(f)
	if err != nil {
		return "", false
	}
	return SeedFromImage(img)
}

func fingerprint(parts ...string) string {
	h := sha256.Sum256([]byte(strings.Join(parts, "\x00")))
	return hex.EncodeToString(h[:6])
}

// resolveInput looks at the input for a source (cheaply) and returns what seedFrom should be, and how to find the
// seed if it isn't that already. The wallpaper falls back to the accent colour, and that to nothing.
func resolveInput(in Inputs, source string) (from string, seed func() string) {
	accent, accentOK := in.Accent()
	accent = NormalizeHex(accent)
	accentOK = accentOK && accent != ""
	none := func() string { return "" }
	switch source {
	case SourceSystem:
		if !accentOK {
			return SourceSystem + ":none", none
		}
		return SourceSystem + ":" + fingerprint("accent", accent), func() string { return accent }
	case SourceWallpaper:
		if path, ok := in.Wallpaper(); ok {
			if st, err := os.Stat(path); err == nil && !st.IsDir() {
				fp := fingerprint("wallpaper", path, fmt.Sprint(st.Size()), fmt.Sprint(st.ModTime().UnixNano()), accent)
				return SourceWallpaper + ":" + fp, func() string {
					if s, ok := in.WallpaperSeed(path); ok {
						return NormalizeHex(s)
					}
					if accentOK {
						return accent
					}
					return ""
				}
			}
		}
		if accentOK {
			return SourceWallpaper + ":" + fingerprint("accent", accent), func() string { return accent }
		}
		return SourceWallpaper + ":none", none
	}
	return "", none
}
