package nac

import (
	"net/netip"
	"strings"
	"testing"

	"github.com/noahzmr/testudo/internal/model"
)

func TestPortFind(t *testing.T) {
	sw := SwitchData{Ports: []SwitchPort{
		{Names: []string{"Gi1/0/13", "GigabitEthernet1/0/13"}, VID: 20},
		{Names: []string{"ether5"}, VID: 30},
		{Names: []string{"sfp5"}, VID: 40},
		{Names: []string{"1:7", "Port 7", "desk 3.12"}, VID: 50},
	}}
	for _, c := range []struct {
		port string
		vid  int // 0: not found
	}{
		{"GigabitEthernet1/0/13", 20}, // exact (Cisco sends the long name)
		{"gi1/0/13", 20},              // case aside
		{"1/0/13", 20},                // by its key
		{"ether5", 30},                // exact beats a shared key
		{"5", 0},                      // ether5 and sfp5: ambiguous
		{"1:7", 50},
		{"desk 3.12", 50}, // the alias
		{"1:8", 0},
		{"", 0},
	} {
		got := sw.Find(c.port)
		if (got == nil) != (c.vid == 0) || (got != nil && got.VID != c.vid) {
			t.Errorf("Find(%q) = %+v, want VLAN %d", c.port, got, c.vid)
		}
	}
}

// TestZoneScope: a zone scope covers the ports whose access VLAN is in the
// zone, as the switch last reported them; the more specific scopes still
// win; without switch data it covers nothing.
func TestZoneScope(t *testing.T) {
	p := drafts()
	// Building C: zone clients (VLAN 20) in Monitor, beside the site's Enforce.
	p.Scopes = append(p.Scopes[:2:2], append([]*model.NACScope{{Meta: m("s-zone", "Clients zone"), Applies: "zone", Mode: "monitor",
		Zone: ref[model.Zone]("z-clients"), Default: ref[model.NACRole]("corp")}}, p.Scopes[2:]...)...)
	core := netip.MustParseAddr("10.0.0.2")
	sw := SwitchData{Ports: []SwitchPort{{Names: []string{"1/20"}, VID: 20}, {Names: []string{"1/21"}, VID: 30}}, Carried: []int{20, 30, 900}}
	env := env()
	env.Switch = func(id string) (SwitchData, bool) { return sw, id == "sw1" }

	d := p.Decide(Request{Client: "sw-core-01", NASAddr: core, MAC: "aa:bb:cc:00:00:01", Port: "1/20"}, env)
	if d.Scope != "Clients zone" || d.Mode != "monitor" || !d.Accept || d.Role != "Corporate" {
		t.Errorf("a port in the zone: %+v", d)
	}
	d = p.Decide(Request{Client: "sw-core-01", NASAddr: core, MAC: "aa:bb:cc:00:00:01", Port: "1/21"}, env)
	if d.Scope != "Frankfurt" || d.Result != "registration" {
		t.Errorf("a port in another VLAN: %+v", d)
	}
	// The ports scope of floor 2 is more specific than any zone scope.
	d = p.Decide(Request{Client: "sw-floor2", NASAddr: netip.MustParseAddr("10.0.0.3"), MAC: "aa:bb:cc:00:00:01", Port: "1:7"}, env)
	if d.Scope != "Building B, floor 3" {
		t.Errorf("ports beat zone: %+v", d)
	}
	// No poll of the switch: the zone scope cannot apply.
	env.Switch = func(string) (SwitchData, bool) { return SwitchData{}, false }
	d = p.Decide(Request{Client: "sw-core-01", NASAddr: core, MAC: "aa:bb:cc:00:00:01", Port: "1/20"}, env)
	if d.Scope != "Frankfurt" {
		t.Errorf("unpolled switch: %+v", d)
	}
}

// TestZoneFallbackPorts: the fallback table lists every name of every port
// in a zone scope, per client; a port is in one scope only.
func TestZoneFallbackPorts(t *testing.T) {
	p := drafts()
	p.Scopes = []*model.NACScope{
		{Meta: m("s-a", "Clients zone"), Applies: "zone", Mode: "monitor", Zone: ref[model.Zone]("z-clients")},
		{Meta: m("s-b", "Printers zone"), Applies: "zone", Mode: "enforce", Zone: ref[model.Zone]("z-printers")},
	}
	d := Deps{Switch: func(id string) (SwitchData, bool) {
		switch id {
		case "sw1":
			return SwitchData{Ports: []SwitchPort{{Names: []string{"Gi1/0/1", "GigabitEthernet1/0/1"}, VID: 20}, {Names: []string{"Gi1/0/2"}, VID: 30}, {Names: []string{"Gi1/0/3"}, VID: 99}}}, true
		case "sw2":
			return SwitchData{Ports: []SwitchPort{{Names: []string{"1:1"}, VID: 30}}}, true
		}
		return SwitchData{}, false
	}}
	f := p.fallback(d)
	want := map[string]string{
		"sw-core-01|Gi1/0/1": "Clients zone", "sw-core-01|GigabitEthernet1/0/1": "Clients zone",
		"sw-core-01|Gi1/0/2": "Printers zone", "sw-floor2|1:1": "Printers zone",
	}
	if len(f.ZonePorts) != len(want) {
		t.Errorf("zone ports %v, want %v", f.ZonePorts, want)
	}
	for k, v := range want {
		if f.ZonePorts[k] != v {
			t.Errorf("%s: %q, want %q", k, f.ZonePorts[k], v)
		}
	}
	for _, s := range f.Scopes[:2] {
		if !s.Zone {
			t.Errorf("scope %s is not a zone scope in the fallback", s.Name)
		}
	}
}

func TestExpandPorts(t *testing.T) {
	for in, want := range map[string]string{
		"Gi1/0/1-3":        "Gi1/0/1,Gi1/0/2,Gi1/0/3",
		"1:1-1:3":          "1:1,1:2,1:3",
		"ether2-4, ether9": "ether2,ether3,ether4,ether9",
		"1/3":              "1/3",
	} {
		if got := strings.Join(ExpandPorts(in), ","); got != want {
			t.Errorf("%q: %s, want %s", in, got, want)
		}
	}
}

func TestNormalizeMAC(t *testing.T) {
	for in, want := range map[string]string{"AA-BB-CC-00-00-01": "aa:bb:cc:00:00:01", "aabb.cc00.0002": "aa:bb:cc:00:00:02", "AABBCC000003": "aa:bb:cc:00:00:03", "nope": ""} {
		if got := NormalizeMAC(in); got != want {
			t.Errorf("%q: %q", in, got)
		}
	}
}
