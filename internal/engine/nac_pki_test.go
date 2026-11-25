package engine

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"math/big"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/noahzmr/testudo/internal/model"
)

func testCA(t *testing.T, cn string) (*x509.Certificate, *ecdsa.PrivateKey, string) {
	t.Helper()
	k, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	tm := &x509.Certificate{SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: cn}, NotBefore: time.Now().Add(-time.Hour),
		NotAfter: time.Now().Add(time.Hour), IsCA: true, BasicConstraintsValid: true, KeyUsage: x509.KeyUsageCertSign | x509.KeyUsageCRLSign}
	der, _ := x509.CreateCertificate(rand.Reader, tm, tm, &k.PublicKey, k)
	c, _ := x509.ParseCertificate(der)
	return c, k, string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}))
}

// TestFetchCRL: an authority's CRL is taken in DER or PEM when one of its
// certificates signed it, and refused when another CA did.
func TestFetchCRL(t *testing.T) {
	ca, key, caPEM := testCA(t, "Corp CA")
	other, okey, _ := testCA(t, "Other CA")
	next := time.Now().Add(6 * time.Hour).Truncate(time.Second)
	crl := func(c *x509.Certificate, k *ecdsa.PrivateKey) []byte {
		der, err := x509.CreateRevocationList(rand.Reader, &x509.RevocationList{Number: big.NewInt(2), ThisUpdate: time.Now(), NextUpdate: next,
			RevokedCertificateEntries: []x509.RevocationListEntry{{SerialNumber: big.NewInt(0x391), RevocationTime: time.Now()}}}, c, k)
		if err != nil {
			t.Fatal(err)
		}
		return der
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/der":
			w.Write(crl(ca, key))
		case "/pem":
			w.Write(pem.EncodeToMemory(&pem.Block{Type: "X509 CRL", Bytes: crl(ca, key)}))
		case "/forged":
			w.Write(crl(other, okey))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	auth := &model.CertificateAuthority{Meta: model.Meta{Name: "corp"}, Source: "external", ChainPEM: caPEM}
	for _, path := range []string{"/der", "/pem"} {
		got, nu, err := fetchCRL(context.Background(), srv.URL+path, auth)
		if err != nil || !strings.Contains(got, "BEGIN X509 CRL") || !nu.Equal(next) {
			t.Errorf("%s: %v %v %q", path, err, nu, got[:min(30, len(got))])
		}
	}
	if _, _, err := fetchCRL(context.Background(), srv.URL+"/forged", auth); err == nil || !strings.Contains(err.Error(), "not signed") {
		t.Errorf("a CRL of another CA was taken: %v", err)
	}
	if _, _, err := fetchCRL(context.Background(), srv.URL+"/missing", auth); err == nil {
		t.Error("a 404 was taken")
	}
	if u := crlURLs(&model.CertificateAuthority{CRLURLs: []string{"http://x/crl"}}); len(u) != 1 {
		t.Errorf("urls %v", u)
	}
}
