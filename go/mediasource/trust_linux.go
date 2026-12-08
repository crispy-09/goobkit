//go:build linux

package mediasource

import (
	"net"
	"os"

	"golang.org/x/sys/unix"
)

// OwnIdentity has no meaning on Linux: there is no signature to read.
func OwnIdentity() (identifier, team string) { return "", "" }

// OwnSigner has no meaning on Linux either: the zero Signer.
func OwnSigner() Signer { return Signer{} }

// sameUserFD: SO_PEERCRED. Not tried.
func sameUserFD(fd uintptr) bool {
	cred, err := unix.GetsockoptUcred(int(fd), unix.SOL_SOCKET, unix.SO_PEERCRED)
	return err == nil && int(cred.Uid) == os.Getuid()
}

type systemChecker struct{}

func (systemChecker) Ready() error { return nil }

// Check: check 1 only. Linux has no equivalent of check 2 for unsigned personal builds (the contract's "What this
// does not protect against").
func (systemChecker) Check(c *net.UnixConn, _ []string) (Peer, error) {
	return sameUser{}.Check(c, nil)
}
