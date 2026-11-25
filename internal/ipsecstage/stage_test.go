package ipsecstage

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/noahzmr/testudo/internal/confstore"
	"github.com/noahzmr/testudo/internal/model"
	"github.com/noahzmr/testudo/internal/netops"
)

func state(t *testing.T, tunnels ...*model.IPsecTunnel) (*confstore.State, *Stage) {
	t.Helper()
	store, err := confstore.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	ctx := context.Background()
	site, _ := store.Create(ctx, "t", &model.Site{Meta: model.Meta{Name: "hq"}})
	node, _ := store.Create(ctx, "t", &model.ClusterNode{Meta: model.Meta{Name: "fw1"},
		Site: model.Ref[model.Site]{ID: site.GetMeta().ID}, Hostname: "fw1", Address: "198.18.0.1"})
	for _, tun := range tunnels {
		tun.Scope = model.NodeScope(node.GetMeta().ID)
		if _, err := store.Create(ctx, "t", tun); err != nil {
			t.Fatal(err)
		}
	}
	return store.Current(), &Stage{RunDir: "/run/x", Dir: t.TempDir(),
		Locate: func(*confstore.State) (string, string) { return site.GetMeta().ID, node.GetMeta().ID }}
}

const key = "a-long-pre-shared-key-for-the-test"

func TestRenderDefaultsAndSecrets(t *testing.T) {
	st, s := state(t,
		&model.IPsecTunnel{Meta: model.Meta{Name: "partner"}, Enabled: true, Device: "ipsec0", InterfaceID: 1, RemoteAddress: "203.0.113.7",
			PSK: key, RemoteNetworks: []string{"10.20.0.0/16"}},
		&model.IPsecTunnel{Meta: model.Meta{Name: "roaming"}, Enabled: true, Device: "ipsec1", InterfaceID: 2, PSK: key,
			RemoteNetworks: []string{"10.30.0.0/16"}})
	raw, err := s.Render(st)
	if err != nil {
		t.Fatal(err)
	}
	var a artifact
	json.Unmarshal(raw, &a)
	p, r := a.Conns[0], a.Conns[1]
	if p.RemoteID != "203.0.113.7" || p.StartAction != "" || p.IfID != 1 || strings.Join(p.LocalTS, " ") != "0.0.0.0/0 ::/0" ||
		p.Proposals[0] != DefaultIKE[0] || p.DPDDelay != "30s" {
		t.Errorf("partner: %+v", p)
	}
	// Without a peer address the tunnel only answers, for any peer.
	if r.StartAction != "none" || r.RemoteAddrs[0] != "%any" || r.RemoteID != "" {
		t.Errorf("roaming: %+v", r)
	}
	if shown := string(s.Redact(raw)); strings.Contains(shown, key) || !strings.Contains(shown, model.SecretMask) {
		t.Errorf("a shown artifact carries the key:\n%s", shown)
	}
	if strings.Contains(s.Conf(), key) {
		t.Error("strongswan.conf carries the key")
	}
}

func TestRenderRefusesClashes(t *testing.T) {
	st, s := state(t,
		&model.IPsecTunnel{Meta: model.Meta{Name: "a"}, Enabled: true, Device: "ipsec0", InterfaceID: 7, PSK: key, RemoteNetworks: []string{"10.1.0.0/16"}},
		&model.IPsecTunnel{Meta: model.Meta{Name: "b"}, Enabled: true, Device: "ipsec1", InterfaceID: 7, PSK: key, RemoteNetworks: []string{"10.2.0.0/16"},
			IKEProposals: []string{"aes256-sha256-modp2048; rm -rf /"}})
	_, err := s.Render(st)
	if err == nil || !strings.Contains(err.Error(), "same interface id") || !strings.Contains(err.Error(), "bad proposal") {
		t.Errorf("render: %v", err)
	}
}

// TestKeyFromACredential: a tunnel whose key is a credential gets it in the
// state its stage renders from, and only there.
func TestKeyFromACredential(t *testing.T) {
	store, err := confstore.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	ctx := context.Background()
	site, _ := store.Create(ctx, "t", &model.Site{Meta: model.Meta{Name: "hq"}})
	node, _ := store.Create(ctx, "t", &model.ClusterNode{Meta: model.Meta{Name: "fw1"},
		Site: model.Ref[model.Site]{ID: site.GetMeta().ID}, Hostname: "fw1", Address: "198.18.0.1"})
	cred, err := store.Create(ctx, "t", &model.Credential{Meta: model.Meta{Name: "partner-psk"}, Type: "psk", ValueSet: true})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.Create(ctx, "t", &model.IPsecTunnel{Meta: model.Meta{Name: "partner", Scope: model.NodeScope(node.GetMeta().ID)}, Enabled: true,
		Device: "ipsec0", InterfaceID: 1, RemoteAddress: "203.0.113.7", Credential: model.Ref[model.Credential]{ID: cred.GetMeta().ID},
		RemoteNetworks: []string{"10.20.0.0/16"}}); err != nil {
		t.Fatal(err)
	}
	s := &Stage{RunDir: "/run/x", Dir: t.TempDir(), Locate: func(*confstore.State) (string, string) { return site.GetMeta().ID, node.GetMeta().ID }}
	raw, err := s.Render(store.Current().WithSecrets(func(id string) ([]byte, error) { return []byte(key), nil }))
	if err != nil || !strings.Contains(string(raw), key) {
		t.Fatalf("render: %v\n%s", err, raw)
	}
	if plain, _ := s.Render(store.Current()); strings.Contains(string(plain), key) {
		t.Error("the key reached a render without the secret store")
	}
}

// brokenCharon is a privileged side whose charon starts but never opens
// its control socket, as when the distribution's own charon holds the IKE
// ports and the pid file (Ubuntu's strongswan-starter).
type brokenCharon struct {
	state string
	ops   []string
}

func (b *brokenCharon) DaemonControl(req netops.DaemonRequest) error {
	b.ops = append(b.ops, string(req.Mode))
	switch req.Mode {
	case netops.DaemonStop:
		b.state = "stopped"
	default:
		b.state = "running" // systemd: activating, restarting on failure
	}
	return nil
}
func (b *brokenCharon) DaemonState(string, string) (string, error) { return b.state, nil }
func (b *brokenCharon) SyncIPsec(spec netops.IPsecSpec) error {
	return errors.New("ipsec: charon's control socket " + spec.Socket + ": connect: no such file or directory")
}
func (b *brokenCharon) IPsecStatus(string) ([]netops.IPsecSA, error) { return nil, nil }

// The first tunnel fails to apply when charon never answers; the rollback
// to no tunnels must succeed and stop charon, not ask it to unload first
// and leave it restarting (the scan lab, 2026-11-24).
func TestRollbackStopsACharonThatNeverAnswered(t *testing.T) {
	st, s := state(t, &model.IPsecTunnel{Meta: model.Meta{Name: "branch"}, Enabled: true, Device: "ipsec0",
		InterfaceID: 85, RemoteAddress: "198.51.100.10", PSK: key, RemoteNetworks: []string{"10.66.85.0/24"}})
	b := &brokenCharon{state: "stopped"}
	s.Runner, s.Wait = b, 300*time.Millisecond
	raw, err := s.Render(st)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Apply(context.Background(), raw); err == nil {
		t.Fatal("a tunnel applied although charon never answered")
	}
	none, err := json.Marshal(artifact{})
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Apply(context.Background(), none); err != nil {
		t.Fatalf("rollback to no tunnels: %v", err)
	}
	if b.state != "stopped" || b.ops[len(b.ops)-1] != string(netops.DaemonStop) {
		t.Fatalf("charon %s after the rollback (%v), want it stopped", b.state, b.ops)
	}
	// A charon that keeps restarting after Testudo itself restarted (this
	// stage did not start it) is stopped as well.
	b.state = "running"
	s2 := &Stage{Runner: b, RunDir: s.RunDir, Dir: s.Dir}
	if err := s2.Apply(context.Background(), none); err != nil || b.state != "stopped" {
		t.Fatalf("a running charon without tunnels: %v, %s", err, b.state)
	}
}

// fakeCharon holds the connections loaded into it; a restart empties it.
type fakeCharon struct {
	loaded map[string]bool
	syncs  int
}

func (f *fakeCharon) DaemonControl(req netops.DaemonRequest) error {
	if req.Mode == netops.DaemonRestart || req.Mode == netops.DaemonStop {
		f.loaded = nil
	}
	return nil
}
func (f *fakeCharon) DaemonState(string, string) (string, error) { return "running", nil }
func (f *fakeCharon) SyncIPsec(spec netops.IPsecSpec) error {
	f.syncs++
	f.loaded = map[string]bool{}
	for _, c := range spec.Conns {
		f.loaded[c.Name] = true
	}
	return nil
}
func (f *fakeCharon) IPsecStatus(string) ([]netops.IPsecSA, error) {
	var out []netops.IPsecSA
	for n := range f.loaded {
		out = append(out, netops.IPsecSA{Name: n})
	}
	return out, nil
}

// A charon that systemd started again after a failure has no tunnels:
// the stage loads them again, and does nothing while charon holds them
// (the scan lab, 2026-11-25).
func TestReconcileLoadsTheTunnelsIntoANewCharon(t *testing.T) {
	st, s := state(t, &model.IPsecTunnel{Meta: model.Meta{Name: "branch"}, Enabled: true, Device: "ipsec0",
		InterfaceID: 85, RemoteAddress: "198.51.100.10", PSK: key, RemoteNetworks: []string{"10.66.85.0/24"}})
	f := &fakeCharon{}
	s.Runner = f
	if loaded, err := s.Reconcile(); loaded || err != nil {
		t.Fatalf("before any tunnel was applied: %v %v", loaded, err)
	}
	raw, err := s.Render(st)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Apply(context.Background(), raw); err != nil {
		t.Fatal(err)
	}
	if loaded, err := s.Reconcile(); loaded || err != nil || f.syncs != 1 {
		t.Fatalf("charon holds the tunnel: loaded %v, %v, %d syncs", loaded, err, f.syncs)
	}
	f.loaded = nil // charon failed and systemd started it again
	if loaded, err := s.Reconcile(); !loaded || err != nil || !f.loaded["branch"] {
		t.Fatalf("a charon without the tunnel: loaded %v, %v, holds %v", loaded, err, f.loaded)
	}
}
