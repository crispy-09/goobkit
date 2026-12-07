//go:build goobdev

package theme

import "testing"

func TestFolderOverride(t *testing.T) {
	t.Setenv(EnvFolder, "/tmp/somewhere")
	if d, _ := Folder(); d != "/tmp/somewhere" {
		t.Fatal(d)
	}
	t.Setenv(EnvFolder, "relative/folder")
	if d, _ := Folder(); d == "relative/folder" {
		t.Fatal("a relative GOOB_CONFIG_DIR was taken")
	}
}
