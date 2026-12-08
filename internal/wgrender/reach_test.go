package wgrender

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/dateo/testudo/internal/confstore"
	"github.com/dateo/testudo/internal/model"
)

// TestClientRoutesFollowAccess (#145): a split-tunnel client of a user
// routes the tunnel's network, the resources the tunnel routes for the
// user's group and their standing access; a grant adds its target while
// it is in force and takes it away when it is revoked. A resource the
// user may only ask for is not routed, nor anything for a peer without a
// user.
func TestClientRoutesFollowAccess(t *testing.T) {
	s, err := confstore.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	ctx := context.Background()
	res := func(n int) model.Ref[model.AccessResource] { return model.Ref[model.AccessResource]{ID: id(n)} }
	everyone := model.AccessStep{Type: model.StepWho, Everyone: true}
	grant := model.AccessStep{Type: model.StepGrant, MaxDuration: "1h"}
	road := meta(20, "road")
	road.Scope = model.NodeScope(id(nodeN))
	for _, e := range []model.Entity{
		&model.Site{Meta: meta(siteN, "hq")},
		&model.ClusterNode{Meta: meta(nodeN, "fw1"), Site: model.Ref[model.Site]{ID: id(siteN)}, Hostname: "fw1", Address: "10.0.0.1"},
		&model.Zone{Meta: meta(10, "vpn"), DefaultAction: "drop"},
		&model.Group{Meta: meta(11, "phones")},
		&model.User{Meta: meta(12, "alice"), Username: "alice", Source: "local", Groups: []model.Ref[model.Group]{{ID: id(11)}}},
		&model.AccessResource{Meta: meta(40, "web1"), Type: "network", Target: "10.66.81.11", Protocol: "tcp", Ports: "80"},
		&model.AccessResource{Meta: meta(41, "web2"), Type: "network", Target: "10.66.81.12", Protocol: "tcp", Ports: "80"},
		&model.AccessResource{Meta: meta(42, "intranet"), Type: "network", Target: "10.66.81.20", Protocol: "tcp", Ports: "443"},
		&model.AccessResource{Meta: meta(43, "vault"), Type: "network", Target: "10.66.82.0/24", Protocol: "any"},
		&model.AccessPolicy{Meta: meta(50, "web1-on-request"), Resource: res(40), Steps: []model.AccessStep{everyone, {Type: model.StepApproval}, grant}},
		&model.AccessPolicy{Meta: meta(51, "everyone-web2"), Resource: res(41), Steps: []model.AccessStep{everyone, grant}},
		&model.AccessPolicy{Meta: meta(52, "vault-on-request"), Resource: res(43), Steps: []model.AccessStep{everyone, {Type: model.StepApproval}, grant}},
		&model.WGTunnel{Meta: road, Enabled: true, Device: "wg0", Mode: "road_warrior", ListenPort: 51820,
			Addresses: []string{"10.8.0.1/24"}, PublicKey: keyA, Zone: model.Ref[model.Zone]{ID: id(10)}, Endpoint: "vpn.example.com:51820",
			GroupResources: []model.TunnelGroupResources{{Group: model.Ref[model.Group]{ID: id(11)}, Resources: []model.Ref[model.AccessResource]{res(42)}}}},
		&model.WGPeer{Meta: meta(30, "alice-phone"), Enabled: true, Tunnel: tun(20), PublicKey: keyB, AllowedIPs: []string{"10.8.0.2/32"},
			User: model.Ref[model.User]{ID: id(12)}},
		&model.WGPeer{Meta: meta(31, "kiosk"), Enabled: true, Tunnel: tun(20), PublicKey: keyC, AllowedIPs: []string{"10.8.0.3/32"}},
	} {
		if _, err := s.Create(ctx, "test", e); err != nil {
			t.Fatalf("create %s: %v", e.GetMeta().Name, err)
		}
	}
	routes := func(peer int) []string {
		t.Helper()
		c, err := ClientFor(s.Current(), id(peer))
		if err != nil {
			t.Fatal(err)
		}
		return c.AllowedIPs
	}
	if got, want := routes(30), []string{"10.8.0.0/24", "10.66.81.12/32", "10.66.81.20/32"}; !slices.Equal(got, want) {
		t.Fatalf("no grant: %v, want %v", got, want)
	}
	if got := routes(31); !slices.Equal(got, []string{"10.8.0.0/24"}) {
		t.Fatalf("a peer without a user: %v", got)
	}

	ends := time.Now().Add(time.Hour)
	if _, err := s.Create(ctx, "test", &model.AccessGrant{Meta: meta(60, "alice-web1"), Resource: res(40), User: model.Ref[model.User]{ID: id(12)},
		Policy: model.Ref[model.AccessPolicy]{ID: id(50)}, Ends: &ends, ApprovedBy: "dave"}); err != nil {
		t.Fatal(err)
	}
	if got := routes(30); !slices.Contains(got, "10.66.81.11/32") || slices.Contains(got, "10.66.82.0/24") {
		t.Fatalf("grant in force: %v", got)
	}
	g, _ := s.Current().Get(model.KindAccessGrant, id(60))
	if err := s.Delete(ctx, "test", model.KindAccessGrant, id(60), g.GetMeta().Version); err != nil {
		t.Fatal(err)
	}
	if got := routes(30); slices.Contains(got, "10.66.81.11/32") {
		t.Fatalf("after the revoke: %v", got)
	}
}
