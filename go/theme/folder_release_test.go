//go:build !goobdev

package theme

import "testing"

// A build without the goobdev tag (every shipped app) ignores GOOB_CONFIG_DIR.
func TestFolderOverrideIgnored(t *testing.T) {
	want, _ := systemFolder()
	t.Setenv(EnvFolder, "/tmp/somewhere")
	if d, _ := Folder(); d == "/tmp/somewhere" || d != want {
		t.Fatalf("Folder() = %q, want the system folder %q", d, want)
	}
}
