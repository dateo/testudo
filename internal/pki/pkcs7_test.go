package pki

import (
	"encoding/pem"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/noahzmr/testudo/internal/secrets"
)

// TestCertsOnly: openssl reads the encoding as a PKCS#7 with the
// certificates in it.
func TestCertsOnly(t *testing.T) {
	if _, err := exec.LookPath("openssl"); err != nil {
		t.Skip("openssl is not installed")
	}
	ca := CA{Secrets: secrets.Store{Dir: t.TempDir()}, Name: "nac"}
	caPEM, err := ca.Certificate()
	if err != nil {
		t.Fatal(err)
	}
	b, _ := pem.Decode(caPEM)
	p7, err := CertsOnly(b.Bytes, b.Bytes)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "c.p7")
	os.WriteFile(path, p7, 0o644)
	out, err := exec.Command("openssl", "pkcs7", "-inform", "DER", "-in", path, "-print_certs", "-noout").CombinedOutput()
	if err != nil || strings.Count(string(out), "subject=") != 2 || !strings.Contains(string(out), "Testudo nac CA") {
		t.Fatalf("openssl: %v\n%s", err, out)
	}
}
