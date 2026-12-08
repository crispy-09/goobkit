package mediasource

import (
	"crypto/sha1"
	"encoding/hex"
	"errors"
	"fmt"
	"net"
	"regexp"
	"sort"
)

// SignerKind is how a program is signed, which decides whom it trusts on macOS (contract, check 2).
type SignerKind int

const (
	// Unsigned: ad hoc or no signature at all. Such a program trusts nobody.
	Unsigned SignerKind = iota
	// SignedByTeam: a certificate with a developer Team ID (Apple Development, Developer ID). Peers must be signed
	// by the same team, through Apple's chain.
	SignedByTeam
	// SignedByCertificate: a real certificate without a Team ID, such as one the user made in Keychain Access.
	// Peers must be signed with exactly the same leaf certificate.
	SignedByCertificate
)

func (k SignerKind) String() string {
	switch k {
	case SignedByTeam:
		return "team"
	case SignedByCertificate:
		return "own certificate"
	default:
		return "ad hoc: nobody"
	}
}

// Signer is what a program's own signature says, as far as trust goes.
type Signer struct {
	Kind       SignerKind
	Identifier string
	// Team is the Team ID (SignedByTeam only).
	Team string
	// Certificate is the SHA-1 of the leaf certificate's DER bytes, lowercase hex: the hash a code requirement's
	// `certificate leaf = H"..."` compares (SignedByCertificate only).
	Certificate string
}

var (
	teamPattern = regexp.MustCompile(`^[A-Z0-9]{10}$`)
	certPattern = regexp.MustCompile(`^[0-9a-f]{40}$`)
)

// signerFrom decides the kind from a signature's identifier, Team ID and leaf certificate. A Team ID that is
// present but malformed is treated as no signature at all rather than guessed at.
func signerFrom(identifier, team string, leaf []byte) Signer {
	s := Signer{Identifier: identifier}
	switch {
	case teamPattern.MatchString(team):
		s.Kind, s.Team = SignedByTeam, team
	case team != "":
		// neither a team nor plainly without one: trust nobody
	case len(leaf) > 0:
		s.Kind, s.Certificate = SignedByCertificate, certHash(leaf)
	}
	return s
}

func certHash(der []byte) string {
	h := sha1.Sum(der)
	return hex.EncodeToString(h[:])
}

// Requirement is the code requirement a team-signed program holds an allowlisted peer to: Apple-anchored, this
// identifier, and a leaf certificate of the given team.
func Requirement(identifier, team string) string {
	return fmt.Sprintf(`anchor apple generic and identifier "%s" and certificate leaf[subject.OU] = "%s"`, identifier, team)
}

// CertificateRequirement is the code requirement a program signed with a certificate without a Team ID holds an
// allowlisted peer to: this identifier, signed with exactly this leaf certificate (sha1 is its SHA-1, hex). No
// anchor is named: the certificate is pinned itself, so only code signed with its private key satisfies it.
func CertificateRequirement(identifier, sha1 string) string {
	return fmt.Sprintf(`identifier "%s" and certificate leaf = H"%s"`, identifier, sha1)
}

// Requirement is what this signer holds a peer signed as identifier to, or "" when it trusts nobody (unsigned, or
// an identifier or hash that can't be written into a requirement safely).
func (s Signer) Requirement(identifier string) string {
	if !ValidID(identifier) {
		return ""
	}
	switch s.Kind {
	case SignedByTeam:
		if teamPattern.MatchString(s.Team) {
			return Requirement(identifier, s.Team)
		}
	case SignedByCertificate:
		if certPattern.MatchString(s.Certificate) {
			return CertificateRequirement(identifier, s.Certificate)
		}
	}
	return ""
}

// sameSigner: whether another program's file on disk is signed the way this one is (same team, or same
// certificate without a team). Used only to word a refusal and to find a sub-identifier to check; the decision
// itself is always a requirement checked against the running code.
func (s Signer) sameSigner(team string, leaf []byte) bool {
	switch s.Kind {
	case SignedByTeam:
		return team == s.Team
	case SignedByCertificate:
		return team == "" && len(leaf) > 0 && certHash(leaf) == s.Certificate
	}
	return false
}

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
	// Ready is nil when this program can check peers at all (on macOS: it is signed with a certificate, with a Team
	// ID or without one).
	Ready() error
	// Check returns the peer, or a *Refused.
	Check(c *net.UnixConn, allowed []string) (Peer, error)
}

// SystemChecker is the checker for this system: same user everywhere, and on macOS the signature check against
// the allowlist and this program's own signer (its Team ID, or its certificate when it has no Team ID).
func SystemChecker() Checker { return systemChecker{} }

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
