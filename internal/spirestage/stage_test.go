package spirestage

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/json"
	"encoding/pem"
	"math/big"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/spiffe/go-spiffe/v2/bundle/x509bundle"
	"github.com/spiffe/go-spiffe/v2/spiffeid"
	"github.com/spiffe/go-spiffe/v2/svid/x509svid"

	"github.com/dateo/testudo/internal/confstore"
	"github.com/dateo/testudo/internal/model"
	"github.com/dateo/testudo/internal/spiffeids"
)

const node = "5e0c9f1a-2b3c-4d5e-8f70-112233445566"

var td = spiffeid.RequireTrustDomainFromString("fw.example.com")

func pemCert(t *testing.T, b []byte) *x509.Certificate {
	t.Helper()
	blk, _ := pem.Decode(b)
	c, err := x509.ParseCertificate(blk.Bytes)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// intermediate signs a CA below the authority the way SPIRE's disk
// UpstreamAuthority does: path length 0.
func intermediate(t *testing.T, a *Authority, now time.Time) (*x509.Certificate, *ecdsa.PrivateKey) {
	t.Helper()
	key, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	tmpl := &x509.Certificate{SerialNumber: big.NewInt(7), Subject: pkix.Name{CommonName: "spire ca"},
		NotBefore: now.Add(-time.Minute), NotAfter: now.Add(24 * time.Hour), IsCA: true, BasicConstraintsValid: true,
		MaxPathLenZero: true, KeyUsage: x509.KeyUsageCertSign, URIs: []*url.URL{td.ID().URL()}}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, a.Cert, &key.PublicKey, a.Key)
	if err != nil {
		t.Fatal(err)
	}
	c, _ := x509.ParseCertificate(der)
	return c, key
}

func leaf(t *testing.T, ca *x509.Certificate, caKey *ecdsa.PrivateKey, id string, now time.Time) *x509.Certificate {
	t.Helper()
	key, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	u, _ := url.Parse(id)
	tmpl := &x509.Certificate{SerialNumber: big.NewInt(8), NotBefore: now.Add(-time.Minute), NotAfter: now.Add(time.Hour),
		KeyUsage: x509.KeyUsageDigitalSignature, BasicConstraintsValid: true, URIs: []*url.URL{u}}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, ca, &key.PublicKey, caKey)
	if err != nil {
		t.Fatal(err)
	}
	c, _ := x509.ParseCertificate(der)
	return c
}

func TestAuthorityShape(t *testing.T) {
	now := time.Now()
	a, err := NewAuthority(td, now)
	if err != nil {
		t.Fatal(err)
	}
	c := a.Cert
	if !c.IsCA || c.MaxPathLen != 1 || c.MaxPathLenZero || c.KeyUsage != x509.KeyUsageCertSign|x509.KeyUsageCRLSign {
		t.Errorf("CA bits: ca=%v pathlen=%d ku=%v", c.IsCA, c.MaxPathLen, c.KeyUsage)
	}
	if len(c.PermittedURIDomains) != 1 || c.PermittedURIDomains[0] != "fw.example.com" {
		t.Errorf("name constraint: %v", c.PermittedURIDomains)
	}
}

// The chain SPIRE builds (authority → SPIRE CA → SVID) verifies for the
// trust domain, and the URI name constraint keeps out IDs of any other,
// in Go and in go-spiffe (ADR 0051, O3).
func TestNameConstraintAcrossSPIREsCA(t *testing.T) {
	now := time.Now()
	a, _ := NewAuthority(td, now)
	ca, caKey := intermediate(t, a, now)
	roots := x509.NewCertPool()
	roots.AddCert(a.Cert)
	mids := x509.NewCertPool()
	mids.AddCert(ca)
	good := leaf(t, ca, caKey, "spiffe://fw.example.com/workload/a", now)
	bad := leaf(t, ca, caKey, "spiffe://other.example/workload/a", now)
	opts := x509.VerifyOptions{Roots: roots, Intermediates: mids, KeyUsages: []x509.ExtKeyUsage{x509.ExtKeyUsageAny}}
	if _, err := good.Verify(opts); err != nil {
		t.Errorf("own trust domain refused: %v", err)
	}
	if _, err := bad.Verify(opts); err == nil || !strings.Contains(err.Error(), "constraint") {
		t.Errorf("other trust domain: %v", err)
	}
	b := x509bundle.FromX509Authorities(td, []*x509.Certificate{a.Cert})
	if id, _, err := x509svid.Verify([]*x509.Certificate{good, ca}, b); err != nil || id.String() != "spiffe://fw.example.com/workload/a" {
		t.Errorf("go-spiffe: %v %v", id, err)
	}
	// A leaf of another trust domain cannot even pick this bundle, and
	// with the bundle named for it the constraint refuses the chain.
	other := spiffeid.RequireTrustDomainFromString("other.example")
	if _, _, err := x509svid.Verify([]*x509.Certificate{bad, ca}, x509bundle.FromX509Authorities(other, []*x509.Certificate{a.Cert})); err == nil {
		t.Error("go-spiffe took an ID outside the constraint")
	}
}

func TestExchange(t *testing.T) {
	now := time.Now()
	a, _ := NewAuthority(td, now)
	id, _ := spiffeids.Exchange(td, spiffeids.ExchangeNode, node)
	key, cert, err := a.NewExchange(id, now)
	if err != nil || len(key) == 0 {
		t.Fatal(err)
	}
	c := pemCert(t, cert)
	if c.IsCA || len(c.URIs) != 1 || c.URIs[0].String() != id.String() || c.KeyUsage != x509.KeyUsageDigitalSignature {
		t.Errorf("exchange credential: %+v", c)
	}
	b := x509bundle.FromX509Authorities(td, []*x509.Certificate{a.Cert})
	if got, _, err := x509svid.Verify([]*x509.Certificate{c}, b); err != nil || got != id {
		t.Errorf("not an X509-SVID of the bundle: %v %v", got, err)
	}
	if !a.ExchangeFresh(cert, id, now) || a.ExchangeFresh(cert, id, now.Add(ExchangeTTL/2+time.Minute)) {
		t.Error("freshness")
	}
	other, _ := NewAuthority(td, now)
	if other.ExchangeFresh(cert, id, now) {
		t.Error("fresh under another authority")
	}
	id2, _ := spiffeids.Exchange(td, spiffeids.ExchangeNode, "6f1d0a2b-3c4d-4e5f-8a70-223344556677")
	if a.ExchangeFresh(cert, id2, now) {
		t.Error("fresh for another node")
	}
}

func TestResultJSON(t *testing.T) {
	var r Result
	if err := json.Unmarshal([]byte(`{"enabled":true,"trust_domain":"fw.example.com","node":"`+node+`","server":true}`), &r); err != nil || !r.Enabled || !r.Server {
		t.Fatalf("%+v %v", r, err)
	}
}

func put(t *testing.T, store *confstore.Store, kind model.Kind, id string, obj model.Entity) {
	t.Helper()
	b, _ := json.Marshal(obj)
	op := confstore.Op{Type: confstore.OpCreate, Kind: kind, ID: id, Object: b}
	if cur, ok := store.Current().Get(kind, id); ok {
		op.Type, op.IfMatch = confstore.OpUpdate, cur.GetMeta().Version
	}
	if _, err := store.Commit(context.Background(), "t", "test", []confstore.Op{op}); err != nil {
		t.Fatal(err)
	}
}

func TestRender(t *testing.T) {
	store, err := confstore.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	leads := true
	s := &Stage{Locate: func(*confstore.State) (string, string) { return "", node }, Leads: func() bool { return leads }}
	render := func() Result {
		t.Helper()
		raw, err := s.Render(store.Current())
		if err != nil {
			t.Fatal(err)
		}
		r, err := decode(raw)
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	if r := render(); r.Enabled {
		t.Fatalf("no settings, but enabled: %+v", r)
	}
	const sid = "33333333-3333-4333-8333-333333333333"
	put(t, store, model.KindSPIFFESettings, sid, &model.SPIFFESettings{Meta: model.Meta{ID: sid, Name: "spiffe", Scope: "global"}, Enabled: true})
	r := render()
	if !r.Enabled || !r.Server || r.TrustDomain != "33333333-3333-4333-8333-333333333333.testudo.invalid" || r.Node != node ||
		r.ComponentTTL != 12*time.Hour || !strings.Contains(r.ServerConf, `ca_ttl = "168h"`) ||
		!strings.Contains(r.AgentConf, "spiffe://33333333-3333-4333-8333-333333333333.testudo.invalid/testudo/node/"+node+"/core") {
		t.Fatalf("enabled: %+v", r)
	}
	leads = false
	if r := render(); r.Server || r.ServerConf != "" || r.AgentConf == "" {
		t.Fatalf("not the leader: %+v", r)
	}
	s.Locate = func(*confstore.State) (string, string) { return "", "" }
	if _, err := s.Render(store.Current()); err == nil || !strings.Contains(err.Error(), "node of the model") {
		t.Fatalf("no node: %v", err)
	}
}

// put updates an object it created before (the namespace test turns
// SPIFFE off again that way).
func TestPutUpdates(t *testing.T) {
	store, err := confstore.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	const sid = "33333333-3333-4333-8333-333333333333"
	set := &model.SPIFFESettings{Meta: model.Meta{ID: sid, Name: "spiffe", Scope: "global"}, Enabled: true}
	put(t, store, model.KindSPIFFESettings, sid, set)
	set.Enabled = false
	put(t, store, model.KindSPIFFESettings, sid, set)
	if Settings(store.Current()).Enabled {
		t.Fatal("still enabled")
	}
}
