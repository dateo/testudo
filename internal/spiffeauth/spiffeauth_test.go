package spiffeauth

import (
	"context"
	"crypto"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"net"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/spiffe/go-spiffe/v2/bundle/x509bundle"
	"github.com/spiffe/go-spiffe/v2/spiffeid"
	"github.com/spiffe/go-spiffe/v2/spiffetls/tlsconfig"
	"github.com/spiffe/go-spiffe/v2/svid/x509svid"

	"github.com/dateo/testudo/internal/spirestage"
)

var (
	td      = spiffeid.RequireTrustDomainFromString("fw.example.test")
	core    = spiffeid.RequireFromPath(td, "/testudo/node/5e0c9f1a-2b3c-4d5e-8f70-112233445566/core")
	allowed = spiffeid.RequireFromPath(td, "/workload/poc")
	other   = spiffeid.RequireFromPath(td, "/workload/other")
)

type source struct {
	svid   *x509svid.SVID
	bundle *x509bundle.Bundle
}

func (s source) GetX509SVID() (*x509svid.SVID, error) { return s.svid, nil }
func (s source) GetX509BundleForTrustDomain(t spiffeid.TrustDomain) (*x509bundle.Bundle, error) {
	return s.bundle.GetX509BundleForTrustDomain(t)
}

func svid(t *testing.T, a *spirestage.Authority, id spiffeid.ID, now time.Time, ttl time.Duration) *x509svid.SVID {
	t.Helper()
	key, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	certPEM, err := a.IssueSVID(id, &key.PublicKey, now, ttl)
	if err != nil {
		t.Fatal(err)
	}
	blk, _ := pem.Decode(certPEM)
	c, err := x509.ParseCertificate(blk.Bytes)
	if err != nil {
		t.Fatal(err)
	}
	return &x509svid.SVID{ID: id, Certificates: []*x509.Certificate{c}, PrivateKey: crypto.Signer(key)}
}

// listen serves the listener on loopback with the authority's bundle.
func listen(t *testing.T, a *spirestage.Authority, allow Allow) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	src := source{svid(t, a, core, time.Now(), time.Hour), x509bundle.FromX509Authorities(td, []*x509.Certificate{a.Cert})}
	go func() { _ = Serve(ctx, ln, src, allow) }()
	return ln.Addr().String()
}

// call asks whoami as the given SVID (nil: no client certificate),
// checking the server is Testudo's engine.
func call(t *testing.T, a *spirestage.Authority, addr string, as *x509svid.SVID) (Whoami, error) {
	t.Helper()
	bundle := x509bundle.FromX509Authorities(td, []*x509.Certificate{a.Cert})
	var cfg *tls.Config
	if as != nil {
		cfg = tlsconfig.MTLSClientConfig(as, bundle, tlsconfig.AuthorizeID(core))
	} else {
		cfg = tlsconfig.TLSClientConfig(bundle, tlsconfig.AuthorizeID(core))
	}
	c := &http.Client{Timeout: 5 * time.Second, Transport: &http.Transport{TLSClientConfig: cfg}}
	defer c.CloseIdleConnections()
	resp, err := c.Get("https://" + addr + WhoamiPath)
	if err != nil {
		return Whoami{}, err
	}
	defer resp.Body.Close()
	var w Whoami
	if resp.StatusCode != http.StatusOK {
		return w, &statusError{resp.Status}
	}
	return w, json.NewDecoder(resp.Body).Decode(&w)
}

type statusError struct{ s string }

func (e *statusError) Error() string { return e.s }

func TestWhoami(t *testing.T) {
	now := time.Now()
	a, err := spirestage.NewAuthority(td, now)
	if err != nil {
		t.Fatal(err)
	}
	var allow atomic.Value
	allow.Store(allowed)
	addr := listen(t, a, func() (spiffeid.ID, bool) {
		id := allow.Load().(spiffeid.ID)
		return id, !id.IsZero()
	})

	me := svid(t, a, allowed, now, time.Hour)
	w, err := call(t, a, addr, me)
	if err != nil || w.SPIFFEID != allowed.String() || !w.Expires.Equal(me.Certificates[0].NotAfter.UTC()) {
		t.Fatalf("allowed caller: %+v %v", w, err)
	}

	refused := func(name string, as *x509svid.SVID, via *spirestage.Authority) {
		t.Helper()
		if via == nil {
			via = a
		}
		if w, err := call(t, via, addr, as); err == nil {
			t.Errorf("%s let in: %+v", name, w)
		}
	}
	refused("another ID", svid(t, a, other, now, time.Hour), nil)
	refused("no client certificate", nil, nil)
	refused("an expired SVID", svid(t, a, allowed, now.Add(-2*time.Hour), time.Hour), nil)
	foreign, _ := spirestage.NewAuthority(td, now)
	// The client trusts the server through the real bundle, but presents
	// an SVID of another authority with the allowed ID.
	refused("the allowed ID from another authority", svid(t, foreign, allowed, now, time.Hour), nil)

	// The authority's name constraint: an SVID it signed for another
	// trust domain fails the chain.
	outside := spiffeid.RequireFromString("spiffe://other.example/workload/poc")
	refused("an ID outside the name constraint", svid(t, a, outside, now, time.Hour), nil)

	// The model's change applies at the next handshake.
	allow.Store(other)
	refused("the formerly allowed ID", me, nil)
	allow.Store(spiffeid.ID{})
	refused("anyone with none allowed", me, nil)
}

func TestHandlerWithoutTLS(t *testing.T) {
	ln, _ := net.Listen("tcp", "127.0.0.1:0")
	srv := &http.Server{Handler: Handler(), ReadHeaderTimeout: time.Second}
	go func() { _ = srv.Serve(ln) }()
	defer srv.Close()
	resp, err := http.Get("http://" + ln.Addr().String() + WhoamiPath)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Errorf("plain HTTP: %s", resp.Status)
	}
	if !strings.HasPrefix(Addr, "127.0.0.1:") {
		t.Errorf("the proof of concept's listener leaves loopback: %s", Addr)
	}
}
