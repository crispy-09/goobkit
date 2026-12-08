package mediasource

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// Problems a program shows in its own settings, as the contract asks, in words for the user.
var (
	ErrNotSigned      = errors.New("This copy isn't signed by a developer, so it can't check other Goob apps and won't connect to them")
	ErrNoEntitlement  = errors.New("The Goob runtime folder isn't available (this copy lacks the App Group entitlement)")
	ErrFolderUnusable = errors.New("The Goob runtime folder isn't usable (a link, another owner, or open to others)")
	ErrPathTooLong    = errors.New("The path to the Goob runtime folder is too long for a socket (a user name over the limit)")
	ErrRunning        = errors.New("Another copy is already serving this source")
)

// ErrIDClash is returned when the lock is held by another source whose id has the same key.
type ErrIDClash struct{ Other string }

func (e ErrIDClash) Error() string { return "This source's id clashes with " + e.Other }

// RuntimeFolder finds or creates the Goob runtime folder for this user and checks it:
//
//	macOS:   run/ in the App Group container <TeamID>.dev.goob (the Team ID read from this program's signature);
//	         ~/Library/Application Support/Goob/run/ for a program signed with a certificate without a Team ID
//	Linux:   $XDG_RUNTIME_DIR/goob/, or /tmp/goob-<uid>/ without XDG_RUNTIME_DIR
//	Windows: %LOCALAPPDATA%\Goob\run\ (the known folder), with a DACL for the user alone
//
// A folder found as a symbolic link, with another owner or open to others is not used (ErrFolderUnusable).
func RuntimeFolder() (string, error) { return runtimeFolder() }

// certFolder is the runtime folder of programs signed with a certificate without a Team ID, below
// ~/Library/Application Support (macOS): Goob/run, beside the suite theme's Goob/config.
var certFolder = []string{"Goob", "run"}

// socketPathLimit is sun_path's size including the terminating zero.
func socketPathOK(path string) bool { return len(path) < sunPathSize }

// files are a source's three files in the folder.
type files struct {
	folder, key                   string
	lock, sock, desc, tmp, sockNm string
}

func filesFor(folder, id string) files {
	k := Key(id)
	return files{
		folder: folder, key: k,
		lock:   filepath.Join(folder, k+".lock"),
		sock:   filepath.Join(folder, k+".sock"),
		desc:   filepath.Join(folder, k+".json"),
		tmp:    filepath.Join(folder, k+".tmp"),
		sockNm: k + ".sock",
	}
}

// writeAtomic writes data to tmp (mode 0600) and renames it over path.
func writeAtomic(tmp, path string, data []byte) error {
	f, err := os.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	if _, err := f.Write(data); err != nil {
		f.Close()
		os.Remove(tmp)
		return err
	}
	if err := f.Close(); err != nil {
		os.Remove(tmp)
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		os.Remove(tmp)
		return fmt.Errorf("descriptor: %w", err)
	}
	return nil
}
