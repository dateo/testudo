package wifistage

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/dateo/testudo/internal/model"
)

// roamWith adds a second node of the site with a radio and a copy of the
// network named, and a roaming group over both; it returns the group.
func (f *fixture) roamWith(network string, mut func(*model.WiFiRoamingGroup)) *model.WiFiRoamingGroup {
	f.t.Helper()
	ctx := context.Background()
	st := f.store.Current()
	e, _ := st.Get(model.KindClusterNode, f.node)
	site := e.(*model.ClusterNode).Site.ID
	n2, err := f.store.Create(ctx, "t", &model.ClusterNode{Meta: model.Meta{Name: "fw2"}, Site: model.Ref[model.Site]{ID: site}, Hostname: "fw2", Address: "10.255.0.2"})
	if err != nil {
		f.t.Fatal(err)
	}
	at := model.NodeScope(n2.GetMeta().ID)
	var mine *model.WiFiNetwork
	for _, x := range st.List(model.KindWiFiNetwork) {
		if x.GetMeta().Name == network {
			mine = x.(*model.WiFiNetwork)
		}
	}
	radio, err := f.store.Create(ctx, "t", &model.WiFiRadio{Meta: model.Meta{Name: "radio-fw2", Scope: at}, Enabled: true, Device: "wlan0", Band: "2.4ghz", Channel: 11, Country: "DE"})
	if err != nil {
		f.t.Fatal(err)
	}
	copyNet := *mine
	copyNet.Meta = model.Meta{Name: network + "-fw2", Scope: at}
	copyNet.Radio = model.Ref[model.WiFiRadio]{ID: radio.GetMeta().ID}
	copyNet.VLANs = nil
	other, err := f.store.Create(ctx, "t", &copyNet)
	if err != nil {
		f.t.Fatal(err)
	}
	g := &model.WiFiRoamingGroup{Meta: model.Meta{Name: "roam", Scope: model.SiteScope(site)}, Enabled: true,
		Networks: []model.Ref[model.WiFiNetwork]{{ID: mine.ID}, {ID: other.GetMeta().ID}}}
	if mut != nil {
		mut(g)
	}
	out, err := f.store.Create(ctx, "t", g)
	if err != nil {
		f.t.Fatal(err)
	}
	return out.(*model.WiFiRoamingGroup)
}

func has(t *testing.T, conf string, want ...string) {
	t.Helper()
	for _, w := range want {
		if !strings.Contains(conf, w+"\n") {
			t.Errorf("the configuration lacks %q:\n%s", w, conf)
		}
	}
}

func hasNot(t *testing.T, conf string, not ...string) {
	t.Helper()
	for _, w := range not {
		if strings.Contains(conf, w) {
			t.Errorf("the configuration has %q:\n%s", w, conf)
		}
	}
}

// TestRenderRoamingPSK: a WPA2/WPA3 member gets the mixed FT key
// management, its mobility domain, a NAS identifier unique to the node,
// local key derivation and the neighbor reports; no key holders.
func TestRenderRoamingPSK(t *testing.T) {
	f := newFixture(t)
	r := f.radio(&model.WiFiRadio{Enabled: true, Device: "wlp7s0", Band: "2.4ghz", Channel: 1, Country: "DE"})
	f.network(r, &model.WiFiNetwork{Enabled: true, SSID: "Office", Security: "wpa2-wpa3"})
	g := f.roamWith("office", nil)
	res, err := f.render()
	if err != nil {
		t.Fatal(err)
	}
	conf := res.Radios[0].Conf
	node := strings.ReplaceAll(f.node, "-", "")[:12]
	has(t, conf, "wpa_key_mgmt=WPA-PSK FT-PSK SAE FT-SAE", "mobility_domain="+g.MobilityDomain(), "ft_over_ds=0",
		"ft_r0_key_lifetime=3600", "nas_identifier="+node+".wlp7s0", "ft_psk_generate_local=1",
		"rrm_neighbor_report=1", "rrm_beacon_report=1", "bss_transition=1")
	hasNot(t, conf, "r0kh=", "r1kh=", "pmk_r1_push")
}

// TestRenderRoamingSwitches: fast roaming off leaves the plain key
// management; neighbor reports off drops 802.11k/v; a disabled group
// changes nothing.
func TestRenderRoamingSwitches(t *testing.T) {
	f := newFixture(t)
	r := f.radio(&model.WiFiRadio{Enabled: true, Device: "wlp7s0", Band: "2.4ghz", Channel: 1, Country: "DE"})
	f.network(r, &model.WiFiNetwork{Enabled: true, SSID: "Office", Security: "wpa3"})
	f.roamWith("office", func(g *model.WiFiRoamingGroup) { g.NoFastRoaming = true })
	res, err := f.render()
	if err != nil {
		t.Fatal(err)
	}
	has(t, res.Radios[0].Conf, "wpa_key_mgmt=SAE", "bss_transition=1")
	hasNot(t, res.Radios[0].Conf, "FT-", "mobility_domain")

	f2 := newFixture(t)
	r2 := f2.radio(&model.WiFiRadio{Enabled: true, Device: "wlp7s0", Band: "2.4ghz", Channel: 1, Country: "DE"})
	f2.network(r2, &model.WiFiNetwork{Enabled: true, SSID: "Office", Security: "wpa2"})
	f2.roamWith("office", func(g *model.WiFiRoamingGroup) { g.NoNeighborReports, g.Enabled = true, false })
	res, err = f2.render()
	if err != nil {
		t.Fatal(err)
	}
	has(t, res.Radios[0].Conf, "wpa_key_mgmt=WPA-PSK")
	hasNot(t, res.Radios[0].Conf, "FT-", "rrm_", "bss_transition")
}

// TestRenderRoamingEnterprise: an Enterprise member gets FT-EAP and the
// wildcard key holders with the group's key, which the plan hides; without
// the key on the node the network is refused.
func TestRenderRoamingEnterprise(t *testing.T) {
	f := newFixture(t)
	r := f.radio(&model.WiFiRadio{Enabled: true, Device: "wlp7s0", Band: "2.4ghz", Channel: 6, Country: "DE"})
	secretID := f.create(&model.Credential{Meta: model.Meta{Name: "ap-radius"}, Type: "psk", ValueSet: true}).GetMeta().ID
	client := f.create(&model.RADIUSClient{Meta: model.Meta{Name: "this-ap"}, Enabled: true, Addresses: []string{"127.0.0.1"},
		Secret: model.Ref[model.Credential]{ID: secretID}, Vendor: "hostapd"}).GetMeta().ID
	f.network(r, &model.WiFiNetwork{Meta: model.Meta{Name: "corp"}, Enabled: true, SSID: "Corp", Security: "wpa2-enterprise",
		RADIUS: model.Ref[model.RADIUSClient]{ID: client}})
	g := f.roamWith("corp", nil)

	key := strings.Repeat("ab", 32)
	secret := func(string) (string, error) { return "s3cret", nil }
	ftKey := func(id string) (string, error) {
		if id == g.ID {
			return key, nil
		}
		return "", errors.New("no key")
	}
	res, err := Render(f.state(), Options{SiteID: f.site, NodeID: f.node, Secret: secret, FTKey: ftKey})
	if err != nil {
		t.Fatal(err)
	}
	conf := res.Radios[0].Conf
	has(t, conf, "wpa_key_mgmt=WPA-EAP WPA-EAP-SHA256 FT-EAP", "mobility_domain="+g.MobilityDomain(), "pmk_r1_push=1",
		"r0kh=ff:ff:ff:ff:ff:ff * "+key, "r1kh=00:00:00:00:00:00 00:00:00:00:00:00 "+key)
	hasNot(t, conf, "ft_psk_generate_local")
	if strings.Count(conf, "nas_identifier=") != 1 {
		t.Errorf("one nas_identifier per network:\n%s", conf)
	}

	raw, _ := json.Marshal(res)
	red := string((&Stage{}).Redact(raw))
	if strings.Contains(red, key) {
		t.Errorf("the plan shows the group's key:\n%s", red)
	}

	if _, err := Render(f.state(), Options{SiteID: f.site, NodeID: f.node, Secret: secret, FTKey: func(string) (string, error) { return "", errors.New("not yet") }}); err == nil || !strings.Contains(err.Error(), "not on this node yet") {
		t.Errorf("no group key: %v", err)
	}
}
