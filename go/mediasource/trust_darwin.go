//go:build darwin

package mediasource

import (
	"net"
	"os"
	"slices"
)

func sameUserFD(fd uintptr) bool {
	uid, ok := peerUID(fd)
	return ok && uid == os.Getuid()
}

type systemChecker struct{}

func (systemChecker) Ready() error {
	if OwnSigner().Kind == Unsigned {
		return ErrNotSigned
	}
	return nil
}

// Check: same user (getpeereid), then the peer's running code, named by its audit token, against each allowed
// identifier signed the way this program is: by the same Team ID, or, for a program whose certificate has no Team
// ID, with the same leaf certificate. An unsigned (ad hoc) program trusts nobody.
func (systemChecker) Check(c *net.UnixConn, allowed []string) (Peer, error) {
	me := OwnSigner()
	if me.Kind == Unsigned {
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
			if req := me.Requirement(id); req != "" && peerSatisfies(fd, req) {
				peer.Identifier = id
				return
			}
		}
		// A program signed with an identifier below an allowed one ("dev.goob.music.helper" under
		// "dev.goob.music"): its identifier is read from its file, then its running code is checked against exactly
		// that identifier and this program's signer, so the decision rests on the running code as above.
		st := peerStatic(fd)
		same := me.sameSigner(st.team, st.leaf)
		if same && ValidID(st.id) && Fits(st.id, allowed...) {
			if req := me.Requirement(st.id); req != "" && peerSatisfies(fd, req) {
				peer.Identifier = st.id
				return
			}
		}
		// Refused. If its file on disk is one of ours, it was replaced while it ran.
		if same && slices.Contains(allowed, st.id) {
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
