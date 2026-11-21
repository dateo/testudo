package dirauth

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"errors"
	"math/big"
	"net"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jimlambrt/gldap"
	"layeh.com/radius"
	"layeh.com/radius/rfc2865"
)

func cert(t *testing.T) (tls.Certificate, []byte) {
	t.Helper()
	key, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	tmpl := &x509.Certificate{SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "localhost"},
		DNSNames: []string{"localhost"}, IPAddresses: []net.IP{net.ParseIP("127.0.0.1")},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour), IsCA: true, BasicConstraintsValid: true,
		KeyUsage: x509.KeyUsageDigitalSignature | x509.KeyUsageCertSign, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}}
	der, _ := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	pemCert := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
	kb, _ := x509.MarshalECPrivateKey(key)
	c, err := tls.X509KeyPair(pemCert, pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: kb}))
	if err != nil {
		t.Fatal(err)
	}
	return c, pemCert
}

// directory runs an LDAPS server with a service account and alice.
func directory(t *testing.T) (addr string, ca []byte, searches *[]string) {
	t.Helper()
	c, ca := cert(t)
	passwords := map[string]string{"cn=svc,dc=ex": "svc-pass", "uid=alice,ou=people,dc=ex": "alice-pass"}
	var seen []string
	s, err := gldap.NewServer()
	if err != nil {
		t.Fatal(err)
	}
	mux, _ := gldap.NewMux()
	mux.Bind(func(w *gldap.ResponseWriter, r *gldap.Request) {
		resp := r.NewBindResponse(gldap.WithResponseCode(gldap.ResultInvalidCredentials))
		if m, err := r.GetSimpleBindMessage(); err == nil && string(m.Password) != "" && passwords[m.UserName] == string(m.Password) {
			resp.SetResultCode(gldap.ResultSuccess)
		}
		w.Write(resp)
	})
	mux.Search(func(w *gldap.ResponseWriter, r *gldap.Request) {
		resp := r.NewSearchDoneResponse()
		m, err := r.GetSearchMessage()
		if err == nil {
			seen = append(seen, m.Filter)
			if strings.Contains(m.Filter, "(uid=alice)") {
				w.Write(r.NewSearchResponseEntry("uid=alice,ou=people,dc=ex", gldap.WithAttributes(map[string][]string{
					"memberOf": {"cn=fw-admins,ou=groups,dc=ex", "cn=staff,ou=groups,dc=ex"}})))
			}
		}
		w.Write(resp)
	})
	s.Router(mux)
	ln, _ := net.Listen("tcp", "127.0.0.1:0")
	addr = ln.Addr().String()
	ln.Close()
	go s.Run(addr, gldap.WithTLSConfig(&tls.Config{Certificates: []tls.Certificate{c}}))
	t.Cleanup(func() { s.Stop() })
	for i := 0; i < 50 && !s.Ready(); i++ {
		time.Sleep(20 * time.Millisecond)
	}
	return addr, ca, &seen
}

func TestLDAP(t *testing.T) {
	addr, ca, searches := directory(t)
	d := LDAP{URL: "ldaps://" + addr, CA: ca, BindDN: "cn=svc,dc=ex", BindPassword: "svc-pass",
		UserBase: "ou=people,dc=ex", UserFilter: "(uid={user})"}
	groups, err := d.Authenticate(context.Background(), "alice", "alice-pass")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"fw-admins", "cn=fw-admins,ou=groups,dc=ex", "staff"} {
		if !slices.Contains(groups, want) {
			t.Errorf("groups %v lack %q", groups, want)
		}
	}
	// The service account alone finds alice's groups.
	if g, err := d.Groups(context.Background(), "alice"); err != nil || !slices.Contains(g, "fw-admins") {
		t.Errorf("groups without a password: %v %v", g, err)
	}
	if _, err := d.Groups(context.Background(), "nobody"); !errors.Is(err, ErrInvalid) {
		t.Errorf("an unknown user's groups: %v", err)
	}
	if _, err := d.Authenticate(context.Background(), "alice", "wrong"); !errors.Is(err, ErrInvalid) {
		t.Errorf("a wrong password: %v", err)
	}
	// An empty password would be an anonymous bind.
	if _, err := d.Authenticate(context.Background(), "alice", ""); !errors.Is(err, ErrInvalid) {
		t.Errorf("an empty password: %v", err)
	}
	// The name is escaped in the filter: a wildcard finds nobody.
	if _, err := d.Authenticate(context.Background(), "*", "alice-pass"); !errors.Is(err, ErrInvalid) {
		t.Errorf("a wildcard name: %v", err)
	}
	if last := (*searches)[len(*searches)-1]; !strings.Contains(last, `\2a`) {
		t.Errorf("the wildcard reached the filter unescaped: %s", last)
	}
	// A server the CA does not vouch for gets no password.
	_, other := cert(t)
	if _, err := (LDAP{URL: d.URL, CA: other, BindDN: d.BindDN, BindPassword: d.BindPassword, UserBase: d.UserBase,
		UserFilter: d.UserFilter}).Authenticate(context.Background(), "alice", "alice-pass"); err == nil || errors.Is(err, ErrInvalid) {
		t.Errorf("an untrusted server: %v", err)
	}
	if _, err := (LDAP{URL: "ldap://" + addr}).Authenticate(context.Background(), "alice", "x"); err == nil || !strings.Contains(err.Error(), "clear") {
		t.Errorf("plain ldap without StartTLS: %v", err)
	}
}

func TestRADIUS(t *testing.T) {
	const secret = "radius-secret"
	pc, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	signed := false
	srv := radius.PacketServer{SecretSource: radius.StaticSecretSource([]byte(secret)),
		Handler: radius.HandlerFunc(func(w radius.ResponseWriter, r *radius.Request) {
			signed = r.Get(attrMessageAuthenticator) != nil
			code := radius.CodeAccessReject
			if rfc2865.UserName_GetString(r.Packet) == "alice" && rfc2865.UserPassword_GetString(r.Packet) == "alice-pass" {
				code = radius.CodeAccessAccept
			}
			resp := r.Response(code)
			if code == radius.CodeAccessAccept {
				rfc2865.FilterID_AddString(resp, "fw-admins")
			}
			w.Write(resp)
		})}
	go srv.Serve(pc)
	defer srv.Shutdown(context.Background())
	// The first server does not answer; the second does.
	dead, _ := net.ListenPacket("udp", "127.0.0.1:0")
	defer dead.Close()
	c := RADIUS{Servers: []string{dead.LocalAddr().String(), pc.LocalAddr().String()}, Secret: secret, Timeout: 300 * time.Millisecond}
	groups, err := c.Authenticate(context.Background(), "alice", "alice-pass")
	if err != nil || !slices.Contains(groups, "fw-admins") {
		t.Fatalf("alice: %v %v", groups, err)
	}
	if !signed {
		t.Error("the request carried no Message-Authenticator")
	}
	if _, err := c.Authenticate(context.Background(), "alice", "wrong"); !errors.Is(err, ErrInvalid) {
		t.Errorf("a wrong password: %v", err)
	}
}
