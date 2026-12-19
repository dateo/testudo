package spirestage

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"encoding/json"
	"net"
	"net/http"
	"os"
	"strconv"
	"testing"
	"time"

	"github.com/spiffe/go-spiffe/v2/bundle/x509bundle"
	"github.com/spiffe/go-spiffe/v2/spiffeid"
	"github.com/spiffe/go-spiffe/v2/spiffetls/tlsconfig"
	"github.com/spiffe/go-spiffe/v2/svid/x509svid"
	"github.com/spiffe/go-spiffe/v2/workloadapi"

	"github.com/dateo/testudo/internal/confstore"
	"github.com/dateo/testudo/internal/model"
	"github.com/dateo/testudo/internal/netops"
	"github.com/dateo/testudo/internal/spiffeauth"
	"github.com/dateo/testudo/internal/spiffeids"
	"github.com/dateo/testudo/internal/spirectl"
	"github.com/dateo/testudo/internal/spirerender"
	"github.com/dateo/testudo/internal/testnet"
)

// TestNetnsSPIRESingleNode runs the proof of concept on one node
// (ADR 0051 §9, PR 4): with SPIFFE enabled the stage starts SPIRE's
// server and agent with the files it writes, the agent attests with its
// x509pop credential, the server holds the engine's entry, and a process
// the entry's selectors match gets its X.509-SVID from the Workload API,
// chained to the node's identity authority. Disabled again, both stop.
// It needs root (SPIRE's fixed paths) and the testudo-spire package.
func TestNetnsSPIRESingleNode(t *testing.T) {
	if testnet.Isolate(t) {
		return
	}
	for _, b := range []string{"/usr/lib/testudo/spire/bin/spire-server", "/usr/lib/testudo/spire/bin/spire-agent"} {
		if _, err := os.Stat(b); err != nil {
			if os.Getenv(testnet.RequireEnv) != "" {
				t.Fatalf("%s is not installed (the testudo-spire package)", b)
			}
			t.Skipf("%s is not installed", b)
		}
	}
	_ = os.RemoveAll(spirerender.StateDir)
	_ = os.RemoveAll("/run/testudo-spire")

	store, err := confstore.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	const sid = "33333333-3333-4333-8333-333333333333"
	set := &model.SPIFFESettings{Meta: model.Meta{ID: sid, Name: "spiffe", Scope: "global"}, Enabled: true, TrustDomain: "fw.example.test"}
	put(t, store, model.KindSPIFFESettings, sid, set)

	run := &netops.Writer{AllowWrites: true}
	// The test binary stands in for the engine: it is root, and that is
	// what its entry selects.
	self := []spirectl.Selector{{Type: "unix", Value: "uid:" + strconv.Itoa(os.Geteuid())}}
	s := &Stage{Runner: run, Locate: func(*confstore.State) (string, string) { return "", node },
		Leads: func() bool { return true }, RunDir: t.TempDir(), CoreSelectors: self}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	apply := func() {
		t.Helper()
		raw, err := s.Render(store.Current())
		if err != nil {
			t.Fatal(err)
		}
		if err := s.Check(ctx, raw); err != nil {
			t.Fatal(err)
		}
		if err := s.Apply(ctx, raw); err != nil {
			t.Fatalf("apply: %v\n%s", err, logs(s))
		}
		if err := s.Healthy(ctx); err != nil {
			t.Fatalf("healthy: %v\n%s", err, logs(s))
		}
	}
	t.Cleanup(func() {
		for _, d := range []string{AgentDaemon, ServerDaemon} {
			_ = run.DaemonControl(s.request(d, netops.DaemonStop))
		}
	})
	apply()

	td := spiffeid.RequireTrustDomainFromString("fw.example.test")
	core, _ := spiffeids.NodeComponent(td, node, spiffeids.Core)
	c, err := spirectl.Dial(spirerender.ServerSocket)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	entries, err := c.ListEntries(ctx)
	if err != nil || len(entries) != 1 || entries[0].SPIFFEID != core || entries[0].ID != spirectl.EntryID("c0re", "core", node) {
		t.Fatalf("entries: %+v %v", entries, err)
	}

	// The Workload API hands this process the engine's SVID once the
	// agent has the entry (it syncs every few seconds).
	wctx, wcancel := context.WithTimeout(ctx, 90*time.Second)
	defer wcancel()
	var svid *x509svid.SVID
	for svid == nil {
		svid, err = workloadapi.FetchX509SVID(wctx, workloadapi.WithAddr("unix://"+spirerender.AgentSocket))
		if err != nil {
			if wctx.Err() != nil {
				t.Fatalf("no SVID: %v\n%s", err, logs(s))
			}
			time.Sleep(time.Second)
		}
	}
	if svid.ID != core {
		t.Fatalf("SVID for %s, want %s", svid.ID, core)
	}
	auth, err := LoadAuthority(spirerender.UpstreamCert, spirerender.UpstreamKey, td)
	if err != nil {
		t.Fatal(err)
	}
	b := x509bundle.FromX509Authorities(td, []*x509.Certificate{auth.Cert})
	if _, chains, err := x509svid.Verify(svid.Certificates, b); err != nil || len(chains[0]) != 3 {
		t.Fatalf("SVID does not chain to the identity authority through SPIRE's CA: %v", err)
	}
	if ttl := time.Until(svid.Certificates[0].NotAfter); ttl < 11*time.Hour || ttl > 13*time.Hour {
		t.Errorf("component SVID lasts %s, want 12h", ttl)
	}

	// PR 5: the mTLS listener on the engine's SVID from the agent lets
	// in the one ID allowed, with the bundle the Workload API hands out.
	whoami(t, ctx, auth, td, core)

	// A second apply changes nothing and keeps the same entry.
	apply()
	if again, _ := c.ListEntries(ctx); len(again) != 1 {
		t.Fatalf("entries after a second apply: %+v", again)
	}

	set.Enabled = false
	put(t, store, model.KindSPIFFESettings, sid, set)
	apply()
	for _, d := range []string{AgentDaemon, ServerDaemon} {
		if st, _ := run.DaemonStateOf(s.request(d, netops.DaemonStatus)); st == "running" {
			t.Errorf("%s still runs with SPIFFE off", d)
		}
	}
	if fileExists(spirerender.AgentConfig) {
		t.Error("agent.conf left behind: the unit would start on its own")
	}
}

func logs(s *Stage) string {
	var out []byte
	for _, d := range []string{ServerDaemon, AgentDaemon} {
		b, _ := os.ReadFile(s.request(d, "").LogFile)
		if len(b) > 4000 {
			b = b[len(b)-4000:]
		}
		out = append(out, "== "+d+"\n"...)
		out = append(out, b...)
	}
	return string(out)
}

func whoami(t *testing.T, ctx context.Context, auth *Authority, td spiffeid.TrustDomain, core spiffeid.ID) {
	t.Helper()
	src, err := spiffeauth.WorkloadSource(ctx, spirerender.AgentSocket)
	if err != nil {
		t.Fatal(err)
	}
	defer src.Close()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	lctx, cancel := context.WithCancel(ctx)
	defer cancel()
	poc := spiffeid.RequireFromPath(td, "/workload/poc")
	go func() { _ = spiffeauth.Serve(lctx, ln, src, func() (spiffeid.ID, bool) { return poc, true }) }()

	key, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	certPEM, err := auth.IssueSVID(poc, &key.PublicKey, time.Now(), time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	me := &x509svid.SVID{ID: poc, Certificates: []*x509.Certificate{pemCert(t, certPEM)}, PrivateKey: key}
	c := &http.Client{Timeout: 10 * time.Second, Transport: &http.Transport{
		TLSClientConfig: tlsconfig.MTLSClientConfig(me, src, tlsconfig.AuthorizeID(core))}}
	defer c.CloseIdleConnections()
	resp, err := c.Get("https://" + ln.Addr().String() + spiffeauth.WhoamiPath)
	if err != nil {
		t.Fatalf("whoami: %v", err)
	}
	defer resp.Body.Close()
	var w spiffeauth.Whoami
	if err := json.NewDecoder(resp.Body).Decode(&w); err != nil || resp.StatusCode != http.StatusOK || w.SPIFFEID != poc.String() {
		t.Fatalf("whoami: %s %+v %v", resp.Status, w, err)
	}
}
