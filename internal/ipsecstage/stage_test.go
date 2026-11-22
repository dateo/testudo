package ipsecstage

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/noahzmr/testudo/internal/confstore"
	"github.com/noahzmr/testudo/internal/model"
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
