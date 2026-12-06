// Package mediasource is GoobKit's Go helper for the media source contract (contracts/media-source.md, protocol 1).
//
// It holds everything a source needs that doesn't depend on what the source plays: the runtime folder on each
// system, the key file names, the lock, the descriptor, the socket server with the trust checks, the handshake,
// subscriptions, coalesced state, the queue window and paging, lyrics and length caps, request validation and
// reply deadlines, and the rule that a consumer more than 64 messages behind is disconnected. A source supplies the
// data (Publish*) and carries out commands (Handler).
//
// It also has a small consumer (Dial), used by tests and tools, and later by GoobLink.
//
// What has been run: macOS only. The Linux and Windows code paths are written from the contract and compile, but
// haven't been run (see README.md).
package mediasource

import (
	"crypto/sha256"
	"encoding/hex"
	"regexp"
	"strings"
)

// Contract is the descriptor's `contract` value.
const Contract = "goob.media-source"

// Protocols are the protocol versions this package speaks.
var Protocols = []int{1}

// Kinds of source (descriptor and welcome `kind`).
const (
	KindLibrary   = "library"
	KindStreaming = "streaming"
	KindSystem    = "system"
)

// KnownSources is the consumers' compiled list of first-party sources: signing identifier → name.
// dev.goob.testsource belongs on it in development builds only (DevSources).
var KnownSources = map[string]string{
	"dev.goob.music": "GoobMusic",
}

// DevSources are added to KnownSources by development builds of a consumer.
var DevSources = map[string]string{
	"dev.goob.testsource": "Test source",
}

// KnownConsumers is the sources' compiled list of consumers: signing identifier → the name a refusal uses (a
// source refuses before `hello`, so it has no name from the consumer itself).
var KnownConsumers = map[string]string{
	"dev.goob.bar":     "GoobBar",
	"dev.goob.link":    "GoobLink",
	"dev.gooblink.mac": "GoobLink",
}

var idPattern = regexp.MustCompile(`^[A-Za-z0-9.-]+$`)

// ValidID reports whether id is a valid source id: 1 to 128 bytes of A–Z a–z 0–9 . -
func ValidID(id string) bool {
	return len(id) >= 1 && len(id) <= 128 && idPattern.MatchString(id)
}

// Key is a source's file name stem in the runtime folder: the first 12 hex digits of the SHA-256 of the id.
func Key(id string) string {
	sum := sha256.Sum256([]byte(id))
	return hex.EncodeToString(sum[:6])
}

// Fits reports whether id equals one of identifiers or lies below one (`<identifier>.…`): the rule for a known
// source id, and for which ids a program signed as an identifier may serve (check 3).
func Fits(id string, identifiers ...string) bool {
	for _, p := range identifiers {
		if id == p || strings.HasPrefix(id, p+".") {
			return true
		}
	}
	return false
}
