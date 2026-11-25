package pki

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"errors"
	"fmt"
	"time"

	"github.com/noahzmr/testudo/internal/secrets"
)

// The registration authority of an authority, for SCEP (RFC 8894): SCEP
// clients encrypt their request to an RSA key, the authority's own key is
// ECDSA, so an RSA certificate the authority issues decrypts the requests
// and signs the answers. Made on first use, kept in the secret store.

func (c CA) raEntries() (key, cert string) {
	n := c.Name
	if n == "" {
		n = "internal"
	}
	return n + "-scep-ra-key", n + "-scep-ra-cert"
}

// RA returns the registration authority's certificate and key.
func (c CA) RA() (*x509.Certificate, *rsa.PrivateKey, error) {
	keyEntry, certEntry := c.raEntries()
	var dueCert *x509.Certificate
	var dueKey *rsa.PrivateKey
	if certPEM, err := c.Secrets.Get(certEntry); err == nil {
		keyPEM, err := c.Secrets.Get(keyEntry)
		if err != nil {
			return nil, nil, fmt.Errorf("pki: the RA certificate exists but its key does not: %w", err)
		}
		cb, _ := pem.Decode(certPEM)
		kb, _ := pem.Decode(keyPEM)
		if cb == nil || kb == nil {
			return nil, nil, errors.New("pki: the stored RA is not PEM")
		}
		cert, err := x509.ParseCertificate(cb.Bytes)
		if err != nil {
			return nil, nil, err
		}
		key, err := x509.ParsePKCS1PrivateKey(kb.Bytes)
		if err != nil {
			return nil, nil, err
		}
		if c.now().Before(cert.NotAfter.Add(-30 * 24 * time.Hour)) {
			return cert, key, nil
		}
		// Due within 30 days: a new one is made below.
		dueCert, dueKey = cert, key
	} else if !errors.Is(err, secrets.ErrNotFound) {
		return nil, nil, err
	}
	if c.MayCreate != nil && !c.MayCreate() {
		// Another member makes it (two entries, like the authority's).
		if dueCert != nil {
			return dueCert, dueKey, nil
		}
		return nil, nil, ErrNotYet
	}
	caCert, caKey, _, err := c.load()
	if err != nil {
		return nil, nil, err
	}
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return nil, nil, err
	}
	sn, err := serial()
	if err != nil {
		return nil, nil, err
	}
	now := c.now()
	_, _, subject := c.entries()
	tmpl := &x509.Certificate{SerialNumber: sn, Subject: pkix.Name{CommonName: subject + " SCEP"},
		NotBefore: now.Add(-time.Hour), NotAfter: now.Add(2 * 365 * 24 * time.Hour),
		KeyUsage: x509.KeyUsageDigitalSignature | x509.KeyUsageKeyEncipherment}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, caCert, &key.PublicKey, caKey)
	if err != nil {
		return nil, nil, err
	}
	if err := c.Secrets.Put(keyEntry, pemBlock("RSA PRIVATE KEY", x509.MarshalPKCS1PrivateKey(key))); err != nil {
		return nil, nil, err
	}
	if err := c.Secrets.Put(certEntry, pemBlock("CERTIFICATE", der)); err != nil {
		return nil, nil, err
	}
	cert, err := x509.ParseCertificate(der)
	return cert, key, err
}

// CACert is the authority's own certificate.
func (c CA) CACert() (*x509.Certificate, error) {
	cert, _, _, err := c.load()
	return cert, err
}
