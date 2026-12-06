//go:build darwin || linux

package mediasource

import (
	"errors"
	"io/fs"
	"os"

	"golang.org/x/sys/unix"
)

// ensureFolder makes dir (mode 0700) if it is missing, then checks it: a directory (not a symbolic link), owned by
// this user, with no permissions for group or others. A "file exists" error from a race with another app is fine.
func ensureFolder(dir string) (string, error) {
	if err := unix.Mkdir(dir, 0o700); err != nil && !errors.Is(err, fs.ErrExist) {
		return "", ErrFolderUnusable
	}
	if err := checkFolder(dir); err != nil {
		return "", err
	}
	return dir, nil
}

func checkFolder(dir string) error {
	var st unix.Stat_t
	if err := unix.Lstat(dir, &st); err != nil {
		return ErrFolderUnusable
	}
	if st.Mode&unix.S_IFMT != unix.S_IFDIR || int(st.Uid) != os.Getuid() || st.Mode&0o077 != 0 {
		return ErrFolderUnusable
	}
	return nil
}

// lockFile takes the exclusive, non-blocking lock on path (created mode 0600). It is held until release.
func lockFile(path string) (release func(), err error) {
	fd, err := unix.Open(path, unix.O_RDWR|unix.O_CREAT|unix.O_CLOEXEC, 0o600)
	if err != nil {
		return nil, err
	}
	if err := unix.Flock(fd, unix.LOCK_EX|unix.LOCK_NB); err != nil {
		unix.Close(fd)
		if errors.Is(err, unix.EWOULDBLOCK) {
			return nil, ErrRunning
		}
		return nil, err
	}
	return func() { unix.Flock(fd, unix.LOCK_UN); unix.Close(fd) }, nil
}
