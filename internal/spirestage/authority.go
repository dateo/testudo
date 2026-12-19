package spirestage

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"errors"
	"fmt"
	"math/big"
	"net/url"
	"os"
	"time"

	"github.com/spiffe/go-spiffe/v2/spiffeid"
)

// The proof of concept's identity authority is this node's own, kept in
// files (docs/decisions/0051-spiffe-spire-design.md §9, PR 4). The
// cluster's replicated per-voter identity authorities replace it (PR 7);
// its shape is already theirs: P-256, path length 1 (it signs SPIRE's
// CA, which signs SVIDs), and a URI name constraint that permits only the
// trust domain.

// AuthorityTTL is how long the identity authority lasts.
const AuthorityTTL = 10 * 365 * 24 * time.Hour

// ExchangeTTL is how long a node's x509pop credential lasts; it is
// renewed when half of it is gone.
const ExchangeTTL = 72 * time.Hour

// backdate covers clocks a little behind.
const backdate = 5 * time.Minute

// Authority is a CA that signs SPIRE's CA and the nodes' credentials.
type Authority struct {
	Cert    *x509.Certificate
	Key     *ecdsa.PrivateKey
	CertPEM []byte
	KeyPEM  []byte
}

func serialNumber() (*big.Int, error) {
	return rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 127))
}

// NewAuthority makes an identity authority for a trust domain.
func NewAuthority(td spiffeid.TrustDomain, now time.Time) (*Authority, error) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, err
	}
	sn, err := serialNumber()
	if err != nil {
		return nil, err
	}
	tmpl := &x509.Certificate{
		SerialNumber: sn,
		Subject:      pkix.Name{Organization: []string{"Testudo"}, CommonName: "Testudo identity authority " + td.Name()},
		NotBefore:    now.Add(-backdate), NotAfter: now.Add(AuthorityTTL),
		IsCA: true, BasicConstraintsValid: true, MaxPathLen: 1,
		KeyUsage: x509.KeyUsageCertSign | x509.KeyUsageCRLSign,
		// Only IDs of this trust domain chain to it, whatever signs
		// below it.
		PermittedURIDomains:         []string{td.Name()},
		PermittedDNSDomainsCritical: true,
		URIs:                        []*url.URL{td.ID().URL()},
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		return nil, err
	}
	return authorityFrom(der, key)
}

func authorityFrom(der []byte, key *ecdsa.PrivateKey) (*Authority, error) {
	cert, err := x509.ParseCertificate(der)
	if err != nil {
		return nil, err
	}
	kder, err := x509.MarshalECPrivateKey(key)
	if err != nil {
		return nil, err
	}
	return &Authority{Cert: cert, Key: key,
		CertPEM: pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}),
		KeyPEM:  pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: kder})}, nil
}

// LoadAuthority reads an authority back; it must be for td.
func LoadAuthority(certFile, keyFile string, td spiffeid.TrustDomain) (*Authority, error) {
	cb, err := os.ReadFile(certFile)
	if err != nil {
		return nil, err
	}
	kb, err := os.ReadFile(keyFile)
	if err != nil {
		return nil, err
	}
	cblk, _ := pem.Decode(cb)
	kblk, _ := pem.Decode(kb)
	if cblk == nil || kblk == nil {
		return nil, errors.New("spire: identity authority files are not PEM")
	}
	key, err := x509.ParseECPrivateKey(kblk.Bytes)
	if err != nil {
		return nil, err
	}
	a, err := authorityFrom(cblk.Bytes, key)
	if err != nil {
		return nil, err
	}
	if !a.Key.PublicKey.Equal(a.Cert.PublicKey) {
		return nil, errors.New("spire: identity authority key and certificate do not match")
	}
	if len(a.Cert.PermittedURIDomains) != 1 || a.Cert.PermittedURIDomains[0] != td.Name() {
		return nil, fmt.Errorf("spire: identity authority is not for %s", td)
	}
	return a, nil
}

// IssueSVID signs an X509-SVID for id over pub: one URI SAN, not a CA,
// digital signature only, as the X509-SVID standard asks.
func (a *Authority) IssueSVID(id spiffeid.ID, pub any, now time.Time, ttl time.Duration) ([]byte, error) {
	sn, err := serialNumber()
	if err != nil {
		return nil, err
	}
	tmpl := &x509.Certificate{
		SerialNumber: sn,
		Subject:      pkix.Name{Organization: []string{"Testudo"}},
		NotBefore:    now.Add(-backdate), NotAfter: now.Add(ttl),
		BasicConstraintsValid: true,
		KeyUsage:              x509.KeyUsageDigitalSignature,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth, x509.ExtKeyUsageServerAuth},
		URIs:                  []*url.URL{id.URL()},
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, a.Cert, pub, a.Key)
	if err != nil {
		return nil, err
	}
	return pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}), nil
}

// NewExchange makes a node's attestation key and credential.
func (a *Authority) NewExchange(id spiffeid.ID, now time.Time) (keyPEM, certPEM []byte, err error) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, nil, err
	}
	certPEM, err = a.IssueSVID(id, &key.PublicKey, now, ExchangeTTL)
	if err != nil {
		return nil, nil, err
	}
	kder, err := x509.MarshalECPrivateKey(key)
	if err != nil {
		return nil, nil, err
	}
	return pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: kder}), certPEM, nil
}

// ExchangeFresh reports whether a credential is for id, signed by a,
// and has more than half its life left.
func (a *Authority) ExchangeFresh(certPEM []byte, id spiffeid.ID, now time.Time) bool {
	blk, _ := pem.Decode(certPEM)
	if blk == nil {
		return false
	}
	c, err := x509.ParseCertificate(blk.Bytes)
	if err != nil || len(c.URIs) != 1 || c.URIs[0].String() != id.String() {
		return false
	}
	if c.CheckSignatureFrom(a.Cert) != nil || !bytes.Equal(c.RawIssuer, a.Cert.RawSubject) {
		return false
	}
	half := c.NotBefore.Add(c.NotAfter.Sub(c.NotBefore) / 2)
	return now.Before(half)
}
