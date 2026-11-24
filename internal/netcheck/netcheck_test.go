package netcheck

import (
	"net/netip"
	"strings"
	"testing"
	"time"

	"github.com/noahzmr/testudo/internal/infra"
)

const hostMAC = "3c:7c:3f:12:9a:01"

var now = time.Date(2026, 11, 24, 10, 0, 0, 0, time.UTC)

// clean: Testudo's eth3 is plugged into core Te1/1/1, a trunk carrying
// 20, 30 and 40 (native 10), where Testudo has eth3.20 (clients),
// eth3.30 (guests) and eth3.40 (wlan); host desktop (10.20.0.87) sits
// alone on the access port Gi1/0/14 in VLAN 20; nothing else is wrong.
func clean() Input {
	nb := func(ifIndex int, local, chassis, port, sys string, caps ...string) infra.Neighbor {
		return infra.Neighbor{Protocol: "lldp", IfIndex: ifIndex, LocalPort: local, ChassisID: chassis, PortID: port, SysName: sys, Caps: caps}
	}
	fw := infra.Device{ID: "fw", Profile: "local", System: infra.System{Name: "fw-fra-01"},
		Ports:     []infra.Port{{IfIndex: 3, Name: "eth3", Oper: "up", Type: 6}},
		Neighbors: []infra.Neighbor{nb(3, "eth3", "core", "Te1/1/1", "sw-core-01", "bridge")}}
	core := infra.Device{ID: "core", ChassisID: "core", Adapter: "cisco",
		System:  infra.System{Name: "sw-core-01", ObjectID: "1.3.6.1.4.1.9.1.2694", Descr: "Cisco IOS Software, Version 17.9.4"},
		Chassis: infra.Chassis{Vendor: "Cisco", Model: "C9300-48P"},
		Ports: []infra.Port{
			{IfIndex: 1, Name: "Te1/1/1", Oper: "up", Type: 6, SpeedMbps: 10000, Duplex: "full", PVID: 10, Tagged: []int{20, 30, 40}, Position: &infra.Position{Number: 1}},
			{IfIndex: 14, Name: "Gi1/0/14", Oper: "up", Type: 6, SpeedMbps: 1000, Duplex: "full", PVID: 20, Untagged: []int{20}, Position: &infra.Position{Number: 14}},
		},
		VLANs:           []infra.VLAN{{ID: 1}, {ID: 10, Name: "Management"}, {ID: 20, Name: "Clients"}, {ID: 30, Name: "Guests"}, {ID: 40, Name: "WLAN"}},
		Neighbors:       []infra.Neighbor{nb(1, "Te1/1/1", "fw", "eth3", "fw-fra-01", "router")},
		FDB:             []infra.FDBEntry{{MAC: hostMAC, VLAN: 20, IfIndex: 14, Status: "learned"}},
		PoE:             []infra.PoEBudget{{Group: 1, PowerW: 740, ConsumptionW: 212}},
		PublicCommunity: "closed",
	}
	devs := []infra.Device{fw, core}
	m := infra.Build(devs)
	pfx := netip.MustParsePrefix
	return Input{
		Devices: devs, Map: m, Roles: infra.Roles(devs, m), Self: "fw",
		VLANs: []TVLAN{{Port: "eth3", VID: 20, Device: "eth3.20", Zone: "clients"}, {Port: "eth3", VID: 30, Device: "eth3.30", Zone: "guests"},
			{Port: "eth3", VID: 40, Device: "eth3.40", Zone: "wlan"}},
		Interfaces: []TInterface{{Device: "eth3.20", Networks: []netip.Prefix{pfx("10.20.0.0/24")}, Zone: "clients", VLAN: 20},
			{Device: "eth3.30", Networks: []netip.Prefix{pfx("10.30.0.0/24")}, Zone: "guests", VLAN: 30}},
		Hosts:     []THost{{ID: "h1", Name: "desktop", MAC: hostMAC, Addresses: []netip.Addr{netip.MustParseAddr("10.20.0.87")}}},
		Baselines: []Baseline{{Vendor: "cisco", Models: "C9300-*", MinimumVersion: "17.9.1", EndOfSupport: now.AddDate(3, 0, 0)}},
		WLANs:     []WLAN{{AP: "ap-floor2-01", SSID: "Corp", VLAN: 20}},
		Now:       now,
	}
}

func core(in *Input) *infra.Device { return &in.Devices[1] }

func one(t *testing.T, in Input, check string) Finding {
	t.Helper()
	var got []Finding
	for _, f := range Run(in) {
		if f.Check == check {
			got = append(got, f)
		}
	}
	if len(got) != 1 {
		t.Fatalf("%s: %d findings: %+v", check, len(got), Run(in))
	}
	f := got[0]
	if f.Title == "" || f.Consequence == "" || f.Subject == "" || f.Actions[len(f.Actions)-1].Kind != "intended" {
		t.Errorf("%s: incomplete finding %+v", check, f)
	}
	return f
}

func TestCleanNetworkIsQuiet(t *testing.T) {
	if fs := Run(clean()); len(fs) != 0 {
		t.Errorf("findings on the clean network: %+v", fs)
	}
}

func TestVLANMissingOnTrunk(t *testing.T) {
	in := clean()
	core(&in).Port(1).Tagged = []int{20, 30}
	f := one(t, in, VLANMissingOnTrunk)
	if f.Severity != Error || !strings.Contains(f.Testudo, "eth3.40") || !strings.Contains(f.Other, "20, 30") {
		t.Errorf("both sides: %+v", f)
	}
	if f.Actions[0].Kind != "copy" || f.Actions[0].Command != "interface Te1/1/1\n switchport trunk allowed vlan add 40" {
		t.Errorf("command: %+v", f.Actions[0])
	}
}

func TestVLANOnlyOnSwitch(t *testing.T) {
	in := clean()
	c := core(&in)
	c.VLANs = append(c.VLANs, infra.VLAN{ID: 50, Name: "Lab"})
	c.Ports = append(c.Ports, infra.Port{IfIndex: 11, Name: "Gi1/0/11", Oper: "up", Type: 6, PVID: 50, SpeedMbps: 1000, Duplex: "full", Position: &infra.Position{Number: 11}})
	f := one(t, in, VLANOnlyOnSwitch)
	if f.Severity != Info || !strings.Contains(f.Other, "Gi1/0/11") || f.Actions[0].Href != "#/vlans/new?vid=50" {
		t.Errorf("%+v", f)
	}
}

func TestHostVLANMismatch(t *testing.T) {
	in := clean()
	p := core(&in).Port(14)
	p.PVID, p.Untagged = 30, []int{30}
	core(&in).FDB[0].VLAN = 30
	f := one(t, in, HostVLANMismatch)
	if !strings.Contains(f.Testudo, "clients") || !strings.Contains(f.Other, "VLAN 30") || !strings.Contains(f.Consequence, "guests") {
		t.Errorf("%+v", f)
	}
}

func TestWLANUnreachable(t *testing.T) {
	in := clean()
	in.WLANs = append(in.WLANs, WLAN{AP: "ap-floor2-01", SSID: "Lab-Test", VLAN: 77})
	f := one(t, in, WLANVLANUnreachable)
	if !strings.Contains(f.Title, "Lab-Test") {
		t.Errorf("%+v", f)
	}
}

func TestMACChecks(t *testing.T) {
	in := clean()
	c := core(&in)
	c.FDB = append(c.FDB, infra.FDBEntry{MAC: "b8:27:eb:44:10:c2", VLAN: 20, IfIndex: 14, Status: "learned"})
	if f := one(t, in, SeveralMACs); f.Port != "Gi1/0/14" {
		t.Errorf("%+v", f)
	}
	if f := one(t, in, UnknownMAC); !strings.HasPrefix(f.Title, "1 device") {
		t.Errorf("%+v", f)
	}
	// A phone on a port with a voice VLAN and its computer are two MACs
	// that belong there.
	c.Port(14).VoiceVLAN = 99
	for _, f := range Run(in) {
		if f.Check == SeveralMACs {
			t.Errorf("a phone and its computer: %+v", f)
		}
	}
	in = clean()
	in.Moves = []Move{{Device: "core", MAC: hostMAC, From: "Gi1/0/14", To: "Gi1/0/22", VLAN: 20, At: now.Add(-time.Hour)},
		{Device: "core", MAC: "00:00:00:00:00:09", From: "Gi1/0/1", To: "Gi1/0/2", At: now.Add(-48 * time.Hour)}}
	if f := one(t, in, MACMoved); !strings.Contains(f.Title, "Gi1/0/22") {
		t.Errorf("%+v", f)
	}
}

func TestPortChecks(t *testing.T) {
	in := clean()
	p := core(&in).Port(14)
	p.Duplex, p.SpeedMbps = "half", 100
	if f := one(t, in, HalfDuplex); !strings.Contains(f.Actions[0].Command, "duplex auto") {
		t.Errorf("%+v", f)
	}
	if f := one(t, in, SpeedBelowCapability); !strings.Contains(f.Title, "1 Gbit/s") {
		t.Errorf("%+v", f)
	}
	in = clean()
	in.ErrorRate = map[string]map[int]float64{"core": {14: 0.01}}
	one(t, in, ErrorsRising)
	in.ErrorRate["core"][14] = 0.0005
	for _, f := range Run(in) {
		if f.Check == ErrorsRising {
			t.Error("0.05 % is below the threshold")
		}
	}
}

func TestPoEPublicFirmware(t *testing.T) {
	in := clean()
	core(&in).PoE[0].ConsumptionW = 650
	if f := one(t, in, PoEBudget); !strings.Contains(f.Title, "87 %") {
		t.Errorf("%+v", f)
	}
	in = clean()
	core(&in).PublicCommunity = "open"
	if f := one(t, in, SNMPPublic); f.Severity != Error || f.Actions[0].Command != "no snmp-server community public" {
		t.Errorf("%+v", f)
	}
	in = clean()
	core(&in).System.Descr = "Cisco IOS Software, Version 17.6.3"
	in.Baselines[0].EndOfSupport = now.AddDate(0, -1, 0)
	one(t, in, FirmwareBehind)
	one(t, in, FirmwareEndOfSupport)
}

func TestMarkAsIntended(t *testing.T) {
	in := clean()
	core(&in).PublicCommunity = "open"
	in.Exceptions = []Exception{{Check: SNMPPublic, Subject: "core", Reason: "lab switch"}}
	f := one(t, in, SNMPPublic)
	if f.Intended == nil || f.Intended.Reason != "lab switch" {
		t.Errorf("not marked intended: %+v", f)
	}
	in.Exceptions[0].Until = now.Add(-time.Minute)
	if f := one(t, in, SNMPPublic); f.Intended != nil {
		t.Error("an expired exception still marks it intended")
	}
}

func TestCompareVersions(t *testing.T) {
	for _, c := range []struct {
		a, b string
		want int
	}{{"17.9.4", "17.12.1", -1}, {"17.12.1", "17.9.4", 1}, {"16.11.0014", "16.11.14", 0}, {"15.2(7)E5", "15.2(7)E3", 1}} {
		if got := compareVersions(c.a, c.b); got != c.want {
			t.Errorf("%s vs %s: %d, want %d", c.a, c.b, got, c.want)
		}
	}
}

// The trunk's native VLAN reaches Testudo untagged: no finding. A VLAN the
// trunk carries tagged, without a Testudo interface, is said differently.
func TestVLANOnTheTrunkToTestudo(t *testing.T) {
	in := clean()
	c := core(&in)
	c.VLANs = append(c.VLANs, infra.VLAN{ID: 60, Name: "Cameras"})
	c.Ports = append(c.Ports,
		infra.Port{IfIndex: 2, Name: "Gi1/0/2", Oper: "up", Type: 6, PVID: 10, Duplex: "full", SpeedMbps: 1000, Position: &infra.Position{Number: 2}},
		infra.Port{IfIndex: 3, Name: "Gi1/0/3", Oper: "up", Type: 6, PVID: 60, Duplex: "full", SpeedMbps: 1000, Position: &infra.Position{Number: 3}})
	c.Port(1).Tagged = append(c.Port(1).Tagged, 60)
	f := one(t, in, VLANOnlyOnSwitch)
	if !strings.Contains(f.Title, "VLAN 60") || !strings.Contains(f.Title, "reaches the firewall") || f.Severity != Warn {
		t.Errorf("%+v", f)
	}
}
