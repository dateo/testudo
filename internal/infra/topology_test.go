package infra

import (
	"reflect"
	"testing"
)

// net3: Testudo (eth2) ── Te1/1/1 core ═LAG(Te1/1/2,Te1/1/3)═ access;
// core Gi1/0/47 ┄ access Gi1/0/48 blocked by spanning tree; core Gi1/0/21
// ── an access point. Host A (wired) is on access Gi1/0/5; host W
// (wireless) behind the access point.
const (
	macA    = "3c:7c:3f:12:9a:01"
	macW    = "f4:39:09:6e:51:7a"
	macSelf = "02:00:00:00:aa:01"
)

func net3() []Device {
	nb := func(ifIndex int, local, chassis, port, name string, caps ...string) Neighbor {
		return Neighbor{Protocol: "lldp", IfIndex: ifIndex, LocalPort: local, ChassisID: chassis, PortID: port, SysName: name, Caps: caps}
	}
	testudo := Device{ID: "testudo", Profile: "local", System: System{Name: "fw1"},
		Ports:     []Port{{IfIndex: 2, Name: "eth2", Oper: "up", Type: 6, MAC: macSelf}},
		Neighbors: []Neighbor{nb(2, "eth2", "00:00:00:00:c0:01", "Te1/1/1", "core", "bridge")}}
	core := Device{ID: "00:00:00:00:c0:01", ChassisID: "00:00:00:00:c0:01", System: System{Name: "core"},
		Ports: []Port{
			{IfIndex: 1, Name: "Te1/1/1", Oper: "up", Type: 6, SpeedMbps: 10000, Tagged: []int{20, 30}, PVID: 10},
			{IfIndex: 2, Name: "Te1/1/2", Oper: "up", Type: 6, SpeedMbps: 10000, Aggregator: 100},
			{IfIndex: 3, Name: "Te1/1/3", Oper: "up", Type: 6, SpeedMbps: 10000, Aggregator: 100},
			{IfIndex: 100, Name: "Po1", Oper: "up", Type: 161, Tagged: []int{20, 30}, Members: []int{2, 3}},
			{IfIndex: 47, Name: "Gi1/0/47", Oper: "up", Type: 6, SpeedMbps: 1000},
			{IfIndex: 21, Name: "Gi1/0/21", Oper: "up", Type: 6, SpeedMbps: 2500, Tagged: []int{20, 99}},
		},
		Neighbors: []Neighbor{
			nb(1, "Te1/1/1", "testudo", "eth2", "fw1", "router"),
			nb(2, "Te1/1/2", "00:00:00:00:a0:01", "Te1/0/1", "access", "bridge"),
			nb(3, "Te1/1/3", "00:00:00:00:a0:01", "Te1/0/2", "access", "bridge"),
			nb(47, "Gi1/0/47", "00:00:00:00:a0:01", "Gi1/0/48", "access", "bridge"),
			nb(21, "Gi1/0/21", "00:00:00:00:ap:01", "eth0", "ap-floor2", "wlan-access-point"),
		},
		FDB: []FDBEntry{
			{MAC: macA, VLAN: 20, IfIndex: 2, Status: "learned"},    // via the LAG
			{MAC: macW, VLAN: 99, IfIndex: 21, Status: "learned"},   // behind the AP
			{MAC: macSelf, VLAN: 20, IfIndex: 1, Status: "learned"}, // Testudo itself
		}}
	access := Device{ID: "00:00:00:00:a0:01", ChassisID: "00:00:00:00:a0:01", System: System{Name: "access"},
		Ports: []Port{
			{IfIndex: 1, Name: "Te1/0/1", Oper: "up", Type: 6, SpeedMbps: 10000, Aggregator: 50},
			{IfIndex: 2, Name: "Te1/0/2", Oper: "up", Type: 6, SpeedMbps: 10000, Aggregator: 50},
			{IfIndex: 50, Name: "Po1", Oper: "up", Type: 161, Tagged: []int{20, 30}, Members: []int{1, 2}},
			{IfIndex: 48, Name: "Gi1/0/48", Oper: "up", Type: 6, SpeedMbps: 1000, STPState: "blocking"},
			{IfIndex: 5, Name: "Gi1/0/5", Oper: "up", Type: 6, SpeedMbps: 1000, PVID: 20, Untagged: []int{20}},
		},
		Neighbors: []Neighbor{
			nb(1, "Te1/0/1", "00:00:00:00:c0:01", "Te1/1/2", "core", "bridge"),
			nb(2, "Te1/0/2", "00:00:00:00:c0:01", "Te1/1/3", "core", "bridge"),
			nb(48, "Gi1/0/48", "00:00:00:00:c0:01", "Gi1/0/47", "core", "bridge"),
		},
		FDB: []FDBEntry{
			{MAC: macA, VLAN: 20, IfIndex: 5, Status: "learned"},
			{MAC: macW, VLAN: 99, IfIndex: 1, Status: "learned"},
			{MAC: macSelf, VLAN: 20, IfIndex: 1, Status: "learned"},
		},
		ARP: []ARPEntry{{IP: "10.20.0.87", MAC: macA}}}
	return []Device{testudo, core, access}
}

func TestRolesAndLinks(t *testing.T) {
	devs := net3()
	m := Build(devs)
	r := Roles(devs, m)
	core, access := r["00:00:00:00:c0:01"], r["00:00:00:00:a0:01"]
	if core[1].Role != RoleUplink || core[2].Role != RoleLAG || core[21].Role != RoleAP || core[21].Neighbour == "" {
		t.Errorf("core roles: %+v", core)
	}
	if access[48].Role != RoleBlocked || access[5].Role != RoleEdge || access[1].Role != RoleLAG {
		t.Errorf("access roles: %+v", access)
	}
	var blocked, lag, tenG int
	for _, l := range m.Links {
		if l.Blocked {
			blocked++
		}
		if l.LAG != "" {
			lag++
		}
		if l.SpeedMbps == 10000 {
			tenG++
		}
	}
	if blocked != 1 || lag != 2 || tenG != 3 {
		t.Errorf("links: blocked %d, lag %d, 10G %d: %+v", blocked, lag, tenG, m.Links)
	}
}

// TestLocate: the wired host is on access Gi1/0/5 (not on the core's LAG
// nor the blocked link), two switch levels from Testudo, and the path
// goes through the LAG, never the blocked link; the wireless one is
// behind the access point; an unknown MAC is not found.
func TestLocate(t *testing.T) {
	devs := net3()
	m := Build(devs)
	r := Roles(devs, m)
	loc, ok := Locate(devs, m, r, macA, "testudo")
	if !ok || loc.Name != "access" || loc.Port != "Gi1/0/5" || loc.VLAN != 20 || loc.Mode != "access" || loc.IP != "10.20.0.87" || loc.BehindAP != "" {
		t.Fatalf("host A: %+v", loc)
	}
	var names, ins, outs []string
	for _, h := range loc.Path {
		names, ins, outs = append(names, h.Name), append(ins, h.In), append(outs, h.Out)
	}
	if !reflect.DeepEqual(names, []string{"access", "core"}) || ins[0] != "Gi1/0/5" || outs[0] == "Gi1/0/48" || outs[1] != "Te1/1/1" || loc.TestudoPort != "eth2" {
		t.Errorf("path: %+v, arrives on %q", loc.Path, loc.TestudoPort)
	}
	w, ok := Locate(devs, m, r, macW, "testudo")
	if !ok || w.Name != "core" || w.Port != "Gi1/0/21" || w.BehindAP == "" {
		t.Errorf("host W: %+v", w)
	}
	if _, ok := Locate(devs, m, r, "00:11:22:33:44:55", "testudo"); ok {
		t.Error("an unknown MAC was found")
	}
	if self, ok := Locate(devs, m, r, macSelf, "testudo"); ok {
		t.Errorf("Testudo's own MAC was placed on %+v", self)
	}
}
