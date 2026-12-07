//go:build goobdev

package theme

import (
	"os"
	"path/filepath"
)

// devFolder: GOOB_CONFIG_DIR, in development builds (-tags goobdev) only, and only an absolute path.
func devFolder() string {
	if d := os.Getenv(EnvFolder); d != "" && filepath.IsAbs(d) {
		return d
	}
	return ""
}
