package theme

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
)

// EnvFolder names the development setting that replaces the config folder (tests, two copies against a scratch
// folder). It is read only by builds with the goobdev tag (folder_dev.go); any other build ignores it, so nothing
// in a shipped app can be pointed at another folder through its environment.
const EnvFolder = "GOOB_CONFIG_DIR"

// Folder returns the shared config folder (contracts/theme.md, "Where it lives"), without creating it:
//
//	macOS:   config/ in the App Group container <TeamID>.dev.goob (from the program's own signature);
//	         ~/Library/Application Support/Goob/config/ for a build without a Team ID
//	Linux:   $XDG_CONFIG_HOME/goob/, or ~/.config/goob/
//	Windows: %APPDATA%\Goob\ (FOLDERID_RoamingAppData)
//
// In a build with the goobdev tag, GOOB_CONFIG_DIR replaces it when set (an absolute path); other builds ignore it.
func Folder() (string, error) {
	if d := devFolder(); d != "" {
		return d, nil
	}
	return systemFolder()
}

func ensureFolder(dir string) error {
	if err := os.MkdirAll(dir, 0o700); err != nil && !errors.Is(err, fs.ErrExist) {
		return err
	}
	return nil
}

func fallbackFolder() (string, error) {
	d, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(d, "Goob", "config"), nil
}
