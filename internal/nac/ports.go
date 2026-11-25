package nac

import (
	"regexp"
	"sort"
	"strings"
)

// SwitchData is what a RADIUS client's switch reported in its last poll
// (internal/infra): its ports with their access VLAN and the VLANs it
// carries. Zone scopes and the VLAN a role gets on that switch come from
// here (docs/design/nac/adr-nac.md R3a, zone scopes).
type SwitchData struct {
	Ports []SwitchPort
	// Carried are the VLANs the switch has (nil: unknown).
	Carried []int
}

// SwitchPort is one port: the names it goes by (ifName, ifDescr, ifAlias)
// and its access VLAN (the PVID, else its one untagged VLAN; 0: unknown).
type SwitchPort struct {
	Names []string
	VID   int
}

var portKeyRe = regexp.MustCompile(`(\d+(?:[/:.]\d+)*)$`)

// PortKey reduces a port name to what vendors agree on: Gi1/0/13,
// GigabitEthernet1/0/13 and 1/0/13 all end in "1/0/13" (as the console's
// portKey does).
func PortKey(name string) string {
	if m := portKeyRe.FindStringSubmatch(name); m != nil {
		return m[1]
	}
	return strings.ToLower(name)
}

// Find is the port a NAS-Port-Id names: one of its names exactly (case
// aside), else the one port whose name has the same key; nil when none or
// several.
func (sw SwitchData) Find(nasPort string) *SwitchPort {
	if nasPort == "" {
		return nil
	}
	for i := range sw.Ports {
		for _, n := range sw.Ports[i].Names {
			if strings.EqualFold(n, nasPort) {
				return &sw.Ports[i]
			}
		}
	}
	key := PortKey(nasPort)
	var found *SwitchPort
	for i := range sw.Ports {
		for _, n := range sw.Ports[i].Names {
			if PortKey(n) == key {
				if found != nil && found != &sw.Ports[i] {
					return nil // ambiguous: ether5 and sfp5
				}
				found = &sw.Ports[i]
			}
		}
	}
	return found
}

// ZoneHas says whether a zone has the VLAN on this site's nodes.
func (p *Plan) ZoneHas(zoneID string, vid int) bool {
	if vid == 0 {
		return false
	}
	for _, v := range p.ZoneVLANs[zoneID] {
		if v.VID == vid {
			return true
		}
	}
	return false
}

// ZoneOfVID is the zone a VLAN belongs to on this site (the first by id
// when two zones claim it); empty when none.
func (p *Plan) ZoneOfVID(vid int) string {
	ids := make([]string, 0, len(p.ZoneVLANs))
	for id := range p.ZoneVLANs {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		if p.ZoneHas(id, vid) {
			return id
		}
	}
	return ""
}

// PortZone is the zone of the port a request came in on: its access
// VLAN's zone; empty when the port or its VLAN is unknown.
func (p *Plan) PortZone(sw SwitchData, nasPort string) string {
	if port := sw.Find(nasPort); port != nil {
		return p.ZoneOfVID(port.VID)
	}
	return ""
}
