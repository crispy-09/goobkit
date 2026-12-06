package theme

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"time"
)

// File names in the config folder.
const (
	FileName     = "theme.json"
	LockName     = "theme.lock"
	ExternalName = "external.json"
)

// LockWait is how long a writer waits for another app's lock before giving up (ErrBusy).
const LockWait = 2 * time.Second

// Store reads and writes theme.json in one folder.
type Store struct {
	Dir string
}

// NewStore uses the shared config folder (Folder).
func NewStore() (*Store, error) {
	d, err := Folder()
	if err != nil {
		return nil, err
	}
	return &Store{Dir: d}, nil
}

func (s *Store) path(name string) string { return filepath.Join(s.Dir, name) }

func readLimited(path string) ([]byte, bool, error) {
	f, err := os.Open(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, true, nil
	}
	if err != nil {
		return nil, false, err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, MaxFileSize+1))
	return data, false, err
}

func (s *Store) read() file {
	data, missing, err := readLimited(s.path(FileName))
	if err != nil {
		// Unreadable (permissions, I/O): like a broken file, defaults and no writing by resolvers.
		return file{settings: Defaults(), raw: nil, status: StatusBroken}
	}
	return parse(data, missing)
}

// Load reads theme.json with the contract's rules. It never fails: a missing, broken or newer file gives the
// defaults, and Status says which.
func (s *Store) Load() (Settings, Status) {
	f := s.read()
	return f.settings, f.status
}

// External reads external.json, or nil when it is missing or unusable.
func (s *Store) External() *External {
	data, missing, err := readLimited(s.path(ExternalName))
	if missing || err != nil {
		return nil
	}
	return parseExternal(data)
}

// State is what the frontend shows: the settings with the seed in effect.
func (s *Store) State() State {
	f := s.read()
	var ext *External
	if f.settings.Source == SourceExternal {
		ext = s.External()
	}
	return stateOf(f, ext)
}

// Update changes theme.json under the lock: it reads the file again, calls fn with the settings (fn returns false
// to change nothing), and writes the result atomically, keeping fields it doesn't know. Nothing is written when the
// result equals the file. The `derived` block is filled and repaired on every write, and repaired when fn changes
// nothing (derived.go). A newer file is never written (ErrNewer); a broken one only when user is true.
func (s *Store) Update(user bool, fn func(*Settings) bool) (written bool, err error) {
	if err := ensureFolder(s.Dir); err != nil {
		return false, err
	}
	unlock, err := lock(s.path(LockName), LockWait)
	if err != nil {
		return false, err
	}
	defer unlock()
	f := s.read()
	switch f.status {
	case StatusNewer:
		return false, ErrNewer
	case StatusBroken:
		if !user {
			return false, nil
		}
		f = file{settings: Defaults(), raw: map[string]json.RawMessage{}}
	}
	changed := fn(&f.settings)
	if !changed && f.status != StatusOK {
		return false, nil // nothing to change, and a missing file isn't created just to hold a repair
	}
	if f.raw == nil {
		f.raw = map[string]json.RawMessage{}
	}
	if fixed := s.syncDerived(&f, changed); !changed && !fixed {
		return false, nil // nothing changed and the block is right: the file isn't touched, not even to tidy it
	}
	data := f.encode()
	if old, _, err := readLimited(s.path(FileName)); err == nil && bytes.Equal(old, data) {
		return false, nil
	}
	return true, writeAtomic(s.Dir, s.path(FileName), data)
}

// writeAtomic writes data to a temporary file in dir (mode 0600) and renames it over path.
func writeAtomic(dir, path string, data []byte) error {
	tmp, err := os.CreateTemp(dir, ".theme-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Chmod(0o600); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}
