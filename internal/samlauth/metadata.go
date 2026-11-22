package samlauth

import (
	"context"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/beevik/etree"
	"github.com/crewjam/saml/samlsp"
	dsig "github.com/russellhaering/goxmldsig"
)

// FetchMetadata gets the identity provider's metadata from url and checks
// that signer signed it (an enveloped XML signature over the whole
// document, as federations and Entra ID, AD FS and Keycloak publish it).
// It returns the signed document alone, as XML, and until when it is
// valid (zero when it does not say). Unsigned metadata, metadata signed by
// another key and metadata past its validUntil are refused: whoever can
// change it can log in as anyone.
func FetchMetadata(ctx context.Context, client *http.Client, url string, signer *x509.Certificate) ([]byte, time.Time, error) {
	if signer == nil {
		return nil, time.Time{}, errors.New("saml: metadata from an address needs the certificate that signs it")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, time.Time{}, err
	}
	req.Header.Set("Accept", "application/samlmetadata+xml, application/xml")
	res, err := client.Do(req)
	if err != nil {
		return nil, time.Time{}, fmt.Errorf("saml: metadata: %w", err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, time.Time{}, fmt.Errorf("saml: metadata: %s answered %s", url, res.Status)
	}
	raw, err := io.ReadAll(io.LimitReader(res.Body, 16<<20))
	if err != nil {
		return nil, time.Time{}, fmt.Errorf("saml: metadata: %w", err)
	}
	return VerifyMetadata(raw, signer, time.Now())
}

// VerifyMetadata is FetchMetadata's check of a document.
func VerifyMetadata(raw []byte, signer *x509.Certificate, now time.Time) ([]byte, time.Time, error) {
	doc := etree.NewDocument()
	if err := doc.ReadFromBytes(raw); err != nil {
		return nil, time.Time{}, fmt.Errorf("saml: metadata: %w", err)
	}
	root := doc.Root()
	if root == nil {
		return nil, time.Time{}, errors.New("saml: metadata: empty document")
	}
	vc := dsig.NewDefaultValidationContext(&dsig.MemoryX509CertificateStore{Roots: []*x509.Certificate{signer}})
	vc.Clock = dsig.NewFakeClockAt(now)
	signed, err := vc.Validate(root)
	if err != nil {
		return nil, time.Time{}, fmt.Errorf("saml: metadata is not signed by the given certificate: %w", err)
	}
	// Only what the signature covers is used.
	out := etree.NewDocument()
	out.SetRoot(signed.Copy())
	body, err := out.WriteToBytes()
	if err != nil {
		return nil, time.Time{}, err
	}
	var until time.Time
	if v := signed.SelectAttrValue("validUntil", ""); v != "" {
		if until, err = time.Parse(time.RFC3339, v); err != nil {
			return nil, time.Time{}, fmt.Errorf("saml: metadata: validUntil %q", v)
		}
		if now.After(until) {
			return nil, time.Time{}, fmt.Errorf("saml: metadata expired at %s", until.Format(time.RFC3339))
		}
	}
	if _, err := samlsp.ParseMetadata(body); err != nil {
		return nil, time.Time{}, fmt.Errorf("saml: metadata: %w", err)
	}
	return body, until, nil
}

// ParseCertificate reads one PEM certificate.
func ParseCertificate(pemText []byte) (*x509.Certificate, error) {
	b, _ := pem.Decode(pemText)
	if b == nil || b.Type != "CERTIFICATE" {
		return nil, errors.New("saml: no PEM certificate")
	}
	return x509.ParseCertificate(b.Bytes)
}
