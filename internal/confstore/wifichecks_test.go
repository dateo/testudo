package confstore

import (
	"fmt"
	"strings"
	"testing"

	"github.com/dateo/testudo/internal/model"
)

func TestWiFiRoamingChecks(t *testing.T) {
	s := open(t)
	hq := mustCreate(t, s, "a", &model.Site{Meta: model.Meta{Name: "hq"}}).GetMeta().ID
	branch := mustCreate(t, s, "a", &model.Site{Meta: model.Meta{Name: "branch"}}).GetMeta().ID
	node := func(name, site, sync string) string {
		return mustCreate(t, s, "a", &model.ClusterNode{Meta: model.Meta{Name: name}, Site: model.Ref[model.Site]{ID: site},
			Hostname: name, Address: "192.0.2.1", SyncAddress: sync}).GetMeta().ID
	}
	fw1, fw2, br1 := node("fw1", hq, "10.9.9.1"), node("fw2", hq, "10.9.9.2"), node("br1", branch, "")
	wifi := mustCreate(t, s, "a", &model.Zone{Meta: model.Meta{Name: "wifi"}, DefaultAction: "drop"}).GetMeta().ID
	guest := mustCreate(t, s, "a", &model.Zone{Meta: model.Meta{Name: "guest"}, DefaultAction: "drop"}).GetMeta().ID
	psk := mustCreate(t, s, "a", &model.Credential{Meta: model.Meta{Name: "wifi-psk"}, Type: "psk", ValueSet: true}).GetMeta().ID
	other := mustCreate(t, s, "a", &model.Credential{Meta: model.Meta{Name: "other-psk"}, Type: "psk", ValueSet: true}).GetMeta().ID

	// One radio per node with its device in a zone.
	devs := 0
	net := func(name, node, zone, cred string, f func(*model.WiFiNetwork)) string {
		devs++
		dev := fmt.Sprintf("wlan%d", devs)
		at := func(m model.Meta) model.Meta { m.Scope = model.NodeScope(node); return m }
		radio := mustCreate(t, s, "a", &model.WiFiRadio{Meta: at(model.Meta{Name: name + "-radio"}), Enabled: true, Device: dev,
			Band: "2.4ghz", Channel: 1, Country: "DE"}).GetMeta().ID
		if zone != "" {
			mustCreate(t, s, "a", &model.Interface{Meta: at(model.Meta{Name: name + "-if"}), Enabled: true, Device: dev,
				Zone: model.Ref[model.Zone]{ID: zone}, Addresses: []string{"10.20.0.1/24"}})
		}
		n := &model.WiFiNetwork{Meta: at(model.Meta{Name: name}), Enabled: true, Radio: model.Ref[model.WiFiRadio]{ID: radio},
			SSID: "corp", Security: "wpa2-wpa3", Credential: model.Ref[model.Credential]{ID: cred}}
		if f != nil {
			f(n)
		}
		return mustCreate(t, s, "a", n).GetMeta().ID
	}
	a := net("corp-fw1", fw1, wifi, psk, nil)
	b := net("corp-fw2", fw2, wifi, psk, nil)

	group := func(name string, ids ...string) *model.WiFiRoamingGroup {
		g := &model.WiFiRoamingGroup{Meta: model.Meta{Name: name, Scope: model.SiteScope(hq)}, Enabled: true}
		for _, id := range ids {
			g.Networks = append(g.Networks, model.Ref[model.WiFiNetwork]{ID: id})
		}
		return g
	}
	refuse := func(g *model.WiFiRoamingGroup, want string) {
		t.Helper()
		if _, err := s.Create(ctx, "a", g); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v, want %q", g.Name, err, want)
		}
	}

	refuse(group("one", a), "networks")
	refuse(group("twice", a, a), "listed twice")
	if _, err := s.Create(ctx, "a", &model.WiFiRoamingGroup{Meta: model.Meta{Name: "global", Scope: model.ScopeGlobal},
		Networks: []model.Ref[model.WiFiNetwork]{{ID: a}, {ID: b}}}); err == nil || !strings.Contains(err.Error(), "site") {
		t.Errorf("a global group: %v", err)
	}

	sameNode := net("corp-fw1-b", fw1, wifi, psk, func(n *model.WiFiNetwork) { n.Radio.ID = s.mustFind(t, "corp-fw1") })
	refuse(group("same-node", a, sameNode), "same node")
	away := net("corp-br1", br1, wifi, psk, nil)
	refuse(group("away", a, away), "not in the group's site")
	otherSSID := net("other-ssid", fw2, wifi, psk, func(n *model.WiFiNetwork) { n.SSID = "corp2" })
	refuse(group("ssid", a, otherSSID), "name (SSID)")
	otherKey := net("other-key", fw2, wifi, other, nil)
	refuse(group("key", a, otherKey), "passphrase credential")
	otherZone := net("other-zone", fw2, guest, psk, nil)
	refuse(group("zone", a, otherZone), "different zones")

	g := mustCreate(t, s, "a", group("corp", a, b))
	if md := g.MobilityDomain(); len(md) != 4 {
		t.Errorf("mobility domain %q", md)
	}
	refuse(group("corp-again", a, b), "in roaming group \"corp\" already")

	// An HA pair of the two nodes needs its virtual address on the segment.
	pair := &model.HAPair{Meta: model.Meta{Name: "edge", Scope: model.SiteScope(hq)}, Enabled: true,
		SyncInterface: model.Ref[model.Interface]{ID: "sync0"},
		Nodes:         []model.Ref[model.ClusterNode]{{ID: fw1}, {ID: fw2}},
		Instances:     []model.VRRPInstance{{Interface: model.Ref[model.Interface]{ID: "lan"}, VRID: 51, VirtualIPs: []string{"10.0.0.1/24"}}}}
	if _, err := s.Create(ctx, "a", pair); err == nil || !strings.Contains(err.Error(), "keeps no virtual address") {
		t.Errorf("a pair without a virtual address on the Wi-Fi segment: %v", err)
	}
}

// mustFind is the radio of the network named.
func (s *Store) mustFind(t *testing.T, network string) string {
	t.Helper()
	for _, e := range s.Current().List(model.KindWiFiNetwork) {
		if e.GetMeta().Name == network {
			return e.(*model.WiFiNetwork).Radio.ID
		}
	}
	t.Fatalf("no network %q", network)
	return ""
}
