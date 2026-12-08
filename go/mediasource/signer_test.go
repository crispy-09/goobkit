package mediasource

import (
	"crypto/sha1"
	"encoding/hex"
	"testing"
)

// Which trust mode a signature gives, and the requirement each mode holds a peer to.
func TestSignerFrom(t *testing.T) {
	leaf := []byte("a certificate's DER bytes")
	sum := sha1.Sum(leaf)
	hash := hex.EncodeToString(sum[:])
	cases := []struct {
		name       string
		team       string
		leaf       []byte
		kind       SignerKind
		wantTeam   string
		wantCert   string
		requiredBy string // the requirement for dev.goob.bar
	}{
		{"team", "ABCDE12345", leaf, SignedByTeam, "ABCDE12345", "",
			`anchor apple generic and identifier "dev.goob.bar" and certificate leaf[subject.OU] = "ABCDE12345"`},
		{"team, no certificate read", "ABCDE12345", nil, SignedByTeam, "ABCDE12345", "",
			`anchor apple generic and identifier "dev.goob.bar" and certificate leaf[subject.OU] = "ABCDE12345"`},
		{"own certificate", "", leaf, SignedByCertificate, "", hash,
			`identifier "dev.goob.bar" and certificate leaf = H"` + hash + `"`},
		{"ad hoc", "", nil, Unsigned, "", "", ""},
		{"ad hoc, empty certificate", "", []byte{}, Unsigned, "", "", ""},
		{"malformed team with a certificate", "abcde12345", leaf, Unsigned, "", "", ""},
		{"team too short", "ABCDE1234", leaf, Unsigned, "", "", ""},
		{"team with a quote", `ABCDE1234"`, leaf, Unsigned, "", "", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := signerFrom("dev.goob.bar", c.team, c.leaf)
			if s.Kind != c.kind || s.Team != c.wantTeam || s.Certificate != c.wantCert || s.Identifier != "dev.goob.bar" {
				t.Fatalf("got %+v", s)
			}
			if got := s.Requirement("dev.goob.bar"); got != c.requiredBy {
				t.Errorf("requirement %q, want %q", got, c.requiredBy)
			}
		})
	}
}

// An identifier that isn't a valid id, or a hash or team that isn't well formed, never makes a requirement (nothing
// from outside can be written into the requirement's text).
func TestSignerRequirementRefusesBadInput(t *testing.T) {
	good := Signer{Kind: SignedByCertificate, Certificate: "0123456789abcdef0123456789abcdef01234567"}
	for _, id := range []string{"", `dev.goob.bar" or anchor apple`, "dev goob", "dev.goob.bar\n"} {
		if r := good.Requirement(id); r != "" {
			t.Errorf("%q gave %q", id, r)
		}
	}
	for _, s := range []Signer{
		{Kind: SignedByCertificate, Certificate: "0123456789ABCDEF0123456789ABCDEF01234567"}, // upper case: not what signerFrom makes
		{Kind: SignedByCertificate, Certificate: `0123" or anchor apple`},
		{Kind: SignedByCertificate},
		{Kind: SignedByTeam, Team: `ABCDE" or anchor apple`},
		{Kind: SignedByTeam},
		{Kind: Unsigned, Team: "ABCDE12345", Certificate: "0123456789abcdef0123456789abcdef01234567"},
	} {
		if r := s.Requirement("dev.goob.bar"); r != "" {
			t.Errorf("%+v gave %q", s, r)
		}
	}
}

// A team-signed program never counts a certificate-signed file as its own, nor the other way round.
func TestSameSigner(t *testing.T) {
	leaf, other := []byte("leaf"), []byte("another leaf")
	team := signerFrom("dev.goob.bar", "ABCDE12345", leaf)
	cert := signerFrom("dev.goob.bar", "", leaf)
	adhoc := signerFrom("dev.goob.bar", "", nil)
	cases := []struct {
		name string
		s    Signer
		team string
		leaf []byte
		want bool
	}{
		{"team, same team", team, "ABCDE12345", other, true},
		{"team, other team", team, "ZZZZZ99999", leaf, false},
		{"team, no team but its certificate", team, "", leaf, false},
		{"certificate, same", cert, "", leaf, true},
		{"certificate, other certificate", cert, "", other, false},
		{"certificate, ad hoc", cert, "", nil, false},
		{"certificate, a team file with the same leaf", cert, "ABCDE12345", leaf, false},
		{"ad hoc, anything", adhoc, "", nil, false},
	}
	for _, c := range cases {
		if got := c.s.sameSigner(c.team, c.leaf); got != c.want {
			t.Errorf("%s: got %v", c.name, got)
		}
	}
}

func TestCertificateRequirement(t *testing.T) {
	want := `identifier "dev.goob.music" and certificate leaf = H"0123456789abcdef0123456789abcdef01234567"`
	if got := CertificateRequirement("dev.goob.music", "0123456789abcdef0123456789abcdef01234567"); got != want {
		t.Errorf("got %s", got)
	}
}
