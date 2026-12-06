//go:build windows

package theme

import (
	"path/filepath"

	"golang.org/x/sys/windows"
)

func systemFolder() (string, error) {
	d, err := windows.KnownFolderPath(windows.FOLDERID_RoamingAppData, 0)
	if err != nil {
		return "", err
	}
	return filepath.Join(d, "Goob"), nil
}
