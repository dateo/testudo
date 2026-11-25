package engine

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"math/big"
	"net"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jimlambrt/gldap"

	"github.com/noahzmr/testudo/internal/confstore"
	"github.com/noahzmr/testudo/internal/lanid"
	"github.com/noahzmr/testudo/internal/model"
)

// nacDirectory runs an LDAPS server with a service account and alice, who
// is in cn=staff; stop ends it.
func nacDirectory(t *testing.T) (url, caPEM string, stop func()) {
	t.Helper()
	key, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	tm := &x509.Certificate{SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "localhost"},
		IPAddresses: []net.IP{net.ParseIP("127.0.0.1")}, NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour),
		IsCA: true, BasicConstraintsValid: true, KeyUsage: x509.KeyUsageDigitalSignature | x509.KeyUsageCertSign,
		ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}}
	der, _ := x509.CreateCertificate(rand.Reader, tm, tm, &key.PublicKey, key)
	certPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
	kb, _ := x509.MarshalECPrivateKey(key)
	c, err := tls.X509KeyPair(certPEM, pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: kb}))
	if err != nil {
		t.Fatal(err)
	}
	s, err := gldap.NewServer()
	if err != nil {
		t.Fatal(err)
	}
	mux, _ := gldap.NewMux()
	mux.Bind(func(w *gldap.ResponseWriter, r *gldap.Request) {
		resp := r.NewBindResponse(gldap.WithResponseCode(gldap.ResultInvalidCredentials))
		if m, err := r.GetSimpleBindMessage(); err == nil && m.UserName == "cn=svc,dc=ex" && string(m.Password) == "svc-pass" {
			resp.SetResultCode(gldap.ResultSuccess)
		}
		w.Write(resp)
	})
	mux.Search(func(w *gldap.ResponseWriter, r *gldap.Request) {
		if m, err := r.GetSearchMessage(); err == nil && strings.Contains(m.Filter, "(uid=alice)") {
			w.Write(r.NewSearchResponseEntry("uid=alice,ou=people,dc=ex", gldap.WithAttributes(map[string][]string{
				"memberOf": {"cn=staff,ou=groups,dc=ex"}})))
		}
		w.Write(r.NewSearchDoneResponse())
	})
	s.Router(mux)
	ln, _ := net.Listen("tcp", "127.0.0.1:0")
	addr := ln.Addr().String()
	ln.Close()
	go s.Run(addr, gldap.WithTLSConfig(&tls.Config{Certificates: []tls.Certificate{c}}))
	for i := 0; i < 50 && !s.Ready(); i++ {
		time.Sleep(20 * time.Millisecond)
	}
	stopped := false
	stop = func() {
		if !stopped {
			stopped = true
			s.Stop()
		}
	}
	t.Cleanup(stop)
	return "ldaps://" + addr, string(certPEM), stop
}

// TestNACDirectoryGroups: a decision's groups are the model's and those
// the directory's groups map to, with the groups those are in; a user no
// directory knows has the model's only; a directory that stops answering
// keeps its last answer, and a user it never answered for is undecidable.
func TestNACDirectoryGroups(t *testing.T) {
	url, ca, stop := nacDirectory(t)
	e := credEngine(t)
	defer e.conf.store.Close()
	e.nac.dir.Lookup = e.nacDirLookup
	e.nac.dir.Wait = 300 * time.Millisecond
	ctx := context.Background()
	mk := func(o model.Entity) string {
		t.Helper()
		got, err := e.conf.store.Create(ctx, "test", o)
		if err != nil {
			t.Fatal(err)
		}
		return got.GetMeta().ID
	}
	svc := mk(&model.Credential{Meta: model.Meta{ID: confstore.NewID(), Name: "svc"}, Type: "password", ValueSet: true})
	if _, err := e.ReplaceCredential(svc, []byte("svc-pass")); err != nil {
		t.Fatal(err)
	}
	emp := mk(&model.Group{Meta: model.Meta{ID: confstore.NewID(), Name: "Employees"}})
	mk(&model.Group{Meta: model.Meta{ID: confstore.NewID(), Name: "Staff"},
		Mappings: []model.GroupMapping{{Source: "ldap", Value: "cn=staff,ou=groups,dc=ex"}},
		MemberOf: []model.Ref[model.Group]{{ID: emp}}})
	mk(&model.Group{Meta: model.Meta{ID: confstore.NewID(), Name: "Contractors"},
		Mappings: []model.GroupMapping{{Source: "oidc", Value: "staff"}}}) // another provider's: not taken
	dir := mk(&model.LDAPDirectory{Meta: model.Meta{ID: confstore.NewID(), Name: "corp"}, Enabled: true, URL: url, CA: ca,
		BindDN: "cn=svc,dc=ex", Credential: model.Ref[model.Credential]{ID: svc}, UserBase: "ou=people,dc=ex", UserFilter: "(uid={user})"})

	gs, stale := e.nacGroups("alice")
	if !reflect.DeepEqual(gs, []string{"Employees", "Staff"}) || stale {
		t.Fatalf("alice: %v stale %v", gs, stale)
	}
	if gs, stale := e.nacGroups("nobody"); len(gs) != 0 || stale {
		t.Fatalf("an unknown user: %v stale %v", gs, stale)
	}

	// Accounting: an accounting-only client asks its own directory, a
	// session network access decided the decisions' directories, any other
	// report nobody.
	for _, c := range []struct {
		client *model.RADIUSClient
		source string
	}{
		{&model.RADIUSClient{AccountingOnly: true, Directory: model.Ref[model.LDAPDirectory]{ID: dir}}, lanid.SourceRADIUS},
		{&model.RADIUSClient{}, lanid.Source8021X},
	} {
		gs, err := e.nacAcctLookup(c.client, c.source)(ctx, "alice")
		if err != nil || !slices.Contains(gs, "cn=staff,ou=groups,dc=ex") {
			t.Fatalf("accounting (%s): %v %v", c.source, gs, err)
		}
	}
	if e.nacAcctLookup(&model.RADIUSClient{AccountingOnly: true}, lanid.SourceRADIUS) != nil {
		t.Fatal("an accounting-only client without a directory looks groups up")
	}

	stop()
	e.nac.dir.Refresh = time.Nanosecond // every answer is old now
	if gs, stale := e.nacGroups("alice"); !reflect.DeepEqual(gs, []string{"Employees", "Staff"}) || stale {
		t.Fatalf("alice with the directory gone: %v stale %v (the last answer is kept for a day)", gs, stale)
	}
	if gs, stale := e.nacGroups("bob"); len(gs) != 0 || !stale {
		t.Fatalf("bob, never answered: %v stale %v", gs, stale)
	}
}
