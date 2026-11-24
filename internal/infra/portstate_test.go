package infra

import (
	"context"
	"reflect"
	"testing"
)

// stack2: a two-member stack written from the MIBs (not recorded):
// member 1 port 1 (Gi1/0/1, ifIndex 101) and member 2 port 1 (Gi2/0/1,
// ifIndex 201), placed by ENTITY-MIB; Te1/1/1 (ifIndex 111) placed by its
// name only; Po1 (ifIndex 500, ifType 161) aggregates 111 and 211.
func stack2() fakeDevice {
	ent := func(id string, class uint64, parent, rel uint64, name string) []Var {
		return []Var{n(oidEntPhysical+".5."+id, class), n(oidEntPhysical+".4."+id, parent), n(oidEntPhysical+".6."+id, rel), s(oidEntPhysical+".7."+id, name)}
	}
	alias := func(phys string, ifIndex string) Var {
		return Var{OID: oidEntAlias + ".2." + phys + ".0", ObjID: "1.3.6.1.2.1.2.2.1.1." + ifIndex, Tag: 6}
	}
	vars := []Var{
		s(oidSystem+".5.0", "stack2"),
		s(oidIfTable+".2.101", "GigabitEthernet1/0/1"), n(oidIfTable+".3.101", 6),
		s(oidIfTable+".2.201", "GigabitEthernet2/0/1"), n(oidIfTable+".3.201", 6),
		s(oidIfTable+".2.111", "TenGigabitEthernet1/1/1"), n(oidIfTable+".3.111", 6),
		s(oidIfTable+".2.211", "TenGigabitEthernet2/1/1"), n(oidIfTable+".3.211", 6),
		s(oidIfTable+".2.500", "Port-channel1"), n(oidIfTable+".3.500", 161),
		s(oidIfXTable+".1.101", "Gi1/0/1"), s(oidIfXTable+".1.201", "Gi2/0/1"), s(oidIfXTable+".1.111", "Te1/1/1"),
		s(oidIfXTable+".1.211", "Te2/1/1"), s(oidIfXTable+".1.500", "Po1"),
		// counters: 64-bit on 101, only 32-bit on 201; errors on 201
		{OID: oidIfXTable + ".6.101", Num: 5_000_000_000, IsNum: true, Tag: 70}, {OID: oidIfXTable + ".10.101", Num: 7_000_000_000, IsNum: true, Tag: 70},
		{OID: oidIfTable + ".10.201", Num: 1234, IsNum: true, Tag: 65}, {OID: oidIfTable + ".14.201", Num: 17, IsNum: true, Tag: 65},
		{OID: oidIfTable + ".20.201", Num: 2, IsNum: true, Tag: 65},
		// duplex: 101 full, 201 half; FCS errors on 201
		n(oidDot3Stats+".19.101", 3), n(oidDot3Stats+".19.201", 2), {OID: oidDot3Stats + ".3.201", Num: 9, IsNum: true, Tag: 65},
		// bridge ports 1..4 -> 101, 201, 111, 211
		n(oidBasePort+".1", 101), n(oidBasePort+".2", 201), n(oidBasePort+".3", 111), n(oidBasePort+".4", 211),
		// STP: priority 4096, root via bridge port 3; 4 blocking; 1 edge
		n(oidStp+".2.0", 4096), b(oidStp+".5.0", 0x10, 0x00, 0x00, 0x1b, 0x21, 0xaa, 0x02, 0x10), n(oidStp+".6.0", 2), n(oidStp+".7.0", 3),
		n(oidStpPort+".3.1", 5), n(oidStpPort+".3.2", 5), n(oidStpPort+".3.3", 5), n(oidStpPort+".3.4", 2),
		n(oidStpExt+".3.1", 1), n(oidStpExt+".3.2", 2),
		// PoE: group 1 740 W, 212 drawn; group 2 off. Port 1.1 delivering class 4, 2.1 searching.
		n(oidPethMain+".2.1", 740), n(oidPethMain+".3.1", 1), n(oidPethMain+".4.1", 212), n(oidPethMain+".5.1", 80),
		n(oidPethMain+".2.2", 740), n(oidPethMain+".3.2", 2),
		n(oidPethPort+".3.1.1", 1), n(oidPethPort+".6.1.1", 3), n(oidPethPort+".10.1.1", 5),
		n(oidPethPort+".3.2.1", 1), n(oidPethPort+".6.2.1", 2),
		// LAG: 111 and 211 attached to 500
		n(oidLagPort+".13.111", 500), n(oidLagPort+".13.211", 500), n(oidLagPort+".13.101", 0),
		alias("1001", "101"), alias("2001", "201"),
	}
	// stack (1) > chassis 1 (11) rel 1, chassis 2 (12) rel 2 > module (21, 22) > ports
	vars = append(vars, ent("1", 11, 0, 0, "stack")...)
	vars = append(vars, ent("11", 3, 1, 1, "Switch 1")...)
	vars = append(vars, ent("12", 3, 1, 2, "Switch 2")...)
	vars = append(vars, s(oidEntPhysical+".13.11", "C9300-48P"), s(oidEntPhysical+".11.11", "FOC0001"), s(oidEntPhysical+".13.12", "C9300-48P"))
	vars = append(vars, ent("21", 9, 11, 0, "module 1/0")...)
	vars = append(vars, ent("22", 9, 12, 0, "module 2/0")...)
	vars = append(vars, ent("1001", 10, 21, 1, "Gi1/0/1")...)
	vars = append(vars, ent("2001", 10, 22, 1, "Gi2/0/1")...)
	return fakeDevice{vars: vars}
}

func TestPortStateFromTheMIBs(t *testing.T) {
	d, err := Poll(context.Background(), stack2(), "10.0.0.2", "lab")
	if err != nil {
		t.Fatal(err)
	}
	g1, g2, te1, te2, po := d.Port(101), d.Port(201), d.Port(111), d.Port(211), d.Port(500)
	if g1.InOctets != 5_000_000_000 || g1.OutOctets != 7_000_000_000 || g1.Duplex != "full" {
		t.Errorf("Gi1/0/1 counters: %+v", *g1)
	}
	if g2.InOctets != 1234 || g2.InErrors != 17 || g2.OutErrors != 2 || g2.FCSErrors != 9 || g2.Duplex != "half" {
		t.Errorf("Gi2/0/1 counters: %+v", *g2)
	}
	if *g1.Position != (Position{Member: 1, Number: 1, From: "entity"}) || *g2.Position != (Position{Member: 2, Number: 1, From: "entity"}) {
		t.Errorf("entity positions: %+v %+v", *g1.Position, *g2.Position)
	}
	if *te1.Position != (Position{Member: 1, Slot: 1, Number: 1, From: "name"}) {
		t.Errorf("Te1/1/1 position from its name: %+v", *te1.Position)
	}
	if po.Position != nil {
		t.Errorf("a port-channel is not on the front panel: %+v", *po.Position)
	}
	if d.STP == nil || d.STP.Priority != 4096 || d.STP.RootPort != 111 || d.STP.IsRoot || d.STP.DesignatedRoot != "4096.00:1b:21:aa:02:10" {
		t.Errorf("stp: %+v", d.STP)
	}
	if g1.STPState != "forwarding" || !g1.STPEdge || g2.STPEdge || te2.STPState != "blocking" {
		t.Errorf("stp ports: %s %v %v %s", g1.STPState, g1.STPEdge, g2.STPEdge, te2.STPState)
	}
	if len(d.PoE) != 2 || d.PoE[0] != (PoEBudget{Group: 1, PowerW: 740, ConsumptionW: 212, Status: "on", ThresholdPct: 80}) || d.PoE[1].Status != "off" {
		t.Errorf("poe budgets: %+v", d.PoE)
	}
	if g1.PoE == nil || *g1.PoE != (PoEPort{Enabled: true, Status: "delivering", Class: 4}) || g2.PoE == nil || g2.PoE.Status != "searching" {
		t.Errorf("poe ports: %+v %+v", g1.PoE, g2.PoE)
	}
	if te1.Aggregator != 500 || te2.Aggregator != 500 || g1.Aggregator != 0 || !reflect.DeepEqual(po.Members, []int{111, 211}) {
		t.Errorf("lag: %d %d %d %v", te1.Aggregator, te2.Aggregator, g1.Aggregator, po.Members)
	}
	if len(d.Stack) != 2 || d.Stack[0] != (StackMember{Number: 1, Name: "Switch 1", Model: "C9300-48P", Serial: "FOC0001"}) {
		t.Errorf("stack: %+v", d.Stack)
	}
}

// A small switch with no ENTITY-MIB and port names that are numbers.
func TestPositionsFromNamesAndIndex(t *testing.T) {
	d := Device{Ports: []Port{
		{IfIndex: 1, Name: "1", Type: 6}, {IfIndex: 2, Name: "2", Type: 6},
		{IfIndex: 3, Name: "lan", Type: 6}, {IfIndex: 4, Name: "vlan1", Type: 136},
	}}
	parsePositions(&d, nil, nil)
	if d.Ports[0].Position.Number != 1 || d.Ports[1].Position.Number != 2 || d.Ports[0].Position.From != "name" {
		t.Errorf("by name: %+v %+v", d.Ports[0].Position, d.Ports[1].Position)
	}
	if p := d.Ports[2].Position; p == nil || p.Number != 3 || p.From != "index" {
		t.Errorf("by index: %+v", p)
	}
	if d.Ports[3].Position != nil {
		t.Error("a VLAN interface is not on the front panel")
	}
}
