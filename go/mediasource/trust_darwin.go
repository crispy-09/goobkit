//go:build darwin

package mediasource

import (
	"fmt"
	"net"
	"os"
	"slices"
)

func sameUserFD(fd uintptr) bool {
	uid, ok := peerUID(fd)
	return ok && uid == os.Getuid()
}

// Requirement is the code requirement an allowlisted peer must satisfy: Apple-anchored, this identifier, and a
// leaf certificate of the given team.
func Requirement(identifier, team string) string {
	return fmt.Sprintf(`anchor apple generic and identifier "%s" and certificate leaf[subject.OU] = "%s"`, identifier, team)
}

type systemChecker struct{}

func (systemChecker) Ready() error {
	if _, team := OwnIdentity(); team == "" {
		return ErrNotSigned
	}
	return nil
}

// Check: same user (getpeereid), then the peer's running code, named by its audit token, against each allowed
// identifier with this program's own Team ID. An app without a Team ID trusts nobody.
func (systemChecker) Check(c *net.UnixConn, allowed []string) (Peer, error) {
	_, team := OwnIdentity()
	if team == "" {
		return Peer{}, &Refused{Reason: ErrNotSigned.Error()}
	}
	var peer Peer
	var refused *Refused
	err := withFD(c, func(fd uintptr) {
		if !sameUserFD(fd) {
			refused = &Refused{Reason: "Another user's program"}
			return
		}
		for _, id := range allowed {
			if !ValidID(id) {
				continue
			}
			if peerSatisfies(fd, Requirement(id, team)) {
				peer.Identifier = id
				return
			}
		}
		// Refused. If its file on disk is one of ours, it was replaced while it ran.
		st := peerStatic(fd)
		if st.team == team && slices.Contains(allowed, st.id) {
			refused = &Refused{Reason: "Was updated while it was running; quit and reopen it", UpdatedWhileRunning: st.id}
			return
		}
		refused = &Refused{Reason: "Not one of the Goob apps signed by this developer"}
	})
	if err != nil {
		return Peer{}, &Refused{Reason: "The connection couldn't be checked"}
	}
	if refused != nil {
		return Peer{}, refused
	}
	return peer, nil
}
