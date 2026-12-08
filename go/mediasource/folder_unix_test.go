//go:build darwin || linux

package mediasource

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// The folder of certificate-signed builds is made one level at a time and every level is checked.
func TestEnsureFolderIn(t *testing.T) {
	base := t.TempDir()
	dir, err := ensureFolderIn(base, "Goob", "run")
	if err != nil || dir != filepath.Join(base, "Goob", "run") {
		t.Fatalf("%q %v", dir, err)
	}
	for _, d := range []string{filepath.Join(base, "Goob"), dir} {
		fi, err := os.Lstat(d)
		if err != nil || !fi.IsDir() || fi.Mode().Perm() != 0o700 {
			t.Errorf("%s: %v %v", d, fi.Mode(), err)
		}
	}
	// again: found, checked, fine
	if _, err := ensureFolderIn(base, "Goob", "run"); err != nil {
		t.Errorf("second time: %v", err)
	}

	// a symbolic link in the middle is not walked through
	b2 := t.TempDir()
	if err := os.Mkdir(filepath.Join(b2, "elsewhere"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(b2, "elsewhere"), filepath.Join(b2, "Goob")); err != nil {
		t.Fatal(err)
	}
	if _, err := ensureFolderIn(b2, "Goob", "run"); !errors.Is(err, ErrFolderUnusable) {
		t.Errorf("link in the middle: %v", err)
	}
	// nor at the end
	b3 := t.TempDir()
	os.Mkdir(filepath.Join(b3, "Goob"), 0o700)
	os.Mkdir(filepath.Join(b3, "other"), 0o700)
	os.Symlink(filepath.Join(b3, "other"), filepath.Join(b3, "Goob", "run"))
	if _, err := ensureFolderIn(b3, "Goob", "run"); !errors.Is(err, ErrFolderUnusable) {
		t.Errorf("link at the end: %v", err)
	}
	// an existing run/ open to others isn't used (nor changed)
	b4 := t.TempDir()
	os.MkdirAll(filepath.Join(b4, "Goob", "run"), 0o700)
	os.Chmod(filepath.Join(b4, "Goob", "run"), 0o755)
	if _, err := ensureFolderIn(b4, "Goob", "run"); !errors.Is(err, ErrFolderUnusable) {
		t.Errorf("open to others: %v", err)
	}
	// a file where a folder should be
	b5 := t.TempDir()
	os.WriteFile(filepath.Join(b5, "Goob"), nil, 0o600)
	if _, err := ensureFolderIn(b5, "Goob", "run"); !errors.Is(err, ErrFolderUnusable) {
		t.Errorf("a file: %v", err)
	}
}
