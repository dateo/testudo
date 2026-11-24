package v3

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"math/big"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

// TestRadiusdAcceptsTheConfig renders every golden case with real
// certificates and CRLs and runs "radiusd -XC" of Testudo's own build on
// it. It needs Docker and the runtime image:
//
//	scripts/freeradius/build.sh && scripts/freeradius/run-image.sh
//	TESTUDO_FREERADIUS_IMAGE=testudo-freeradius-run:3.2.10-1 go test ./internal/radrender/v3 -run Radiusd
func TestRadiusdAcceptsTheConfig(t *testing.T) {
	image := os.Getenv("TESTUDO_FREERADIUS_IMAGE")
	if image == "" {
		t.Skip("TESTUDO_FREERADIUS_IMAGE is not set")
	}
	pki := newTestPKI(t)
	for cname, in := range cases() {
		t.Run(cname, func(t *testing.T) {
			if in.Methods.EAP() {
				in.TLS.ServerChainPEM, in.TLS.ServerKeyPEM = pki.server, pki.key
				for i := range in.TLS.Authorities {
					in.TLS.Authorities[i].ChainPEM, in.TLS.Authorities[i].CRLPEM = pki.ca, pki.crl
				}
			}
			files, err := New().Render(in)
			if err != nil {
				t.Fatal(err)
			}
			dir := t.TempDir()
			conf := filepath.Join(dir, "conf")
			for _, p := range files.Paths() {
				path := filepath.Join(conf, p)
				os.MkdirAll(filepath.Dir(path), 0o755)
				if err := os.WriteFile(path, files[p].Data, 0o644); err != nil {
					t.Fatal(err)
				}
			}
			for _, d := range []string{"state/detail", "log"} {
				os.MkdirAll(filepath.Join(dir, d), 0o777)
			}
			out, err := exec.Command("docker", "run", "--rm", "--network", "none",
				"-v", conf+":"+in.ConfDir+":ro",
				"-v", filepath.Join(dir, "state")+":"+in.StateDir,
				"-v", filepath.Join(dir, "log")+":"+in.LogDir,
				"--tmpfs", "/run/testudo-radius",
				image, in.Prefix+"/sbin/radiusd", "-XC", "-d", in.ConfDir).CombinedOutput()
			if err != nil {
				t.Fatalf("radiusd -XC refused %s: %v\n%s", cname, err, tail(string(out), 40))
			}
		})
	}
}

func tail(s string, n int) string {
	lines := splitLines(s)
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	out := ""
	for _, l := range lines {
		out += l + "\n"
	}
	return out
}

func splitLines(s string) []string {
	var out []string
	start := 0
	for i := 0; i < len(s); i++ {
		if s[i] == '\n' {
			out = append(out, s[start:i])
			start = i + 1
		}
	}
	if start < len(s) {
		out = append(out, s[start:])
	}
	return out
}

type testPKI struct{ ca, crl, server, key string }

func newTestPKI(t *testing.T) testPKI {
	t.Helper()
	now := time.Now()
	caKey, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	caTmpl := &x509.Certificate{SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "Testudo test CA"},
		NotBefore: now.Add(-time.Hour), NotAfter: now.Add(24 * time.Hour), IsCA: true, BasicConstraintsValid: true,
		KeyUsage: x509.KeyUsageCertSign | x509.KeyUsageCRLSign}
	caDER, err := x509.CreateCertificate(rand.Reader, caTmpl, caTmpl, &caKey.PublicKey, caKey)
	if err != nil {
		t.Fatal(err)
	}
	caCert, _ := x509.ParseCertificate(caDER)
	srvKey, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	srvTmpl := &x509.Certificate{SerialNumber: big.NewInt(2), Subject: pkix.Name{CommonName: "radius.test"},
		DNSNames: []string{"radius.test"}, NotBefore: now.Add(-time.Hour), NotAfter: now.Add(24 * time.Hour),
		KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}}
	srvDER, err := x509.CreateCertificate(rand.Reader, srvTmpl, caCert, &srvKey.PublicKey, caKey)
	if err != nil {
		t.Fatal(err)
	}
	keyDER, _ := x509.MarshalPKCS8PrivateKey(srvKey)
	crlDER, err := x509.CreateRevocationList(rand.Reader, &x509.RevocationList{Number: big.NewInt(1),
		ThisUpdate: now.Add(-time.Hour), NextUpdate: now.Add(24 * time.Hour)}, caCert, caKey)
	if err != nil {
		t.Fatal(err)
	}
	enc := func(typ string, der []byte) string {
		return string(pem.EncodeToMemory(&pem.Block{Type: typ, Bytes: der}))
	}
	return testPKI{ca: enc("CERTIFICATE", caDER), crl: enc("X509 CRL", crlDER),
		server: enc("CERTIFICATE", srvDER) + enc("CERTIFICATE", caDER), key: enc("PRIVATE KEY", keyDER)}
}
