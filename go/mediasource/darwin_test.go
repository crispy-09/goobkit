//go:build darwin && goobdev

package mediasource

import (
	"errors"
	"testing"
)

// A test binary is signed ad hoc by the Go linker: it has no Team ID, so it trusts nobody and has no folder.
func TestAdHocTrustsNobody(t *testing.T) {
	if _, team := OwnIdentity(); team != "" {
		t.Skip("this test binary carries a Team ID")
	}
	if err := SystemChecker().Ready(); !errors.Is(err, ErrNotSigned) {
		t.Errorf("Ready: %v", err)
	}
	if _, err := RuntimeFolder(); !errors.Is(err, ErrNotSigned) {
		t.Errorf("RuntimeFolder: %v", err)
	}
	if _, err := Serve(Config{ID: "dev.goob.music", Handler: &fakeHandler{}}); !errors.Is(err, ErrNotSigned) {
		t.Errorf("Serve: %v", err)
	}
}

// The requirement string is the contract's, word for word.
func TestRequirement(t *testing.T) {
	want := `anchor apple generic and identifier "dev.goob.bar" and certificate leaf[subject.OU] = "ABCDE12345"`
	if got := Requirement("dev.goob.bar", "ABCDE12345"); got != want {
		t.Errorf("got %s", got)
	}
}
