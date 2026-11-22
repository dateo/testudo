package dirauth

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"math/big"
	"net"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/nwaples/tacplus"
)

// certFor issues a certificate for 127.0.0.1 (or a client) from ca, or a
// self-signed one when ca is nil.
func certFor(t *testing.T, cn string, ca *tls.Certificate) tls.Certificate {
	t.Helper()
	key, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	tmpl := &x509.Certificate{SerialNumber: big.NewInt(time.Now().UnixNano()), Subject: pkix.Name{CommonName: cn},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour), IPAddresses: []net.IP{net.ParseIP("127.0.0.1")},
		ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth, x509.ExtKeyUsageClientAuth}}
	parent, signer := tmpl, any(key)
	if ca == nil {
		tmpl.IsCA, tmpl.BasicConstraintsValid, tmpl.KeyUsage = true, true, x509.KeyUsageCertSign|x509.KeyUsageDigitalSignature
	} else {
		parent, _ = x509.ParseCertificate(ca.Certificate[0])
		signer = ca.PrivateKey
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, parent, &key.PublicKey, signer)
	if err != nil {
		t.Fatal(err)
	}
	return tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key}
}

// recorder keeps what the client sent inside TLS.
type recorder struct {
	net.Conn
	mu  *sync.Mutex
	got *bytes.Buffer
}

func (r recorder) Read(p []byte) (int, error) {
	n, err := r.Conn.Read(p)
	r.mu.Lock()
	r.got.Write(p[:n])
	r.mu.Unlock()
	return n, err
}

// TestTACACSOverTLS: a login over TLS 1.3 with certificates on both sides
// works; inside TLS the packets travel in the clear with the unencrypted
// flag; a server the console does not trust, and one without TLS 1.3, are
// refused.
func TestTACACSOverTLS(t *testing.T) {
	ca := certFor(t, "ca", nil)
	caCert, _ := x509.ParseCertificate(ca.Certificate[0])
	pool := x509.NewCertPool()
	pool.AddCert(caCert)
	serve := func(cfg *tls.Config) (string, *bytes.Buffer, *sync.Mutex) {
		ln, err := tls.Listen("tcp", "127.0.0.1:0", cfg)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { ln.Close() })
		var mu sync.Mutex
		got := &bytes.Buffer{}
		h := &tacplus.ServerConnHandler{Handler: tacHandler{}, ConnConfig: tacplus.ConnConfig{Log: func(...interface{}) {}}}
		srv := &tacplus.Server{ServeConn: func(c net.Conn) { h.Serve(newClearConn(recorder{c, &mu, got})) }, Log: func(...interface{}) {}}
		go srv.Serve(ln)
		return ln.Addr().String(), got, &mu
	}
	addr, got, mu := serve(&tls.Config{Certificates: []tls.Certificate{certFor(t, "tacacs", &ca)}, MinVersion: tls.VersionTLS13,
		ClientAuth: tls.RequireAndVerifyClientCert, ClientCAs: pool})
	client := certFor(t, "fw1", &ca)
	c := TACACS{Servers: []string{addr}, Secret: "ignored", Timeout: 2 * time.Second,
		TLS: &tls.Config{RootCAs: pool, Certificates: []tls.Certificate{client}}}
	groups, err := c.Authenticate(context.Background(), "alice", "alice-pass")
	if err != nil || !slices.Equal(groups, []string{"fw-admins", "staff"}) {
		t.Fatalf("alice over TLS: %v %v", groups, err)
	}
	if _, err := c.Authenticate(context.Background(), "alice", "wrong"); err == nil {
		t.Error("a wrong password over TLS")
	}
	mu.Lock()
	raw := got.Bytes()
	if len(raw) < tacHeaderLen || raw[3]&tacFlagUnencrypted == 0 || !bytes.Contains(raw, []byte("alice-pass")) {
		t.Errorf("the packets inside TLS are not clear with the flag set: % x", raw[:min(len(raw), 40)])
	}
	mu.Unlock()

	// A server signed by another authority.
	other := certFor(t, "other-ca", nil)
	addr2, _, _ := serve(&tls.Config{Certificates: []tls.Certificate{certFor(t, "tacacs", &other)}})
	c.Servers = []string{addr2}
	if _, err := c.Authenticate(context.Background(), "alice", "alice-pass"); err == nil {
		t.Error("an untrusted server was asked")
	}
	// A server that stops at TLS 1.2.
	addr3, _, _ := serve(&tls.Config{Certificates: []tls.Certificate{certFor(t, "tacacs", &ca)}, MaxVersion: tls.VersionTLS12})
	c.Servers = []string{addr3}
	if _, err := c.Authenticate(context.Background(), "alice", "alice-pass"); err == nil {
		t.Error("TLS 1.2 was accepted")
	}
}
