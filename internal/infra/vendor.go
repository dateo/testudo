package infra

import (
	"context"
	"sort"
	"strconv"
	"strings"
)

// Vendor adapters (N4 of docs/design/network-devices/adr-network-devices.md)
// read what a vendor keeps in its own MIBs and fill the device the
// standard tables left empty or wrong. One adapter per vendor, chosen by
// the sysObjectID's enterprise; each is small and tested against fixtures.
// Vendor OIDs are named by module and object here; the modules are not
// shipped (mibs/README.md).
type adapter struct {
	name       string
	enterprise string
	tables     []table
	// extra walks what the standard tables cannot reach (Cisco's per-VLAN
	// contexts) into got, with the address section; vlan opens a session
	// in a VLAN's context.
	extra func(ctx context.Context, got map[string][]Var, vlan func(int) (Walker, error))
	// apply fills the device from the walks; it reads, never asks.
	apply func(d *Device, got map[string][]Var, bridge map[int]int)
}

var adapters = []adapter{ciscoAdapter, arubaCXAdapter}

// adapterNamed is an adapter by name; nil for "generic" or one not known.
func adapterNamed(name string) *adapter {
	for i := range adapters {
		if adapters[i].name == name {
			return &adapters[i]
		}
	}
	return nil
}

func adapterFor(objectID string) *adapter {
	ent := enterprise(objectID)
	for i := range adapters {
		if adapters[i].enterprise == ent {
			return &adapters[i]
		}
	}
	return nil
}

// PollOptions are what a poll may do beyond walking one session.
type PollOptions struct {
	// VLAN opens a session in a VLAN's context (Cisco's per-VLAN bridge
	// tables: SNMPv3 context vlan-<id>, v2c community <community>@<id>).
	VLAN func(vlan int) (Walker, error)
}

// bitmapVLANs reads a VLAN bitmap whose first bit is VLAN base.
func bitmapVLANs(b []byte, base int) []int {
	var out []int
	for i, c := range b {
		for bit := 0; bit < 8; bit++ {
			if c&(0x80>>bit) != 0 {
				out = append(out, base+i*8+bit)
			}
		}
	}
	return out
}

func addVLAN(d *Device, id int, name string) {
	for i := range d.VLANs {
		if d.VLANs[i].ID == id {
			if d.VLANs[i].Name == "" {
				d.VLANs[i].Name = name
			}
			return
		}
	}
	d.VLANs = append(d.VLANs, VLAN{ID: id, Name: name})
	sort.Slice(d.VLANs, func(i, j int) bool { return d.VLANs[i].ID < d.VLANs[j].ID })
}

// ---- Cisco IOS / IOS-XE (enterprise 9)

const (
	oidVtpVlan     = "1.3.6.1.4.1.9.9.46.1.3.1.1"  // CISCO-VTP-MIB vtpVlanEntry (index domain.vlan)
	oidVlanTrunk   = "1.3.6.1.4.1.9.9.46.1.6.1.1"  // CISCO-VTP-MIB vlanTrunkPortEntry (index ifIndex)
	oidVmMember    = "1.3.6.1.4.1.9.9.68.1.2.2.1"  // CISCO-VLAN-MEMBERSHIP-MIB vmMembershipEntry (ifIndex)
	oidVmVoice     = "1.3.6.1.4.1.9.9.68.1.5.1.1"  // CISCO-VLAN-MEMBERSHIP-MIB vmVoiceVlanEntry (ifIndex)
	oidStpxFast    = "1.3.6.1.4.1.9.9.82.1.9.3.1"  // CISCO-STP-EXTENSIONS-MIB stpxFastStartPortEntry (bridge port)
	oidStpxRole    = "1.3.6.1.4.1.9.9.82.1.12.2.1" // CISCO-STP-EXTENSIONS-MIB stpxRSTPPortRoleEntry (instance.bridge port)
	oidCpeExtPort  = "1.3.6.1.4.1.9.9.402.1.2.1"   // CISCO-POWER-ETHERNET-EXT-MIB cpeExtPsePortEntry (group.port)
	oidCswSwitch   = "1.3.6.1.4.1.9.9.500.1.2.1.1" // CISCO-STACKWISE-MIB cswSwitchInfoEntry (entPhysicalIndex)
	oidDot1dTpFdbE = "1.3.6.1.2.1.17.4.3.1"        // BRIDGE-MIB dot1dTpFdbEntry, per VLAN context on Cisco
)

var ciscoAdapter = adapter{
	name: "cisco", enterprise: "9",
	tables: []table{
		{"vtpVlanTable", oidVtpVlan, SectionConfig}, {"vlanTrunkPortTable", oidVlanTrunk, SectionConfig},
		{"vmMembershipTable", oidVmMember, SectionConfig}, {"vmVoiceVlanTable", oidVmVoice, SectionConfig},
		{"stpxFastStartPortTable", oidStpxFast, SectionConfig}, {"stpxRSTPPortRoleTable", oidStpxRole, SectionState},
		{"cpeExtPsePortTable", oidCpeExtPort, SectionState}, {"cswSwitchInfoTable", oidCswSwitch, SectionInventory},
	},
	extra: ciscoVLANWalks,
	apply: ciscoApply,
}

// ciscoActiveVLANs are vtpVlanTable's operational VLANs, without the
// reserved 1002 to 1005.
func ciscoActiveVLANs(got map[string][]Var) []int {
	var out []int
	for idx, st := range rows(got[oidVtpVlan], oidVtpVlan)[2] {
		ix := index(idx)
		if len(ix) == 2 && st.Num == 1 && (ix[1] < 1002 || ix[1] > 1005) {
			out = append(out, ix[1])
		}
	}
	sort.Ints(out)
	return out
}

// vlanKey is where a VLAN context's walk of root is kept in got.
func vlanKey(vlan int, root string) string { return "vlan-" + strconv.Itoa(vlan) + "|" + root }

// ciscoVLANWalks reads the bridge port map and the MACs of each VLAN in
// its own context (only where Q-BRIDGE-MIB gave no MACs).
func ciscoVLANWalks(ctx context.Context, got map[string][]Var, vlan func(int) (Walker, error)) {
	if len(got[oidQTpFdb]) > 0 {
		return
	}
	for k := range got {
		if strings.HasPrefix(k, "vlan-") {
			delete(got, k)
		}
	}
	for _, id := range ciscoActiveVLANs(got) {
		w, err := vlan(id)
		if err != nil {
			continue
		}
		if base, err := w.Walk(ctx, oidBasePort); err == nil {
			got[vlanKey(id, oidBasePort)] = base
		}
		if fdb, err := w.Walk(ctx, oidDot1dTpFdbE); err == nil {
			got[vlanKey(id, oidDot1dTpFdbE)] = fdb
		}
		if c, ok := w.(interface{ Close() error }); ok {
			c.Close()
		}
	}
}

func ciscoApply(d *Device, got map[string][]Var, bridge map[int]int) {
	// VLANs: IOS often has no Q-BRIDGE-MIB; VTP lists the VLANs.
	vtp := rows(got[oidVtpVlan], oidVtpVlan)
	active := ciscoActiveVLANs(got)
	for _, id := range active {
		addVLAN(d, id, text(vtp[4]["1."+strconv.Itoa(id)]))
	}
	// Access ports: vmVlan; trunks: vlanTrunkPortTable (trunking now,
	// native VLAN untagged, the enabled VLANs tagged).
	member, trunk := rows(got[oidVmMember], oidVmMember), rows(got[oidVlanTrunk], oidVlanTrunk)
	for idx, v := range member[2] {
		if p := d.portIdx(idx); p != nil && p.PVID == 0 && v.Num > 0 {
			p.PVID, p.Untagged, p.Tagged = int(v.Num), []int{int(v.Num)}, nil
		}
	}
	for idx, st := range trunk[14] {
		p := d.portIdx(idx)
		if p == nil || st.Num != 1 { // trunking(1)
			continue
		}
		native := int(trunk[5][idx].Num)
		var enabled []int
		for col, base := range map[int]int{4: 0, 17: 1024, 18: 2048, 19: 3072} {
			enabled = append(enabled, bitmapVLANs(trunk[col][idx].Bytes, base)...)
		}
		sort.Ints(enabled)
		p.PVID, p.Untagged, p.Tagged = native, nil, nil
		for _, id := range enabled {
			// Only VLANs that exist; "all" (1-4094) would list every number.
			if id == native || !containsInt(active, id) {
				if id == native {
					p.Untagged = []int{native}
				}
				continue
			}
			p.Tagged = append(p.Tagged, id)
		}
	}
	for idx, v := range rows(got[oidVmVoice], oidVmVoice)[1] {
		if p := d.portIdx(idx); p != nil && v.Num >= 1 && v.Num <= 4094 {
			p.VoiceVLAN = int(v.Num)
		}
	}
	// PortFast and BPDU guard per bridge port; RSTP roles.
	fast := rows(got[oidStpxFast], oidStpxFast)
	for idx, v := range fast[3] {
		bp, _ := strconv.Atoi(idx)
		if p := d.Port(bridge[bp]); p != nil && (v.Num == 1 || v.Num == 3 || v.Num == 5) {
			p.STPEdge = true
		}
	}
	for idx, v := range fast[4] {
		bp, _ := strconv.Atoi(idx)
		if p := d.Port(bridge[bp]); p != nil {
			p.BPDUGuard = map[uint64]string{1: "on", 2: "off"}[v.Num]
		}
	}
	// The role in the lowest instance: 0 (the CIST) under RSTP and MST,
	// the lowest VLAN under per-VLAN spanning tree.
	roles := map[uint64]string{1: "disabled", 2: "root", 3: "designated", 4: "alternate", 5: "backup", 6: "boundary", 7: "master"}
	inst := map[int]int{} // bridge port -> instance its role came from
	for idx, v := range rows(got[oidStpxRole], oidStpxRole)[3] {
		ix := index(idx)
		if len(ix) != 2 {
			continue
		}
		if was, ok := inst[ix[1]]; ok && was <= ix[0] {
			continue
		}
		if p := d.Port(bridge[ix[1]]); p != nil {
			p.STPRole, inst[ix[1]] = roles[v.Num], ix[0]
		}
	}
	// PoE drawn per port (milliwatts).
	for idx, v := range rows(got[oidCpeExtPort], oidCpeExtPort)[9] {
		ix := index(idx)
		if len(ix) != 2 {
			continue
		}
		if p := d.portAt(ix[0], ix[1]); p != nil && p.PoE != nil {
			p.PoE.PowerMW = int(v.Num)
		}
	}
	// Stack roles by switch number.
	csw := rows(got[oidCswSwitch], oidCswSwitch)
	for idx, num := range csw[1] {
		role := map[uint64]string{1: "active", 2: "member", 3: "not a member", 4: "standby"}[csw[3][idx].Num]
		for i := range d.Stack {
			if d.Stack[i].Number == int(num.Num) {
				d.Stack[i].Role = role
			}
		}
	}
	// MACs: BRIDGE-MIB per VLAN context, when Q-BRIDGE gave none.
	if len(d.FDB) == 0 {
		for _, id := range active {
			bp := parseBasePorts(got[vlanKey(id, oidBasePort)])
			for _, e := range parseFDB(got[vlanKey(id, oidDot1dTpFdbE)], nil, bp) {
				e.VLAN = id
				d.FDB = append(d.FDB, e)
			}
		}
	}
}

func containsInt(s []int, v int) bool {
	i := sort.SearchInts(s, v)
	return i < len(s) && s[i] == v
}

// portIdx is the port of an ifIndex given as an index string.
func (d *Device) portIdx(idx string) *Port {
	n, err := strconv.Atoi(strings.TrimSpace(idx))
	if err != nil {
		return nil
	}
	return d.Port(n)
}

// ---- Aruba AOS-CX (enterprise 47196)

const oidArubaPoE = "1.3.6.1.4.1.47196.4.1.1.3.8.1.1.1" // ARUBAWIRED-POE-MIB arubaWiredPoePethPsePortEntry (group.port)

var arubaCXAdapter = adapter{
	name: "aruba-cx", enterprise: "47196",
	tables: []table{{"arubaWiredPoePethPsePortTable", oidArubaPoE, SectionState}},
	apply: func(d *Device, got map[string][]Var, _ map[int]int) {
		// Power drawn per port (arubaWiredPoePethPsePortPowerDrawn, milliwatts).
		for idx, v := range rows(got[oidArubaPoE], oidArubaPoE)[7] {
			ix := index(idx)
			if len(ix) != 2 {
				continue
			}
			if p := d.portAt(ix[0], ix[1]); p != nil && p.PoE != nil {
				p.PoE.PowerMW = int(v.Num)
			}
		}
	},
}
