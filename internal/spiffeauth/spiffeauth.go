// Package spiffeauth is the proof of concept's mTLS listener (ADR 0051 §9,
// PR 5): Testudo presents its engine's X.509-SVID, which it takes from the
// SPIRE agent's Workload API, and lets in the one workload identity
// spiffe_settings.poc_allow names. GET /api/v1/spiffe/whoami answers with
// the caller's SPIFFE ID.
//
// It listens on loopback only: the API listener with zones and policies
// (ADR 0051 §5) replaces it.
package spiffeauth

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"time"

	"github.com/spiffe/go-spiffe/v2/bundle/x509bundle"
	"github.com/spiffe/go-spiffe/v2/spiffeid"
	"github.com/spiffe/go-spiffe/v2/spiffetls"
	"github.com/spiffe/go-spiffe/v2/spiffetls/tlsconfig"
	"github.com/spiffe/go-spiffe/v2/svid/x509svid"
	"github.com/spiffe/go-spiffe/v2/workloadapi"
)

// Addr is where the listener runs.
const Addr = "127.0.0.1:8444"

// WhoamiPath answers with the caller's identity.
const WhoamiPath = "/api/v1/spiffe/whoami"

// Source gives the listener its own SVID and the trust bundle it checks
// callers against. *workloadapi.X509Source is one; it follows the agent's
// rotations.
type Source interface {
	x509svid.Source
	x509bundle.Source
}

// Allow names the one identity let in now; false lets none in. It is
// asked at every handshake, so a change of the model takes effect on the
// next connection.
type Allow func() (spiffeid.ID, bool)

// ErrNotAllowed is the handshake's answer to any other identity.
var ErrNotAllowed = errors.New("spiffeauth: this SPIFFE ID may not call the listener")

// TLSConfig is the listener's: mTLS, the caller's chain verified against
// the trust bundle (go-spiffe: one URI SAN, a spiffe ID, not expired),
// then authorized by allow.
func TLSConfig(src Source, allow Allow) *tls.Config {
	auth := func(id spiffeid.ID, _ [][]*x509.Certificate) error {
		want, ok := allow()
		if !ok || id != want {
			return fmt.Errorf("%w: %s", ErrNotAllowed, id)
		}
		return nil
	}
	cfg := tlsconfig.MTLSServerConfig(src, src, auth)
	cfg.MinVersion = tls.VersionTLS13
	return cfg
}

// Whoami is the caller's identity as the listener saw it.
type Whoami struct {
	SPIFFEID string    `json:"spiffe_id"`
	Expires  time.Time `json:"expires"`
}

// Handler serves WhoamiPath.
func Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET "+WhoamiPath, func(w http.ResponseWriter, r *http.Request) {
		if r.TLS == nil || len(r.TLS.PeerCertificates) == 0 {
			http.Error(w, "no client certificate", http.StatusUnauthorized)
			return
		}
		id, err := spiffetls.PeerIDFromConnectionState(*r.TLS)
		if err != nil {
			http.Error(w, err.Error(), http.StatusUnauthorized)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(Whoami{SPIFFEID: id.String(), Expires: r.TLS.PeerCertificates[0].NotAfter.UTC()})
	})
	return mux
}

// Serve runs the listener on ln until ctx ends.
func Serve(ctx context.Context, ln net.Listener, src Source, allow Allow) error {
	srv := &http.Server{Handler: Handler(), ReadHeaderTimeout: 5 * time.Second}
	tl := tls.NewListener(ln, TLSConfig(src, allow))
	go func() {
		<-ctx.Done()
		srv.Close()
	}()
	err := srv.Serve(tl)
	if ctx.Err() != nil {
		return nil
	}
	return err
}

// WorkloadSource connects to the SPIRE agent's Workload API at socket and
// waits, until ctx ends, for this process's first SVID.
func WorkloadSource(ctx context.Context, socket string) (*workloadapi.X509Source, error) {
	return workloadapi.NewX509Source(ctx, workloadapi.WithClientOptions(workloadapi.WithAddr("unix://"+socket)))
}
