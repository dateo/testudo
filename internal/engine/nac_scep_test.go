package engine

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/json"
	"math/big"
	"testing"
	"time"

	"github.com/smallstep/scep"
	"github.com/smallstep/scep/x509util"

	"github.com/noahzmr/testudo/internal/pki"
	"github.com/noahzmr/testudo/internal/secrets"
)

// scepClient is a device enrolling over SCEP: its key, a self-signed
// certificate to sign the request with, the request with the code.
func scepClient(t *testing.T, ra *x509.Certificate, cn, code string) (*scep.PKIMessage, *rsa.PrivateKey, *x509.Certificate) {
	t.Helper()
	key, _ := rsa.GenerateKey(rand.Reader, 2048)
	csrDER, err := x509util.CreateCertificateRequest(rand.Reader, &x509util.CertificateRequest{
		CertificateRequest: x509.CertificateRequest{Subject: pkix.Name{CommonName: cn}}, ChallengePassword: code}, key)
	if err != nil {
		t.Fatal(err)
	}
	csr, _ := x509.ParseCertificateRequest(csrDER)
	tm := &x509.Certificate{SerialNumber: big.NewInt(7), Subject: pkix.Name{CommonName: cn}, NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour)}
	selfDER, _ := x509.CreateCertificate(rand.Reader, tm, tm, &key.PublicKey, key)
	self, _ := x509.ParseCertificate(selfDER)
	msg, err := scep.NewCSRRequest(csr, &scep.PKIMessage{MessageType: scep.PKCSReq, Recipients: []*x509.Certificate{ra}, SignerKey: key, SignerCert: self})
	if err != nil {
		t.Fatal(err)
	}
	return msg, key, self
}

// TestSCEPEnrol: GetCACert hands out the RA and the authority; a request
// with a one-time code gets a certificate signed by the authority, with the
// device's key; the spent code and a wrong one get a signed failure.
func TestSCEPEnrol(t *testing.T) {
	e := &Engine{}
	e.conf.secrets = secrets.Store{Dir: t.TempDir()}
	code := "SCEPTESTCODE0001"
	raw, _ := json.Marshal(enrolCode{CN: "LT-0391", Expires: time.Now().Add(time.Hour), By: "admin"})
	if err := e.conf.secrets.Put(enrolEntry(code), raw); err != nil {
		t.Fatal(err)
	}

	p7, err := e.NACSCEPCACert()
	if err != nil {
		t.Fatal(err)
	}
	certs, err := scep.CACerts(p7)
	if err != nil || len(certs) != 2 {
		t.Fatalf("GetCACert: %d certificates, %v", len(certs), err)
	}
	// A SET in DER is sorted: clients tell the RA by its constraints.
	ra, ca := certs[0], certs[1]
	if ra.IsCA {
		ra, ca = ca, ra
	}
	if _, ok := ra.PublicKey.(*rsa.PublicKey); !ok || ra.IsCA || !ca.IsCA || ra.CheckSignatureFrom(ca) != nil {
		t.Fatal("the RA is not an RSA certificate signed by the authority")
	}

	enrol := func(code string) (*scep.PKIMessage, *rsa.PrivateKey) {
		req, key, self := scepClient(t, ra, "LT-0391", code)
		out, err := e.NACSCEP(context.Background(), req.Raw)
		if err != nil {
			t.Fatal(err)
		}
		rep, err := scep.ParsePKIMessage(out, scep.WithCACerts(certs))
		if err != nil {
			t.Fatal(err)
		}
		if rep.MessageType != scep.CertRep || rep.TransactionID != req.TransactionID {
			t.Fatalf("answer %s for transaction %s", rep.MessageType, rep.TransactionID)
		}
		if rep.PKIStatus == scep.SUCCESS {
			if err := rep.DecryptPKIEnvelope(self, key); err != nil {
				t.Fatal(err)
			}
		}
		return rep, key
	}

	rep, key := enrol(code)
	if rep.PKIStatus != scep.SUCCESS || rep.CertRepMessage.Certificate == nil {
		t.Fatalf("status %s, fail %s", rep.PKIStatus, rep.FailInfo)
	}
	got := rep.CertRepMessage.Certificate
	if got.Subject.CommonName != "LT-0391" || got.CheckSignatureFrom(ca) != nil || !key.PublicKey.Equal(got.PublicKey) {
		t.Fatalf("certificate %s: not the device's key signed by the authority", got.Subject)
	}
	caPEM, _ := (pki.CA{Secrets: e.conf.secrets, Name: "nac"}).Certificate()
	if len(caPEM) == 0 {
		t.Fatal("no authority certificate")
	}

	for _, bad := range []string{code, "NOT-A-CODE"} {
		if rep, _ := enrol(bad); rep.PKIStatus != scep.FAILURE || rep.FailInfo != scep.BadRequest {
			t.Fatalf("code %s: status %s", bad, rep.PKIStatus)
		}
	}
}
