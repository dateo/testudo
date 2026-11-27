package infra

import (
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// What the poller reads beyond ADR 0018 (N4 of docs/development/design-system/network-devices/
// adr-network-devices.md): traffic and error counters, duplex, spanning
// tree, PoE, link aggregation and where each port sits on the device.
// Every column is checked against its MIB in mib_test.go.

const (
	oidDot3Stats = "1.3.6.1.2.1.10.7.2.1"         // EtherLike-MIB dot3StatsEntry
	oidStp       = "1.3.6.1.2.1.17.2"             // BRIDGE-MIB dot1dStp, RSTP-MIB dot1dStpExtPortTable
	oidStpPort   = "1.3.6.1.2.1.17.2.15.1"        // dot1dStpPortEntry
	oidStpExt    = "1.3.6.1.2.1.17.2.19.1"        // dot1dStpExtPortEntry
	oidPethPort  = "1.3.6.1.2.1.105.1.1.1"        // pethPsePortEntry
	oidPethMain  = "1.3.6.1.2.1.105.1.3.1.1"      // pethMainPseEntry
	oidLagPort   = "1.2.840.10006.300.43.1.2.1.1" // dot3adAggPortEntry
	oidIfStack   = "1.3.6.1.2.1.31.1.2.1"         // ifStackEntry
	oidEntAlias  = "1.3.6.1.2.1.47.1.3.2.1"       // entAliasMappingEntry
)

// STP is the bridge's spanning tree (BRIDGE-MIB dot1dStp).
type STP struct {
	Priority       int    `json:"priority"`
	DesignatedRoot string `json:"designated_root,omitempty"` // priority.MAC of the root
	RootPort       int    `json:"root_port,omitempty"`       // ifIndex; 0 when this bridge is the root
	RootCost       int    `json:"root_cost,omitempty"`
	IsRoot         bool   `json:"is_root,omitempty"`
}

// PoEBudget is one power source (POWER-ETHERNET-MIB pethMainPseTable),
// usually one per stack member.
type PoEBudget struct {
	Group        int    `json:"group"`
	PowerW       int    `json:"power_w"`
	ConsumptionW int    `json:"consumption_w"`
	Status       string `json:"status,omitempty"` // on, off, faulty
	ThresholdPct int    `json:"threshold_pct,omitempty"`
}

// PoEPort is a port's power (pethPsePortTable; the power drawn comes from
// a vendor adapter where the device reports it).
type PoEPort struct {
	Enabled bool   `json:"enabled"`
	Status  string `json:"status,omitempty"` // disabled, searching, delivering, fault, test, other-fault
	Class   int    `json:"class,omitempty"`  // 0 to 4 (and up to 8 where reported)
	PowerMW int    `json:"power_mw,omitempty"`
}

// Position is where a port sits on the device, for the front panel.
type Position struct {
	Member int `json:"member,omitempty"` // stack member (1 on a single switch)
	Slot   int `json:"slot,omitempty"`   // module or sub-slot
	Number int `json:"number"`
	// From: entity (ENTITY-MIB), name (read from the port name) or index
	// (only the ifIndex order is known).
	From string `json:"from"`
}

// StackMember is a chassis of a stack (ENTITY-MIB chassis rows).
type StackMember struct {
	Number int    `json:"number"`
	Name   string `json:"name,omitempty"`
	Model  string `json:"model,omitempty"`
	Serial string `json:"serial,omitempty"`
	Role   string `json:"role,omitempty"` // from a vendor adapter: active, standby, member
}

var stpStates = map[uint64]string{1: "disabled", 2: "blocking", 3: "listening", 4: "learning", 5: "forwarding", 6: "broken"}
var pethStates = map[uint64]string{1: "disabled", 2: "searching", 3: "delivering", 4: "fault", 5: "test", 6: "other-fault"}

// parseCounters reads 64-bit traffic counters (falling back to 32 bit),
// errors and discards from IF-MIB, duplex and FCS errors from
// EtherLike-MIB.
func parseCounters(d *Device, ifTable, ifX, dot3 []Var) {
	t, x, e := rows(ifTable, oidIfTable), rows(ifX, oidIfXTable), rows(dot3, oidDot3Stats)
	num := func(m map[int]map[string]Var, col int, idx string) (uint64, bool) {
		v, ok := m[col][idx]
		return v.Num, ok && v.IsNum
	}
	duplex := map[uint64]string{1: "unknown", 2: "half", 3: "full"}
	for i := range d.Ports {
		p := &d.Ports[i]
		idx := strconv.Itoa(p.IfIndex)
		if n, ok := num(x, 6, idx); ok {
			p.InOctets = n
		} else if n, ok := num(t, 10, idx); ok {
			p.InOctets = n
		}
		if n, ok := num(x, 10, idx); ok {
			p.OutOctets = n
		} else if n, ok := num(t, 16, idx); ok {
			p.OutOctets = n
		}
		for _, col := range []int{7, 8, 9} { // ifHCIn{Ucast,Multicast,Broadcast}Pkts
			n, _ := num(x, col, idx)
			p.InPackets += n
		}
		for _, col := range []int{11, 12, 13} { // ifHCOut{Ucast,Multicast,Broadcast}Pkts
			n, _ := num(x, col, idx)
			p.OutPackets += n
		}
		p.InDiscards, _ = num(t, 13, idx)
		p.InErrors, _ = num(t, 14, idx)
		p.OutDiscards, _ = num(t, 19, idx)
		p.OutErrors, _ = num(t, 20, idx)
		p.FCSErrors, _ = num(e, 3, idx)
		if n, ok := num(e, 19, idx); ok {
			p.Duplex = duplex[n]
		}
	}
}

// parseSTP reads the bridge's spanning tree and each port's state and
// edge flag (ports are by bridge port number, mapped to ifIndex).
func parseSTP(d *Device, vars []Var, bridge map[int]int) {
	if len(vars) == 0 {
		return
	}
	var s STP
	scalar := func(n string) (Var, bool) {
		for _, v := range vars {
			if v.OID == oidStp+"."+n+".0" {
				return v, true
			}
		}
		return Var{}, false
	}
	if v, ok := scalar("2"); ok {
		s.Priority = int(v.Num)
	}
	if v, ok := scalar("5"); ok && len(v.Bytes) == 8 {
		s.DesignatedRoot = strconv.Itoa(int(v.Bytes[0])<<8|int(v.Bytes[1])) + "." + mac(v.Bytes[2:])
	}
	if v, ok := scalar("6"); ok {
		s.RootCost = int(v.Num)
	}
	if v, ok := scalar("7"); ok {
		s.RootPort = bridge[int(v.Num)]
		s.IsRoot = v.Num == 0
	}
	d.STP = &s
	port, ext := rows(vars, oidStpPort), rows(vars, oidStpExt)
	for idx, v := range port[3] {
		bp, err := strconv.Atoi(idx)
		if err != nil {
			continue
		}
		if p := d.Port(bridge[bp]); p != nil {
			p.STPState = stpStates[v.Num]
		}
	}
	for idx, v := range ext[3] {
		bp, err := strconv.Atoi(idx)
		if err != nil {
			continue
		}
		if p := d.Port(bridge[bp]); p != nil && v.IsNum {
			p.STPEdge = v.Num == 1 // TruthValue: 1 true, 2 false
		}
	}
}

// parsePoE reads the power budgets and each power-sourcing port. A PSE
// port is named group.port; which interface it is comes from the
// position (member = group, number = port), as the MIB leaves it to the
// vendor; a vendor adapter may map it better.
func parsePoE(d *Device, mainVars, portVars []Var) {
	m := rows(mainVars, oidPethMain)
	for idx, v := range m[2] {
		g, _ := strconv.Atoi(idx)
		b := PoEBudget{Group: g, PowerW: int(v.Num), ConsumptionW: int(m[4][idx].Num), ThresholdPct: int(m[5][idx].Num)}
		b.Status = map[uint64]string{1: "on", 2: "off", 3: "faulty"}[m[3][idx].Num]
		d.PoE = append(d.PoE, b)
	}
	sort.Slice(d.PoE, func(i, j int) bool { return d.PoE[i].Group < d.PoE[j].Group })
	p := rows(portVars, oidPethPort)
	for idx, v := range p[3] {
		ix := index(idx)
		if len(ix) != 2 {
			continue
		}
		port := d.portAt(ix[0], ix[1])
		if port == nil {
			continue
		}
		pp := &PoEPort{Enabled: v.Num == 1, Status: pethStates[p[6][idx].Num]}
		if c, ok := p[10][idx]; ok && c.Num > 0 {
			pp.Class = int(c.Num) - 1 // class0(1) … class4(5)
		}
		port.PoE = pp
	}
}

// portAt is the port at a PSE group (stack member) and port number.
func (d *Device) portAt(group, number int) *Port {
	var only *Port
	for i := range d.Ports {
		p := &d.Ports[i]
		if p.Position == nil || p.Position.Number != number {
			continue
		}
		if p.Position.Member == group || (group == 1 && p.Position.Member == 0) {
			return p
		}
		if only == nil {
			only = p
		}
	}
	return only
}

// parseLAG reads the aggregator each port is attached to (IEEE8023-LAG-
// MIB), else what ifStackTable says (an aggregate stacked on its members).
func parseLAG(d *Device, lag, stack []Var) {
	l := rows(lag, oidLagPort)
	for idx, v := range l[13] {
		n, err := strconv.Atoi(idx)
		if err != nil || v.Num == 0 || int(v.Num) == n {
			continue
		}
		if p := d.Port(n); p != nil {
			p.Aggregator = int(v.Num)
		}
	}
	if len(l[13]) == 0 {
		// ifStackStatus.<higher>.<lower>: a LAG interface (ifType 161) above.
		for _, v := range stack {
			ix := index(strings.TrimPrefix(v.OID, oidIfStack+".3."))
			if len(ix) != 2 || ix[0] == 0 || ix[1] == 0 {
				continue
			}
			if hi, lo := d.Port(ix[0]), d.Port(ix[1]); hi != nil && lo != nil && hi.Type == 161 {
				lo.Aggregator = hi.IfIndex
			}
		}
	}
	for i := range d.Ports {
		if a := d.Ports[i].Aggregator; a != 0 {
			if agg := d.Port(a); agg != nil {
				agg.Members = append(agg.Members, d.Ports[i].IfIndex)
			}
		}
	}
	for i := range d.Ports {
		sort.Ints(d.Ports[i].Members)
	}
}

// Port names that say where the port is: "GigabitEthernet1/0/14",
// "Gi1/0/14", "1/1/14" (AOS-CX), "ethernet1/1", "Port 14", "14".
var rePortPos = regexp.MustCompile(`(?i)^[a-z -]*?(\d+)(?:/(\d+))?(?:/(\d+))?$`)

// parsePositions places every physical port: from ENTITY-MIB (a port
// entity's position in its module, the module's in its chassis, the
// chassis' in the stack) where the device maps entities to interfaces,
// else from the port name, else by ifIndex order.
func parsePositions(d *Device, entVars, aliasVars []Var) {
	ent := rows(entVars, oidEntPhysical)
	byIf := map[int]string{} // ifIndex -> entPhysicalIndex
	for _, v := range aliasVars {
		rest, ok := strings.CutPrefix(v.OID, oidEntAlias+".2.")
		if !ok {
			continue
		}
		phys, _, _ := strings.Cut(rest, ".")
		if ifi, ok := strings.CutPrefix(v.ObjID, "1.3.6.1.2.1.2.2.1.1."); ok {
			if n, err := strconv.Atoi(ifi); err == nil {
				byIf[n] = phys
			}
		}
	}
	class := func(id string) uint64 { return ent[5][id].Num }
	parent := func(id string) string { return strconv.FormatUint(ent[4][id].Num, 10) }
	relpos := func(id string) int { return int(ent[6][id].Num) }
	for i := range d.Ports {
		p := &d.Ports[i]
		if !physicalType(p.Type) {
			continue
		}
		if phys, ok := byIf[p.IfIndex]; ok && class(phys) == 10 {
			pos := Position{Number: relpos(phys), From: "entity", Member: 1}
			// Up the containment: a module (9) gives the slot, a chassis (3)
			// in a stack (11) the member.
			for id, hops := parent(phys), 0; id != "0" && hops < 8; id, hops = parent(id), hops+1 {
				switch class(id) {
				case 9:
					if pos.Slot == 0 {
						pos.Slot = relpos(id)
					}
				case 3:
					if class(parent(id)) == 11 {
						pos.Member = relpos(id)
					}
				}
			}
			if pos.Number > 0 {
				p.Position = &pos
				continue
			}
		}
		if m := rePortPos.FindStringSubmatch(p.Name); m != nil {
			nums := []int{}
			for _, s := range m[1:] {
				if s != "" {
					n, _ := strconv.Atoi(s)
					nums = append(nums, n)
				}
			}
			pos := Position{From: "name", Member: 1}
			switch len(nums) {
			case 1:
				pos.Number = nums[0]
			case 2:
				pos.Member, pos.Number = nums[0], nums[1]
			case 3:
				pos.Member, pos.Slot, pos.Number = nums[0], nums[1], nums[2]
			}
			if pos.Number > 0 {
				p.Position = &pos
				continue
			}
		}
	}
	// What neither placed goes after the rest, in ifIndex order.
	n := 0
	for i := range d.Ports {
		if pp := d.Ports[i].Position; pp != nil && pp.Number > n {
			n = pp.Number
		}
	}
	for i := range d.Ports {
		p := &d.Ports[i]
		if p.Position == nil && physicalType(p.Type) {
			n++
			p.Position = &Position{Member: 1, Number: n, From: "index"}
		}
	}
}

// physicalType is an IANAifType of a port on the front: Ethernet
// (6, 62, 69, 117), and types devices use for SFP and copper alike.
func physicalType(t int) bool {
	switch t {
	case 6, 62, 69, 117, 7, 26:
		return true
	}
	return false
}

// parseStack lists the chassis rows of a stack (more than one chassis).
func parseStack(d *Device, entVars []Var) {
	ent := rows(entVars, oidEntPhysical)
	var members []StackMember
	for id, v := range ent[5] {
		if v.Num != 3 {
			continue
		}
		parent := strconv.FormatUint(ent[4][id].Num, 10)
		if ent[5][parent].Num != 11 {
			continue
		}
		members = append(members, StackMember{Number: int(ent[6][id].Num), Name: text(ent[7][id]),
			Model: text(ent[13][id]), Serial: text(ent[11][id])})
	}
	sort.Slice(members, func(i, j int) bool { return members[i].Number < members[j].Number })
	if len(members) > 1 {
		d.Stack = members
	}
}
