package wifiprofile

import (
	"bytes"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"encoding/xml"
	"io"
	"math/big"
	"regexp"
	"strings"
	"testing"
	"time"

	pkcs12 "software.sslmate.com/src/go-pkcs12"
)

func deviceIdentity(t *testing.T) Identity {
	t.Helper()
	caKey, _ := rsa.GenerateKey(rand.Reader, 2048)
	ca := &x509.Certificate{SerialNumber: big.NewInt(7), Subject: pkix.Name{CommonName: "Testudo network access"},
		NotBefore: time.Now(), NotAfter: time.Now().Add(time.Hour), IsCA: true, BasicConstraintsValid: true, KeyUsage: x509.KeyUsageCertSign}
	caDER, _ := x509.CreateCertificate(rand.Reader, ca, ca, &caKey.PublicKey, caKey)
	caCert, _ := x509.ParseCertificate(caDER)
	key, _ := rsa.GenerateKey(rand.Reader, 2048)
	leaf := &x509.Certificate{SerialNumber: big.NewInt(8), Subject: pkix.Name{CommonName: "ana"},
		NotBefore: time.Now(), NotAfter: time.Now().Add(time.Hour), ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth}}
	der, err := x509.CreateCertificate(rand.Reader, leaf, caCert, &key.PublicKey, caKey)
	if err != nil {
		t.Fatal(err)
	}
	cert, _ := x509.ParseCertificate(der)
	return Identity{Username: "ana", Key: key, Cert: cert, CAs: []*x509.Certificate{caCert}}
}

// TestPKCS12: the file opens with its password into the device's key,
// certificate and chain, and with no other.
func TestPKCS12(t *testing.T) {
	ident := deviceIdentity(t)
	data, pass, err := PKCS12(ident)
	if err != nil {
		t.Fatal(err)
	}
	if len(pass) < 16 {
		t.Errorf("password %q is short", pass)
	}
	key, cert, cas, err := pkcs12.DecodeChain(data, pass)
	if err != nil {
		t.Fatal(err)
	}
	if !cert.Equal(ident.Cert) || len(cas) != 1 || !cas[0].Equal(ident.CAs[0]) {
		t.Error("the file holds another certificate or chain")
	}
	if !key.(*rsa.PrivateKey).Equal(ident.Key) {
		t.Error("the file holds another key")
	}
	if _, _, _, err := pkcs12.DecodeChain(data, pass+"x"); err == nil {
		t.Error("the file opens with a wrong password")
	}
	if _, again, _ := PKCS12(ident); again == pass {
		t.Error("two files share a password")
	}
}

// TestAppleTLSProfile: the device's profile joins with EAP-TLS and its own
// certificate, packed in PKCS#12; no key lies in it in the clear, and
// nothing of the password sign-in.
func TestAppleTLSProfile(t *testing.T) {
	f, corp, _, caDER := setup(t, false)
	ident := deviceIdentity(t)
	p, err := AppleTLS(f.store.Current(), corp, ident)
	if err != nil {
		t.Fatal(err)
	}
	doc := string(p.Data)
	dec := xml.NewDecoder(bytes.NewReader(p.Data))
	dec.Strict = true
	for {
		if _, err := dec.Token(); err == io.EOF {
			break
		} else if err != nil {
			t.Fatalf("not well-formed: %v\n%s", err, doc)
		}
	}
	for _, want := range []string{"<string>com.apple.security.pkcs12</string>", "<integer>13</integer>",
		"<key>PayloadCertificateUUID</key>", "<key>UserName</key>\n\t\t\t\t<string>ana</string>", "<string>radius.example.com</string>"} {
		if !strings.Contains(doc, want) {
			t.Errorf("the profile lacks %q:\n%s", want, doc)
		}
	}
	for _, no := range []string{"PRIVATE KEY", "TTLSInnerAuthentication", "<integer>21</integer>"} {
		if strings.Contains(doc, no) {
			t.Errorf("the profile holds %s", no)
		}
	}
	// The PKCS#12 payload opens with the password beside it, into the
	// device's certificate; the root payload is the server's authority.
	pass := regexp.MustCompile(`<key>Password</key>\s*<string>([^<]+)</string>`).FindStringSubmatch(doc)
	if pass == nil {
		t.Fatal("no password for the PKCS#12 payload")
	}
	var p12, anchor []byte
	for _, m := range regexp.MustCompile(`<data>([^<]+)</data>`).FindAllStringSubmatch(doc, -1) {
		der, _ := base64.StdEncoding.DecodeString(m[1])
		if bytes.Equal(der, caDER) {
			anchor = der
		} else {
			p12 = der
		}
	}
	if anchor == nil {
		t.Error("the server's authority is not in the profile")
	}
	if _, cert, _, err := pkcs12.DecodeChain(p12, pass[1]); err != nil || !cert.Equal(ident.Cert) {
		t.Errorf("the PKCS#12 payload does not open into the device certificate: %v", err)
	}
	// Each set-up is its own identity payload: a second device does not
	// replace the first one's certificate.
	again, _ := AppleTLS(f.store.Current(), corp, ident)
	id := regexp.MustCompile(`<key>PayloadCertificateUUID</key>\s*<string>([^<]+)</string>`)
	if a, b := id.FindStringSubmatch(doc), id.FindStringSubmatch(string(again.Data)); a == nil || b == nil || a[1] == b[1] {
		t.Error("two set-ups share the identity payload")
	}
}
