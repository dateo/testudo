package pki

import (
	"crypto/x509"
	"encoding/pem"
	"testing"
	"time"

	"github.com/noahzmr/testudo/internal/secrets"
)

func TestRevokeAndCRL(t *testing.T) {
	ca := CA{Secrets: secrets.Store{Dir: t.TempDir()}, Name: "nac"}
	if err := ca.Revoke("0A:1b", "lost laptop"); err != nil {
		t.Fatal(err)
	}
	ca.Revoke("a1b", "again")
	if ok, _ := ca.IsRevoked("0x0A1B"); !ok {
		t.Error("0x0A1B is not revoked")
	}
	if ok, _ := ca.IsRevoked("ff"); ok {
		t.Error("ff is revoked")
	}
	if l, _ := ca.RevokedList(); len(l) != 1 {
		t.Errorf("list %v", l)
	}
	if err := ca.Revoke("not hex", ""); err == nil {
		t.Error("a bad serial was taken")
	}
	raw, err := ca.CRL(24 * time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := pem.Decode(raw)
	crl, err := x509.ParseRevocationList(b.Bytes)
	if err != nil {
		t.Fatal(err)
	}
	caPEM, _ := ca.Certificate()
	cb, _ := pem.Decode(caPEM)
	caCert, _ := x509.ParseCertificate(cb.Bytes)
	if err := crl.CheckSignatureFrom(caCert); err != nil {
		t.Errorf("the CRL is not signed by the CA: %v", err)
	}
	if len(crl.RevokedCertificateEntries) != 1 || crl.RevokedCertificateEntries[0].SerialNumber.Text(16) != "a1b" {
		t.Errorf("entries %v", crl.RevokedCertificateEntries)
	}
}
