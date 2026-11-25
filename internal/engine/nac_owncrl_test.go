package engine

import (
	"crypto/x509"
	"encoding/pem"
	"testing"

	"github.com/noahzmr/testudo/internal/pki"
	"github.com/noahzmr/testudo/internal/secrets"
)

// TestNACOwnCRLFollowsTheAuthority: the CRL of Testudo's own authority is
// made again when the authority in the secret store is another one. In the
// lab a node made its CRL before the cluster's secret store reached it; the
// cached CRL of its first authority made FreeRADIUS refuse every client
// certificate of the cluster's ("unable to get certificate CRL").
func TestNACOwnCRLFollowsTheAuthority(t *testing.T) {
	e := &Engine{}
	e.conf.secrets = secrets.Store{Dir: t.TempDir()}
	first := e.nacOwnCRL("nac")
	if first == "" || e.nacOwnCRL("nac") != first {
		t.Fatal("the CRL is not kept between changes")
	}

	// The replicated store brings the cluster's authority.
	e.conf.secrets = secrets.Store{Dir: t.TempDir()}
	caPEM, err := (pki.CA{Secrets: e.conf.secrets, Name: "nac"}).Certificate()
	if err != nil {
		t.Fatal(err)
	}
	b, _ := pem.Decode(caPEM)
	ca, err := x509.ParseCertificate(b.Bytes)
	if err != nil {
		t.Fatal(err)
	}
	got := e.nacOwnCRL("nac")
	cb, _ := pem.Decode([]byte(got))
	if cb == nil {
		t.Fatalf("no CRL: %q", got)
	}
	crl, err := x509.ParseRevocationList(cb.Bytes)
	if err != nil {
		t.Fatal(err)
	}
	if err := crl.CheckSignatureFrom(ca); err != nil {
		t.Errorf("the CRL is still the first authority's: %v", err)
	}
}
