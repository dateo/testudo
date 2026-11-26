package discovery

import (
	"fmt"
	"slices"
	"sort"
	"strings"
	"time"
)

// Several devices of the inventory that are one machine
// (docs/integration/adr-journeys.md, I2).
//
//   - A merge (a model object, model.DeviceMerge) shows its devices as one,
//     the first device's ID naming it. Each keeps its own evidence, so
//     removing the merge separates them with nothing lost. A field choice
//     makes one device's value win for that field.
//   - A randomised MAC that brings an exact identifier a known device has
//     (its DHCP client ID, its client certificate) is attached to that
//     device when it is first seen, and the device says by what.
//   - Anything weaker is a suggestion, with the evidence behind it.

// Merge is a model.DeviceMerge as the inventory applies it.
type Merge struct {
	ID      string
	Devices []string
	Choices map[string]string
}

// SetMerges replaces the merges the inventory shows.
func (in *Inventory) SetMerges(ms []Merge) {
	in.mu.Lock()
	defer in.mu.Unlock()
	in.merges = map[string]*Merge{}
	for i := range ms {
		m := &ms[i]
		if len(m.Devices) < 2 {
			continue
		}
		for _, id := range m.Devices {
			// A device in two merges stays in the first.
			if _, taken := in.merges[id]; !taken {
				in.merges[id] = m
			}
		}
	}
}

// mergeOf is the merge a device is in, nil if none.
func (in *Inventory) mergeOf(id string) *Merge { return in.merges[in.resolveID(id)] }

// resolveMerged is the device a merge shows: its devices' evidence
// together, each entry naming the device it was said of, with the field
// choices applied.
func (in *Inventory) resolveMerged(m *Merge, now time.Time) (Device, bool) {
	var members []*record
	for _, id := range m.Devices {
		if r := in.devs[in.resolveID(id)]; r != nil {
			members = append(members, r)
		}
	}
	if len(members) == 0 {
		return Device{}, false
	}
	// The merged device is named by its first device the inventory has.
	joined := &record{id: members[0].id, first: members[0].first, last: members[0].last, geo: members[0].geo}
	for _, r := range members {
		for _, e := range r.ev {
			e.Device = r.id
			joined.ev = append(joined.ev, e)
		}
		if r.first.Before(joined.first) {
			joined.first = r.first
		}
		if r.last.After(joined.last) {
			joined.last = r.last
		}
	}
	d := joined.resolve(now)
	// A field choice: that device's own value wins for the field.
	for attr, from := range m.Choices {
		r := in.devs[in.resolveID(from)]
		if r == nil || !slices.Contains(m.Devices, from) {
			continue
		}
		own := r.resolve(now)
		copyAttr(&d, own, attr)
		if p, ok := own.Provenance[attr]; ok {
			d.Provenance[attr] = p
		}
	}
	d.Members = slices.Clone(m.Devices)
	d.MergeID = m.ID
	return d, true
}

// copyAttr copies a single-valued field from src to dst by its attribute.
func copyAttr(dst *Device, src Device, attr string) {
	switch attr {
	case AttrName:
		dst.Hostname = src.Hostname
	case AttrOS:
		dst.OSHint = src.OSHint
	case AttrOSFamily:
		dst.OSFamily = src.OSFamily
	case AttrKind:
		dst.DeviceType = src.DeviceType
	case AttrVendor:
		dst.Vendor = src.Vendor
	case AttrMAC:
		dst.MAC, dst.MACType = src.MAC, src.MACType
	case AttrUser:
		dst.User = src.User
	case AttrSwitch:
		dst.Switch = src.Switch
	case AttrSwitchPort:
		dst.SwitchPort = src.SwitchPort
	case AttrVLAN:
		dst.VLAN = src.VLAN
	case AttrNACRole:
		dst.NACRole = src.NACRole
	}
}

// resolveAny is a device as the inventory shows it: the merge it is in, or
// itself.
func (in *Inventory) resolveAny(id string, now time.Time) (Device, bool) {
	id = in.resolveID(id)
	if m := in.merges[id]; m != nil {
		return in.resolveMerged(m, now)
	}
	r := in.devs[id]
	if r == nil {
		return Device{}, false
	}
	return r.resolve(now), true
}

// attachRotated finds the device a new randomised MAC belongs to by an
// exact identifier it brings: its DHCP client ID or its client
// certificate. The device records the rotation.
func (in *Inventory) attachRotated(d Device, mac string, now time.Time) *record {
	if classifyMAC(mac) != "randomized" || (d.ClientID == "" && d.Certificate == "") {
		return nil
	}
	// A client ID made from the MAC itself ("01" and the MAC) names
	// nothing beyond the MAC.
	if strings.EqualFold(d.ClientID, "01"+strings.ReplaceAll(mac, ":", "")) {
		d.ClientID = ""
	}
	for _, r := range in.devs {
		var by string
		switch {
		case d.ClientID != "" && slices.ContainsFunc(r.current(AttrClientID), func(e Evidence) bool { return e.Value == d.ClientID }):
			by = "DHCP client ID " + d.ClientID
		case d.Certificate != "" && slices.ContainsFunc(r.current(AttrCertificate), func(e Evidence) bool { return e.Value == d.Certificate }):
			by = "client certificate " + d.Certificate
		default:
			continue
		}
		in.byMAC[mac] = r.id
		r.state(AttrAttached, fmt.Sprintf("%s by %s", mac, by), "identity-match", 100, now)
		return r
	}
	return nil
}

// Suggestion is a set of devices that may be one machine, and why.
type Suggestion struct {
	Devices []string `json:"devices"`
	Reasons []string `json:"reasons"`
}

// Suggestions lists devices that may be one machine and are not merged:
//   - the same DHCP client ID or client certificate (they came apart before
//     either was seen, or before a restart);
//   - the same name, DHCP fingerprint and vendor class, one MAC randomised;
//   - the same name and user at the same time on two MACs: wired and Wi-Fi;
//   - the same LLDP chassis behind two records.
func (in *Inventory) Suggestions() []Suggestion {
	in.mu.RLock()
	defer in.mu.RUnlock()
	now := in.now()
	type view struct {
		id string
		d  Device
	}
	var vs []view
	for id, r := range in.devs {
		vs = append(vs, view{id, r.resolve(now)})
	}
	sort.Slice(vs, func(i, j int) bool { return vs[i].id < vs[j].id })
	var out []Suggestion
	for i := range vs {
		for j := i + 1; j < len(vs); j++ {
			a, b := vs[i], vs[j]
			if ma, mb := in.merges[a.id], in.merges[b.id]; ma != nil && ma == mb {
				continue
			}
			if r := sameMachine(a.d, b.d); len(r) > 0 {
				out = append(out, Suggestion{Devices: []string{a.id, b.id}, Reasons: r})
			}
		}
	}
	return out
}

// sameMachine says why two devices may be one machine.
func sameMachine(a, b Device) []string {
	var why []string
	if a.ClientID != "" && a.ClientID == b.ClientID {
		why = append(why, "the same DHCP client ID "+a.ClientID)
	}
	if a.Certificate != "" && a.Certificate == b.Certificate {
		why = append(why, "the same client certificate "+a.Certificate)
	}
	randomised := a.MACType == "randomized" || b.MACType == "randomized"
	if randomised && a.Hostname != "" && strings.EqualFold(a.Hostname, b.Hostname) &&
		a.DHCPFingerprint != "" && a.DHCPFingerprint == b.DHCPFingerprint && a.DHCPVendorClass == b.DHCPVendorClass {
		why = append(why, fmt.Sprintf("the same name %q, DHCP options and vendor class, and a private MAC", a.Hostname))
	}
	if a.MAC != "" && b.MAC != "" && a.MAC != b.MAC && a.Hostname != "" && strings.EqualFold(a.Hostname, b.Hostname) &&
		a.User != "" && a.User == b.User && overlap(a, b) {
		why = append(why, fmt.Sprintf("the same name %q and user %s at the same time on two MACs: wired and Wi-Fi?", a.Hostname, a.User))
	}
	if a.LLDPChassisID != "" && a.LLDPChassisID == b.LLDPChassisID {
		why = append(why, "the same LLDP chassis "+a.LLDPChassisID)
	}
	return why
}

// overlap reports whether two devices were seen within the same hour.
func overlap(a, b Device) bool {
	d := a.LastSeen.Sub(b.LastSeen)
	return d < time.Hour && d > -time.Hour
}
