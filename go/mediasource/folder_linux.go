//go:build linux

package mediasource

import (
	"fmt"
	"os"
	"path/filepath"
)

// sun_path on Linux: 108 bytes with the terminating zero.
const sunPathSize = 108

// runtimeFolder: $XDG_RUNTIME_DIR/goob/, or /tmp/goob-<uid>/ when XDG_RUNTIME_DIR is unset. Not tried.
func runtimeFolder() (string, error) {
	if x := os.Getenv("XDG_RUNTIME_DIR"); x != "" && filepath.IsAbs(x) {
		return ensureFolder(filepath.Join(x, "goob"))
	}
	return ensureFolder(fmt.Sprintf("/tmp/goob-%d", os.Getuid()))
}
