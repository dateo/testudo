package infra

import (
	"context"
	"errors"
	"reflect"
	"sort"
	"strings"
	"testing"
)

// fakeDevice answers walks from a fixed set of variables.
type fakeDevice struct{ vars []Var }

func (f fakeDevice) Walk(_ context.Context, root string) ([]Var, error) {
	var out []Var
	for _, v := range f.vars {
		if strings.HasPrefix(v.OID, root+".") {
			out = append(out, v)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].OID < out[j].OID })
	return out, nil
}

func s(oid, v string) Var         { return Var{OID: oid, Bytes: []byte(v)} }
func b(oid string, v ...byte) Var { return Var{OID: oid, Bytes: v} }
func n(oid string, v uint64) Var  { return Var{OID: oid, Num: v, IsNum: true} }

// swtdo: a three-port VLAN-aware switch. eth1 (ifIndex 2, bridge port 1)
// is the trunk with VLAN 80 and 81 tagged and an LLDP neighbour (tdo1);
// eth2 (ifIndex 3, bridge port 2) an access port of VLAN 80 with a host.
func swtdo() fakeDevice {
	return fakeDevice{vars: []Var{
		s(oidSystem+".1.0", "Linux swtdo 6.8"), {OID: oidSystem + ".2.0", ObjID: "1.3.6.1.4.1.8072.3.2.10"},
		n(oidSystem+".3.0", 123456), s(oidSystem+".5.0", "swtdo"), s(oidSystem+".6.0", "scan-lab"),
		// ifTable / ifXTable
		s(oidIfTable+".2.1", "lo"), s(oidIfTable+".2.2", "eth1"), s(oidIfTable+".2.3", "eth2"),
		n(oidIfTable+".3.2", 6), n(oidIfTable+".3.3", 6),
		b(oidIfTable+".6.2", 0x02, 0, 0, 0, 0, 0x01), b(oidIfTable+".6.3", 0x02, 0, 0, 0, 0, 0x02),
		n(oidIfTable+".7.2", 1), n(oidIfTable+".7.3", 1), n(oidIfTable+".8.2", 1), n(oidIfTable+".8.3", 2),
		s(oidIfXTable+".1.1", "lo"), s(oidIfXTable+".1.2", "eth1"), s(oidIfXTable+".1.3", "eth2"),
		n(oidIfXTable+".15.2", 10000), s(oidIfXTable+".18.2", "uplink to tdo1"),
		// own address, ARP
		n(oidIPAddrTable+".2.10.66.80.4", 4), b(oidIPAddrTable+".3.10.66.80.4", 255, 255, 255, 0),
		b(oidNetToMedia+".2.4.10.66.80.100", 0x52, 0x54, 0, 0xaa, 0, 0x64), n(oidNetToMedia+".4.4.10.66.80.100", 3),
		// bridge ports 1,2 -> ifIndex 2,3; MACs learned per VLAN
		n(oidBasePort+".1", 2), n(oidBasePort+".2", 3),
		n(oidQTpFdb+".2.80.82.84.0.170.0.100", 2), n(oidQTpFdb+".3.80.82.84.0.170.0.100", 3),
		n(oidQTpFdb+".2.80.12.0.112.208.73.0", 1), n(oidQTpFdb+".3.80.12.0.112.208.73.0", 3),
		// VLAN 80: ports 1 and 2, untagged on 2; VLAN 81: port 1
		s(oidQVlanStatic+".1.80", "lan"), b(oidQVlanStatic+".2.80", 0xc0), b(oidQVlanStatic+".4.80", 0x40),
		s(oidQVlanStatic+".1.81", "dmz"), b(oidQVlanStatic+".2.81", 0x80), b(oidQVlanStatic+".4.81", 0x00),
		n(oidQPortVlan+".1", 1), n(oidQPortVlan+".2", 80),
		// LLDP: own chassis, local port 2 = eth1, neighbour tdo1 on it
		n(oidLLDPLocal+".1.0", 4), b(oidLLDPLocal+".2.0", 0x02, 0, 0, 0, 0, 0xff),
		n(oidLLDPLocal+".7.1.2.2", 5), s(oidLLDPLocal+".7.1.3.2", "eth1"),
		n(oidLLDPRem+".4.0.2.1", 4), b(oidLLDPRem+".5.0.2.1", 0x0c, 0, 0x70, 0xd0, 0x49, 0),
		n(oidLLDPRem+".6.0.2.1", 5), s(oidLLDPRem+".7.0.2.1", "ens3"), s(oidLLDPRem+".9.0.2.1", "tdo1"),
		b(oidLLDPRem+".12.0.2.1", 0x28), // bridge? no: router (bit 4) and ... 0x28 = bits 2,4
		n(oidLLDPRemMan+".3.0.2.1.1.4.10.66.1.19", 2),
	}}
}

func TestPollASwitch(t *testing.T) {
	d, err := Poll(context.Background(), swtdo(), "10.66.80.4", "lab")
	if err != nil {
		t.Fatal(err)
	}
	if d.ID != "02:00:00:00:00:ff" || d.System.Name != "swtdo" || d.System.ObjectID != "1.3.6.1.4.1.8072.3.2.10" {
		t.Errorf("identity: %q %+v", d.ID, d.System)
	}
	trunk, access := d.Port(2), d.Port(3)
	if trunk == nil || access == nil {
		t.Fatalf("ports: %+v", d.Ports)
	}
	if trunk.Name != "eth1" || trunk.Alias != "uplink to tdo1" || trunk.SpeedMbps != 10000 || trunk.Oper != "up" || trunk.BridgePort != 1 ||
		trunk.PVID != 1 || !reflect.DeepEqual(trunk.Tagged, []int{80, 81}) || len(trunk.Untagged) != 0 {
		t.Errorf("trunk: %+v", *trunk)
	}
	if access.Oper != "down" || access.PVID != 80 || !reflect.DeepEqual(access.Untagged, []int{80}) || len(access.Tagged) != 0 {
		t.Errorf("access: %+v", *access)
	}
	if len(d.VLANs) != 2 || d.VLANs[0] != (VLAN{ID: 80, Name: "lan"}) {
		t.Errorf("vlans: %+v", d.VLANs)
	}
	if len(d.FDB) != 2 || d.FDB[0] != (FDBEntry{MAC: "0c:00:70:d0:49:00", VLAN: 80, IfIndex: 2, Status: "learned"}) ||
		d.FDB[1].MAC != "52:54:00:aa:00:64" || d.FDB[1].IfIndex != 3 {
		t.Errorf("fdb: %+v", d.FDB)
	}
	if len(d.ARP) != 1 || d.ARP[0] != (ARPEntry{IP: "10.66.80.100", MAC: "52:54:00:aa:00:64", IfIndex: 4}) {
		t.Errorf("arp: %+v", d.ARP)
	}
	if len(d.Addresses) != 1 || d.Addresses[0].Address != "10.66.80.4/24" {
		t.Errorf("addresses: %+v", d.Addresses)
	}
	if len(d.Neighbors) != 1 {
		t.Fatalf("neighbours: %+v", d.Neighbors)
	}
	nb := d.Neighbors[0]
	if nb.IfIndex != 2 || nb.LocalPort != "eth1" || nb.ChassisID != "0c:00:70:d0:49:00" || nb.PortID != "ens3" || nb.SysName != "tdo1" ||
		!reflect.DeepEqual(nb.Management, []string{"10.66.1.19"}) || !reflect.DeepEqual(nb.Caps, []string{"bridge", "router"}) {
		t.Errorf("neighbour: %+v", nb)
	}
	if !strings.Contains(strings.Join(d.Missing, ","), "cdpCacheTable") {
		t.Errorf("missing: %v", d.Missing)
	}
}

type deadDevice struct{}

func (deadDevice) Walk(context.Context, string) ([]Var, error) { return nil, errors.New("timeout") }

func TestPollNoAnswer(t *testing.T) {
	if _, err := Poll(context.Background(), deadDevice{}, "10.66.50.99", "lab"); err == nil {
		t.Fatal("a silent device polled")
	}
}

func TestPortList(t *testing.T) {
	if got := portList([]byte{0xa0, 0x01}); !reflect.DeepEqual(got, []int{1, 3, 16}) {
		t.Errorf("%v", got)
	}
}

// tdo1 as a polled device: its ens3 sees swtdo's eth1 over LLDP.
func tdo1() Device {
	return Device{ID: "0c:00:70:d0:49:00", Address: "10.66.1.19", ChassisID: "0c:00:70:d0:49:00", System: System{Name: "tdo1"},
		Ports:     []Port{{IfIndex: 3, Name: "ens3", MAC: "0c:00:70:d0:49:00", Oper: "up"}},
		Neighbors: []Neighbor{{Protocol: "lldp", IfIndex: 3, LocalPort: "ens3", ChassisID: "02:00:00:00:00:ff", PortID: "eth1", SysName: "swtdo"}}}
}

func TestBuildTheMap(t *testing.T) {
	sw, err := Poll(context.Background(), swtdo(), "10.66.80.4", "lab")
	if err != nil {
		t.Fatal(err)
	}
	m := Build([]Device{sw, tdo1()})
	if len(m.Links) != 1 || !m.Links[0].Both {
		t.Fatalf("links: %+v", m.Links)
	}
	l := m.Links[0]
	ends := map[string]string{l.A: l.APort, l.B: l.BPort}
	if ends["02:00:00:00:00:ff"] != "eth1" || ends["0c:00:70:d0:49:00"] != "ens3" {
		t.Errorf("link ends: %+v", l)
	}
	// The client's MAC is on swtdo's access port; tdo1's MAC is a device,
	// and the trunk (a port with a neighbour) places no host.
	if len(m.Hosts) != 1 || m.Hosts[0] != (Host{MAC: "52:54:00:aa:00:64", IP: "10.66.80.100", Device: "02:00:00:00:00:ff", Port: "eth2", VLAN: 80, Class: "host"}) {
		t.Errorf("hosts: %+v", m.Hosts)
	}
	if len(m.Devices) != 2 || !m.Devices[0].Polled {
		t.Errorf("devices: %+v", m.Devices)
	}
}

// A neighbour nobody polled is still a device of the map, not asked.
// An empty map is empty lists, not nulls, for the console.
func TestAnEmptyMap(t *testing.T) {
	m := Build(nil)
	if m.Devices == nil || m.Links == nil || m.Hosts == nil {
		t.Errorf("%+v", m)
	}
}

func TestAnUnpolledNeighbour(t *testing.T) {
	d := tdo1()
	m := Build([]Device{d})
	if len(m.Devices) != 2 || len(m.Links) != 1 {
		t.Fatalf("%+v", m)
	}
	for _, n := range m.Devices {
		if n.Name == "swtdo" && n.Polled {
			t.Error("swtdo counted as polled")
		}
	}
}

func TestDiffTwoPolls(t *testing.T) {
	prev, _ := Poll(context.Background(), swtdo(), "10.66.80.4", "lab")
	cur, _ := Poll(context.Background(), swtdo(), "10.66.80.4", "lab")
	if c := Diff(prev, cur); len(c) != 0 {
		t.Fatalf("no change, yet: %+v", c)
	}
	// The trunk goes down and loses its neighbour; the access port joins
	// VLAN 81 tagged; the client's MAC moves to the trunk.
	cur.Port(2).Oper = "down"
	cur.Neighbors = nil
	cur.Port(3).Tagged = []int{81}
	cur.FDB[1].IfIndex = 2
	got := map[string]string{}
	for _, c := range Diff(prev, cur) {
		got[c.Detail] = c.Severity
	}
	want := map[string]string{
		"eth1 went down (was up)":                   "warning",
		"eth1: neighbour tdo1 ens3 gone":            "warning",
		"eth2: VLAN 81 tagged added":                "info",
		"52:54:00:aa:00:64 moved from eth2 to eth1": "info",
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("changes:\n got %v\nwant %v", got, want)
	}
}

// RouterOS names its chassis by text; others by the MAC's bytes: one device.
func TestAMACAsTextIsTheSameDevice(t *testing.T) {
	if got := ident([]byte("0C:00:37:31:35:00"), 7); got != "0c:00:37:31:35:00" {
		t.Errorf("text MAC: %q", got)
	}
	if got := ident([]byte{0x0c, 0, 0x37, 0x31, 0x35, 0}, 4); got != "0c:00:37:31:35:00" {
		t.Errorf("byte MAC: %q", got)
	}
	if got := ident([]byte("swmgt"), 7); got != "swmgt" {
		t.Errorf("a name: %q", got)
	}
}

func TestClassify(t *testing.T) {
	for _, c := range []struct {
		descr, oid string
		caps       []string
		ports      int
		want       string
	}{
		{"Cisco IOS Software, C2960X Software", "1.3.6.1.4.1.9.1.1208", nil, 52, "switch"},
		{"Cisco Adaptive Security Appliance Version 9.16", "1.3.6.1.4.1.9.1.2313", nil, 8, "firewall"},
		{"FortiGate-100E v7.2.5", "1.3.6.1.4.1.12356.101.1.1", nil, 20, "firewall"},
		{"", "1.3.6.1.4.1.25461.2.3.40", nil, 0, "firewall"},
		{"BIG-IP i4800", "1.3.6.1.4.1.3375.2.1.3.4.43", nil, 0, "load-balancer"},
		{"Cisco Controller", "1.3.6.1.4.1.14179.1.1.4.3", nil, 0, "other"},
		{"Cisco AireOS Wireless LAN Controller", "1.3.6.1.4.1.9.1.2170", nil, 0, "wireless-controller"},
		{"RouterOS CHR", "1.3.6.1.4.1.14988.1", []string{"bridge", "router"}, 4, "router"},
		{"Linux swmgt 6.8.0", "1.3.6.1.4.1.8072.3.2.10", []string{"bridge"}, 12, "switch"},
		{"Linux gw 6.8.0", "1.3.6.1.4.1.8072.3.2.10", []string{"bridge", "router"}, 12, "router"},
		{"Testudo", "", nil, 4, "firewall"},
		{"", "", []string{"wlan-ap"}, 1, "access-point"},
		{"", "", nil, 1, "other"},
	} {
		if got := Classify(c.descr, c.oid, c.caps, c.ports); got != c.want {
			t.Errorf("%q %s %v: %s, want %s", c.descr, c.oid, c.caps, got, c.want)
		}
	}
}

// An operator's classification wins, by any key of the device or host.
func TestOverrides(t *testing.T) {
	sw, _ := Poll(context.Background(), swtdo(), "10.66.80.4", "lab")
	m := BuildWith([]Device{sw, tdo1()}, []Override{
		{Match: "10.66.80.4", Class: "switch", Name: "Testudo's access switch"},
		{Match: "0C:00:70:D0:49:00", Class: "firewall"},
		{Match: "52:54:00:aa:00:64", Class: "printer", Name: "office printer"},
	})
	got := map[string]Node{}
	for _, n := range m.Devices {
		got[n.ID] = n
	}
	if n := got["02:00:00:00:00:ff"]; n.Class != "switch" || !n.ClassSet || n.Name != "Testudo's access switch" {
		t.Errorf("swtdo: %+v", n)
	}
	if n := got["0c:00:70:d0:49:00"]; n.Class != "firewall" || !n.ClassSet {
		t.Errorf("tdo1: %+v", n)
	}
	if len(m.Hosts) != 1 || m.Hosts[0].Class != "printer" || m.Hosts[0].Name != "office printer" {
		t.Errorf("host: %+v", m.Hosts)
	}
}
