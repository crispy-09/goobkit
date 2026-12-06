//go:build windows

package theme

// Written from Microsoft's documentation and the registry values Windows 10 and 11 use. Built, not run.

import (
	"fmt"
	"os"
	"path/filepath"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

type systemInputs struct{}

// Accent reads HKCU\Software\Microsoft\Windows\DWM\AccentColor, a DWORD 0xAABBGGRR.
func (systemInputs) Accent() (string, bool) {
	k, err := registry.OpenKey(registry.CURRENT_USER, `Software\Microsoft\Windows\DWM`, registry.QUERY_VALUE)
	if err != nil {
		return "", false
	}
	defer k.Close()
	v, _, err := k.GetIntegerValue("AccentColor")
	if err != nil {
		return "", false
	}
	r, g, b := v&0xff, (v>>8)&0xff, (v>>16)&0xff
	return fmt.Sprintf("#%02x%02x%02x", r, g, b), true
}

// Wallpaper reads HKCU\Control Panel\Desktop\WallPaper; when that file is gone (a picture since deleted, or a
// slideshow), the copy Windows keeps: %APPDATA%\Microsoft\Windows\Themes\TranscodedWallpaper.
func (systemInputs) Wallpaper() (string, bool) {
	if k, err := registry.OpenKey(registry.CURRENT_USER, `Control Panel\Desktop`, registry.QUERY_VALUE); err == nil {
		p, _, err := k.GetStringValue("WallPaper")
		k.Close()
		if err == nil && p != "" {
			if st, err := os.Stat(p); err == nil && !st.IsDir() {
				return p, true
			}
		}
	}
	if d, err := windows.KnownFolderPath(windows.FOLDERID_RoamingAppData, 0); err == nil {
		p := filepath.Join(d, "Microsoft", "Windows", "Themes", "TranscodedWallpaper")
		if st, err := os.Stat(p); err == nil && !st.IsDir() {
			return p, true
		}
	}
	return "", false
}

func (systemInputs) WallpaperSeed(path string) (string, bool) { return seedFromFile(path) }
