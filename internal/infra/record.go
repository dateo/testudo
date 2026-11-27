package infra

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// What a recording walks (N1, N4 of docs/development/design-system/network-devices/
// adr-network-devices.md): every standard subtree the poller reads or will
// read, whole, so a recording made today serves the parsers to come;
// then what a vendor keeps in its own MIBs. Vendor OIDs are named here by
// module and object; the modules themselves are not shipped
// (mibs/README.md).
var recordRoots = []struct{ name, root string }{
	{"system", "1.3.6.1.2.1.1"},
	{"ifTable", "1.3.6.1.2.1.2.2"},
	{"ifXTable", "1.3.6.1.2.1.31.1.1"},
	{"ifStackTable", "1.3.6.1.2.1.31.1.2"},
	{"ipAddrTable", "1.3.6.1.2.1.4.20"},
	{"ipNetToMediaTable", "1.3.6.1.2.1.4.22"},
	{"ipAddressTable", "1.3.6.1.2.1.4.34"},
	{"ipNetToPhysicalTable", "1.3.6.1.2.1.4.35"},
	{"dot3StatsTable", "1.3.6.1.2.1.10.7.2"},
	{"entPhysicalTable", "1.3.6.1.2.1.47.1.1.1"},
	{"entAliasMappingTable", "1.3.6.1.2.1.47.1.3.2"},
	{"dot1dBase", "1.3.6.1.2.1.17.1"},
	{"dot1dStp", "1.3.6.1.2.1.17.2"},
	{"dot1dTp", "1.3.6.1.2.1.17.4"},
	{"qBridgeMIB", "1.3.6.1.2.1.17.7"},
	{"pethObjects", "1.3.6.1.2.1.105.1"},
	{"lagMIBObjects", "1.2.840.10006.300.43.1"},
	{"lldpObjects", "1.0.8802.1.1.2.1"},
}

// Per enterprise (the sysObjectID's arc after 1.3.6.1.4.1).
var recordVendor = map[string][]struct{ name, root string }{
	"9": { // Cisco
		{"cdpCacheTable", "1.3.6.1.4.1.9.9.23.1.2.1"},          // CISCO-CDP-MIB
		{"vtpVlanTable", "1.3.6.1.4.1.9.9.46.1.3.1"},           // CISCO-VTP-MIB
		{"vlanTrunkPortTable", "1.3.6.1.4.1.9.9.46.1.6.1"},     // CISCO-VTP-MIB
		{"vmMembershipTable", "1.3.6.1.4.1.9.9.68.1.2.2"},      // CISCO-VLAN-MEMBERSHIP-MIB
		{"vmVoiceVlanTable", "1.3.6.1.4.1.9.9.68.1.5.1"},       // CISCO-VLAN-MEMBERSHIP-MIB
		{"stpxFastStart", "1.3.6.1.4.1.9.9.82.1.9"},            // CISCO-STP-EXTENSIONS-MIB
		{"stpxRSTPPortRoleTable", "1.3.6.1.4.1.9.9.82.1.12.2"}, // CISCO-STP-EXTENSIONS-MIB
		{"cpeExtPsePortTable", "1.3.6.1.4.1.9.9.402.1.2"},      // CISCO-POWER-ETHERNET-EXT-MIB
		{"cswSwitchInfoTable", "1.3.6.1.4.1.9.9.500.1.2.1"},    // CISCO-STACKWISE-MIB
	},
	"47196": { // Aruba (AOS-CX)
		{"arubaWiredPoePethPsePortTable", "1.3.6.1.4.1.47196.4.1.1.3.8.1.1"}, // ARUBAWIRED-POE-MIB
	},
}

// Cisco keeps BRIDGE-MIB per VLAN: in the SNMPv3 context vlan-<id>, or
// with the community <community>@<id>. These are walked once per VLAN.
var recordPerVLAN = []struct{ name, root string }{
	{"dot1dBase", "1.3.6.1.2.1.17.1"},
	{"dot1dStp", "1.3.6.1.2.1.17.2"},
	{"dot1dTp", "1.3.6.1.2.1.17.4"},
}

// VLANProfile is a profile that reads one VLAN's bridge tables on Cisco.
func VLANProfile(p Profile, vlan int) Profile {
	if p.Version == "v2c" {
		p.Community += "@" + strconv.Itoa(vlan)
	} else {
		p.Context = "vlan-" + strconv.Itoa(vlan)
	}
	return p
}

// Record walks a device for a fixture. dial opens a session for a VLAN
// context (0: the default context); progress is told each table.
func Record(ctx context.Context, dial func(vlan int) (Walker, error), extra []string, progress func(string)) (*Recording, error) {
	if progress == nil {
		progress = func(string) {}
	}
	w, err := dial(0)
	if err != nil {
		return nil, err
	}
	rec := &Recording{Contexts: map[string][]Var{}}
	walk := func(w Walker, name, root, ctxName string) error {
		progress(name)
		vs, err := w.Walk(ctx, root)
		if err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			rec.Set("missing", strings.TrimPrefix(rec.Get("missing")+" "+name, " "))
			return nil
		}
		if len(vs) == 0 {
			rec.Set("missing", strings.TrimPrefix(rec.Get("missing")+" "+name, " "))
		}
		rec.Contexts[ctxName] = append(rec.Contexts[ctxName], vs...)
		return nil
	}
	for _, t := range recordRoots {
		if err := walk(w, t.name, t.root, ""); err != nil {
			return nil, err
		}
	}
	if len(rec.Contexts[""]) == 0 {
		return nil, ErrNoAnswer
	}
	sys := parseSystem(rec.Contexts[""])
	ent := enterprise(sys.ObjectID)
	for _, t := range recordVendor[ent] {
		if err := walk(w, t.name, t.root, ""); err != nil {
			return nil, err
		}
	}
	for i, root := range extra {
		if err := walk(w, "extra "+strconv.Itoa(i+1), strings.TrimPrefix(root, "."), ""); err != nil {
			return nil, err
		}
	}
	rec.Header = append([][2]string{
		{"device", sys.Name},
		{"object-id", sys.ObjectID},
		{"description", firstLine(sys.Descr)},
		{"recorded", time.Now().UTC().Format("2006-01-02")},
		{"source", "recorded from the device with testudo infra record"},
	}, rec.Header...)
	if ent == "9" {
		for _, vlan := range ciscoVLANs(rec.Contexts[""]) {
			vw, err := dial(vlan)
			if err != nil {
				continue
			}
			name := "vlan-" + strconv.Itoa(vlan)
			for _, t := range recordPerVLAN {
				if err := walk(vw, name+" "+t.name, t.root, name); err != nil {
					return nil, err
				}
			}
			if c, ok := vw.(interface{ Close() error }); ok {
				c.Close()
			}
		}
	}
	return rec, nil
}

// enterprise is the arc after 1.3.6.1.4.1 of a sysObjectID.
func enterprise(objectID string) string {
	rest, ok := strings.CutPrefix(strings.TrimPrefix(objectID, "."), "1.3.6.1.4.1.")
	if !ok {
		return ""
	}
	ent, _, _ := strings.Cut(rest, ".")
	return ent
}

// ciscoVLANs are the operational VLANs of CISCO-VTP-MIB's vtpVlanTable
// (vtpVlanState 1), without the reserved 1002 to 1005.
func ciscoVLANs(vars []Var) []int {
	const state = "1.3.6.1.4.1.9.9.46.1.3.1.1.2."
	var out []int
	for _, v := range vars {
		rest, ok := strings.CutPrefix(v.OID, state)
		if !ok || !v.IsNum || v.Num != 1 {
			continue
		}
		// Index: managementDomainIndex.vtpVlanIndex.
		_, id, _ := strings.Cut(rest, ".")
		n, err := strconv.Atoi(id)
		if err == nil && n > 0 && n < 4095 && (n < 1002 || n > 1005) {
			out = append(out, n)
		}
	}
	return out
}

// RecordTables lists what a recording walks, for the command's help.
func RecordTables() string {
	var b strings.Builder
	for _, t := range recordRoots {
		fmt.Fprintf(&b, "  %-22s %s\n", t.name, t.root)
	}
	return b.String()
}
