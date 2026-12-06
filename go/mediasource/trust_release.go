//go:build !goobdev

package mediasource

// devTrust is false in every normal build: there is no checker that skips the signature checks (see trust_dev.go).
const devTrust = false
