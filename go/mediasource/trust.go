package mediasource

import (
	"errors"
	"net"
	"sort"
)

// Peer is who is at the other end of a connection, as far as the checks could tell.
type Peer struct {
	// Identifier is the allowlisted signing identifier the peer's running code satisfied (macOS). Empty where no
	// such check exists (Linux, Windows): there the peer's claims are taken at their word.
	Identifier string
}

// Refused is why a peer was refused, for the user. UpdatedWhileRunning is set (to the identifier) when the peer's
// file on disk is a Goob app of this team that was replaced while it ran.
type Refused struct {
	Reason              string
	UpdatedWhileRunning string
}

func (r *Refused) Error() string { return r.Reason }

// Checker runs checks 1 and 2 of the contract on a new connection, before any message is read.
type Checker interface {
	// Ready is nil when this program can check peers at all (on macOS: it has a Team ID of its own).
	Ready() error
	// Check returns the peer, or a *Refused.
	Check(c *net.UnixConn, allowed []string) (Peer, error)
}

// SystemChecker is the checker for this system: same user everywhere, and on macOS the signature check against
// the allowlist and this program's own Team ID.
func SystemChecker() Checker { return systemChecker{} }

// SameUserOnly checks only that the peer is the same user (check 1). It is for tests and development tools that
// run unsigned; a shipped program uses SystemChecker.
func SameUserOnly() Checker { return sameUser{} }

type sameUser struct{}

func (sameUser) Ready() error { return nil }
func (sameUser) Check(c *net.UnixConn, _ []string) (Peer, error) {
	ok := false
	err := withFD(c, func(fd uintptr) { ok = sameUserFD(fd) })
	if err != nil || !ok {
		return Peer{}, &Refused{Reason: "Another user's program"}
	}
	return Peer{}, nil
}

func withFD(c *net.UnixConn, f func(fd uintptr)) error {
	rc, err := c.SyscallConn()
	if err != nil {
		return err
	}
	return rc.Control(f)
}

func sortedKeys(m map[string]string) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

var errClosed = errors.New("closed")
