//go:build goobdev

package mediasource

// devTrust: built with -tags goobdev (tests and development tools). Only such builds can turn the signature checks
// off; a shipped program has no way to.
const devTrust = true

// SameUserOnly checks only that the peer is the same user (check 1). It exists only in goobdev builds, for tests
// and development tools that run unsigned.
func SameUserOnly() Checker { return sameUser{} }
