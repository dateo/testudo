// Package discovery enumerates and tracks devices on local and routed
// networks. Passive observation (ARP table reads, flow telemetry) is always
// on; active probing (ICMP sweep, mDNS queries) runs on a timer.
//
// The inventory is in memory, built from evidence (evidence.go), and its
// changes are flushed to SQLite and loaded again at start. Vendor lookup uses the embedded IEEE OUI registry (see vendor.go)
// - no runtime network dependency.
package discovery

import (
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
)

// Device is a device as the inventory resolves it from its evidence
// (evidence.go). Observe takes one too: the statements of one source.
type Device struct {
	// ID is the device's identity, the same on every member: from its
	// hardware address when that is globally unique. Empty in an
	// observation.
	ID string
	// IP is the device's address: the most recently seen IPv4 one, or
	// "lldp:<chassis>" for a neighbour known only by LLDP. Addresses are
	// all its current addresses.
	IP        string
	Addresses []string
	// Provenance says per resolved attribute where its value comes from.
	Provenance map[string]Provenance
	// In an observation: the confidence of OSHint (nmap's accuracy), the
	// ports the scan covered, and who reports it.
	OSConfidence      int
	ServiceConfidence map[string]int
	ScannedPorts      PortScope
	Reporter          string
	// NotLive marks an observation that is no sign of life: a lease that
	// is still valid, an address bound to a user. LastSeen stays.
	NotLive bool

	// OSFamily is the family and generation behind OSHint ("Linux 5.X").
	OSFamily string

	// What DHCP says the client is: its client ID (option 61, or the
	// DUID), the options it asked for (55) and its vendor class (60).
	ClientID        string
	DHCPFingerprint string
	DHCPVendorClass string
	// Who uses it and where it is plugged in: the user from NAC or the
	// identity map, the 802.1X identity and NAC role, and the switch,
	// port and VLAN from a RADIUS request or a switch's MAC table.
	User        string
	NACIdentity string
	NACRole     string
	Switch      string
	SwitchPort  string
	VLAN        int
	// Certificate is the client certificate it authenticated with
	// ("<serial>@<issuer>"): an exact identifier across MAC rotations.
	Certificate string
	// AttachedMACs are the private MACs attached to it by an exact
	// identifier, and by which ("02:… by DHCP client ID …").
	AttachedMACs []string
	// Members and MergeID are set on a merged device: the devices it is,
	// the first naming it, and the model's merge.
	Members []string
	MergeID string

	MAC      string
	Hostname string
	Vendor   string
	// MACType classifies the MAC's administration scope: "global" (IEEE OUI),
	// "randomized" (locally administered / privacy MAC), or "multicast".
	// Empty until a MAC is observed. See classifyMAC.
	MACType   string
	Iface     string
	OpenPorts []uint16
	Services  []string
	OSHint    string
	Source    string // "arp", "icmp", "mdns", "passive", "lldp", "snmp", "arp-sweep", "netbios"
	FirstSeen time.Time
	LastSeen  time.Time

	// DeviceType is a coarse classifier ("router", "switch", "ap", "phone",
	// "printer", "server", "workstation", ...). Derived from LLDP/SNMP/OUI
	// signals - best-effort, never blocks lookup.
	DeviceType string

	// SNMP / LLDP managed-device fields. Populated when the device speaks
	// LLDP on a directly-connected link, or replies to SNMPv2c GET.
	SysName     string // sysName.0 or LLDP system-name TLV
	SysDescr    string // sysDescr.0 or LLDP system-description TLV
	SysObjectID string // sysObjectID.0 (vendor-rooted OID)
	SysContact  string // sysContact.0
	SysLocation string // sysLocation.0
	SysUptime   string // sysUpTime.0 (formatted as duration)
	IfCount     int    // ifNumber.0 - interface count

	LLDPChassisID    string   // LLDP Chassis ID TLV (formatted)
	LLDPPortID       string   // LLDP Port ID TLV (formatted)
	LLDPPortDesc     string   // LLDP Port Description TLV
	LLDPMgmtAddrs    []string // LLDP Management Address TLV(s)
	LLDPCapabilities []string // bridge/router/wlan-ap/telephone/...
	LLDPLocalIface   string   // local interface where the LLDPDU was seen

	// GeoIP enrichment from the intelligence sources (Engine.GeoOf). Set by the
	// engine's annotator for devices with a public IP; empty for LAN hosts.
	CountryISO    string // ISO 3166-1 alpha-2, e.g. "US"
	CountryName   string // English country name
	ASN           uint   // autonomous system number
	ASOrg         string // autonomous system organisation
	IsAnonymous   bool   // generic anonymity signal
	IsVPN         bool   // anonymous VPN
	IsTor         bool   // Tor exit node
	IsHosting     bool   // hosting / datacentre provider
	IsPublicProxy bool   // known public proxy
	IsResidProxy  bool   // residential proxy
	ThreatLevel   string // "", "low", "medium", "high"
}

// GeoAnnotation carries the GeoIP enrichment the engine folds onto a device.
// Kept separate from maxmind.Result so the discovery package stays free of
// the integrations import.
type GeoAnnotation struct {
	CountryISO    string
	CountryName   string
	ASN           uint
	ASOrg         string
	IsAnonymous   bool
	IsVPN         bool
	IsTor         bool
	IsHosting     bool
	IsPublicProxy bool
	IsResidProxy  bool
	ThreatLevel   string
}

// Inventory is the canonical device table, keyed by device ID. Safe for
// concurrent use.
type Inventory struct {
	mu     sync.RWMutex
	devs   map[string]*record
	byMAC  map[string]string // a private MAC attached to another device (merge.go)
	merges map[string]*Merge // a device → the merge it is in
	byAddr map[string]string // a current address → the device holding it
	// alias maps the ID of a device folded into another (one first seen
	// by its address only, later by its hardware address) to the other.
	alias map[string]string
	dirty map[string]bool // changed since the last Changes
	gone  map[string]bool // removed since the last Changes
	now   func() time.Time
}

func NewInventory() *Inventory {
	return &Inventory{devs: map[string]*record{}, byAddr: map[string]string{}, alias: map[string]string{}, byMAC: map[string]string{}, merges: map[string]*Merge{},
		dirty: map[string]bool{}, gone: map[string]bool{}, now: time.Now}
}

// Observe records what one source says about a device. Nothing it says
// overwrites what another source said; the device's fields are resolved
// from all of them (evidence.go). The device is found by its hardware
// address, else by its address, else by its LLDP chassis: an address
// change never makes a new device.
func (in *Inventory) Observe(d Device) {
	in.mu.Lock()
	defer in.mu.Unlock()
	now := in.now()
	r := in.identify(d, now)
	if r == nil {
		return
	}
	src := d.Source
	if src == "" {
		src = "passive"
	}
	if !d.NotLive {
		r.last = now
	}
	if isAddress(d.IP) {
		in.claim(r, d.IP, src, now)
	}
	if mac := strings.ToUpper(d.MAC); mac != "" {
		r.state(AttrMAC, mac, src, 0, now)
	}
	r.state(AttrName, d.Hostname, src, 0, now)
	r.state(AttrVendor, d.Vendor, src, 0, now)
	r.state(AttrOS, d.OSHint, src, d.OSConfidence, now)
	r.state(AttrOSFamily, d.OSFamily, src, d.OSConfidence, now)
	r.state(AttrKind, d.DeviceType, src, 0, now)
	r.state(AttrIface, d.Iface, src, 0, now)
	r.state(AttrSysName, d.SysName, src, 0, now)
	r.state(AttrSysDescr, d.SysDescr, src, 0, now)
	r.state(AttrSysOID, d.SysObjectID, src, 0, now)
	r.state(AttrContact, d.SysContact, src, 0, now)
	r.state(AttrLocation, d.SysLocation, src, 0, now)
	r.state(AttrUptime, d.SysUptime, src, 0, now)
	if d.IfCount != 0 {
		r.state(AttrIfCount, strconv.Itoa(d.IfCount), src, 0, now)
	}
	r.state(AttrChassis, d.LLDPChassisID, src, 0, now)
	r.state(AttrLLDPPort, d.LLDPPortID, src, 0, now)
	r.state(AttrPortDesc, d.LLDPPortDesc, src, 0, now)
	r.state(AttrLocalIf, d.LLDPLocalIface, src, 0, now)
	r.state(AttrClientID, d.ClientID, src, 0, now)
	r.state(AttrFingerprint, d.DHCPFingerprint, src, 0, now)
	r.state(AttrVendorClass, d.DHCPVendorClass, src, 0, now)
	r.state(AttrUser, d.User, src, 0, now)
	r.state(AttrNACIdentity, d.NACIdentity, src, 0, now)
	r.state(AttrNACRole, d.NACRole, src, 0, now)
	r.state(AttrCertificate, d.Certificate, src, 0, now)
	r.state(AttrSwitch, d.Switch, src, 0, now)
	r.state(AttrSwitchPort, d.SwitchPort, src, 0, now)
	if d.VLAN != 0 {
		r.state(AttrVLAN, strconv.Itoa(d.VLAN), src, 0, now)
	}
	for _, v := range d.LLDPMgmtAddrs {
		r.state(AttrMgmt, v, src, 0, now)
	}
	for _, v := range d.LLDPCapabilities {
		r.state(AttrCaps, v, src, 0, now)
	}
	// A scan reports every open port of the range it covered: what it no
	// longer reports there is closed.
	if scanSources[src] {
		r.close(AttrPort, now, func(e Evidence) bool {
			p, ok := portOf(e.Value)
			return e.Source == src && ok && d.ScannedPorts.Covers(p) && !slices.Contains(d.OpenPorts, p)
		})
		r.close(AttrService, now, func(e Evidence) bool {
			p, ok := portOf(e.Value)
			return e.Source == src && ok && d.ScannedPorts.Covers(p) && !slices.Contains(d.Services, e.Value)
		})
	}
	for _, p := range d.OpenPorts {
		r.state(AttrPort, strconv.Itoa(int(p)), src, 0, now)
	}
	for _, v := range d.Services {
		r.state(AttrService, v, src, d.ServiceConfidence[v], now)
	}
	if d.Reporter != "" {
		for i := range r.ev {
			if r.ev[i].Last.Equal(now) && r.ev[i].Source == src {
				r.ev[i].Reporter = d.Reporter
			}
		}
	}
	in.dirty[r.id] = true
}

// identify finds or makes the device an observation is about.
func (in *Inventory) identify(d Device, now time.Time) *record {
	mac := strings.ToUpper(d.MAC)
	addr := isAddress(d.IP)
	switch {
	case mac != "" && classifyMAC(mac) != "multicast":
		if id, ok := in.byMAC[mac]; ok && in.devs[id] != nil {
			return in.devs[id]
		}
		id := DeviceIDForMAC(mac)
		r := in.devs[id]
		if r == nil {
			if r = in.attachRotated(d, mac, now); r != nil {
				return r
			}
			r = in.create(id, now)
		}
		// A device known so far only by this address is this one, seen
		// before its hardware address was: fold it in.
		if other, ok := in.byAddr[d.IP]; addr && ok && other != id && len(in.devs[other].current(AttrMAC)) == 0 {
			in.fold(other, r)
		}
		return r
	case addr:
		if id, ok := in.byAddr[d.IP]; ok {
			return in.devs[id]
		}
		return in.create(uuid.NewString(), now)
	case strings.HasPrefix(d.IP, "lldp:") || d.LLDPChassisID != "":
		chassis := d.LLDPChassisID
		if chassis == "" {
			chassis = strings.TrimPrefix(d.IP, "lldp:")
		}
		id := deviceIDForChassis(chassis)
		if r := in.devs[id]; r != nil {
			return r
		}
		return in.create(id, now)
	}
	return nil
}

func (in *Inventory) create(id string, now time.Time) *record {
	r := &record{id: id, first: now, last: now}
	in.devs[id] = r
	delete(in.gone, id)
	return r
}

// claim states that r has addr; a device that had it before no longer
// does.
func (in *Inventory) claim(r *record, addr, src string, now time.Time) {
	if other, ok := in.byAddr[addr]; ok && other != r.id {
		if o := in.devs[other]; o != nil {
			o.close(AttrAddress, now, func(e Evidence) bool { return e.Value == addr })
			in.dirty[other] = true
		}
	}
	in.byAddr[addr] = r.id
	r.state(AttrAddress, addr, src, 0, now)
}

// fold moves the evidence of the device id into r and keeps id as an
// alias of r.
func (in *Inventory) fold(id string, r *record) {
	o := in.devs[id]
	if o == nil || o == r {
		return
	}
	r.ev = append(r.ev, o.ev...)
	if o.first.Before(r.first) {
		r.first = o.first
	}
	if o.last.After(r.last) {
		r.last = o.last
	}
	for a, owner := range in.byAddr {
		if owner == id {
			in.byAddr[a] = r.id
		}
	}
	for a, to := range in.alias {
		if to == id {
			in.alias[a] = r.id
		}
	}
	in.alias[id] = r.id
	delete(in.devs, id)
	in.gone[id] = true
	in.dirty[r.id] = true
}

// resolveID follows aliases.
func (in *Inventory) resolveID(id string) string {
	if to, ok := in.alias[id]; ok {
		return to
	}
	return id
}

// Snapshot returns the devices, resolved, sorted by address.
func (in *Inventory) Snapshot() []Device {
	in.mu.RLock()
	defer in.mu.RUnlock()
	now := in.now()
	out := make([]Device, 0, len(in.devs))
	for id, r := range in.devs {
		if m := in.merges[id]; m != nil {
			// A merge shows once, under its first device.
			if firstPresent(in, m) == id {
				if d, ok := in.resolveMerged(m, now); ok {
					out = append(out, d)
				}
			}
			continue
		}
		out = append(out, r.resolve(now))
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].IP != out[j].IP {
			return ipLess(out[i].IP, out[j].IP)
		}
		return out[i].ID < out[j].ID
	})
	return out
}

// Device returns one device by its ID (or an ID folded into it).
func (in *Inventory) Device(id string) (Device, bool) {
	in.mu.RLock()
	defer in.mu.RUnlock()
	return in.resolveAny(id, in.now())
}

// Evidence returns every entry of a device, history included, the most
// recent first.
func (in *Inventory) Evidence(id string) ([]Evidence, bool) {
	in.mu.RLock()
	defer in.mu.RUnlock()
	id = in.resolveID(id)
	var out []Evidence
	if m := in.merges[id]; m != nil {
		// A merged device's evidence is all of its devices', each entry
		// naming its own.
		for _, mid := range m.Devices {
			if r := in.devs[in.resolveID(mid)]; r != nil {
				for _, e := range r.ev {
					e.Device = r.id
					out = append(out, e)
				}
			}
		}
	} else if r := in.devs[id]; r != nil {
		out = slices.Clone(r.ev)
	} else {
		return nil, false
	}
	slices.SortStableFunc(out, func(a, b Evidence) int { return b.Last.Compare(a.Last) })
	return out, true
}

// ByAddress returns the device that currently has an address.
func (in *Inventory) ByAddress(addr string) (Device, bool) {
	in.mu.RLock()
	defer in.mu.RUnlock()
	id, ok := in.byAddr[addr]
	if !ok {
		return Device{}, false
	}
	return in.resolveAny(id, in.now())
}

// firstPresent is a merge's first device the inventory has.
func firstPresent(in *Inventory, m *Merge) string {
	for _, id := range m.Devices {
		if id = in.resolveID(id); in.devs[id] != nil {
			return id
		}
	}
	return ""
}

// SetHostname records a name a resolver found for the device at ip
// (source: "dhcp" for a lease, "rdns", "netbios"). It is evidence like any
// other, ranked below what the device says itself, and not a sign of
// life: LastSeen stays.
func (in *Inventory) SetHostname(ip, name, source string) {
	in.annotate(ip, func(r *record, now time.Time) bool { return r.state(AttrName, name, source, 0, now) })
}

// Enrich records the classifier's guess at a device's kind. The MAC's
// type is computed from the MAC; the argument stays for the callers.
func (in *Inventory) Enrich(ip, deviceType, _ string) {
	in.annotate(ip, func(r *record, now time.Time) bool { return r.state(AttrKind, deviceType, "classifier", 0, now) })
}

// AnnotateGeo folds GeoIP enrichment onto the device at ip. It is not
// evidence about the device but about its address, and it always
// replaces what was there.
func (in *Inventory) AnnotateGeo(ip string, g GeoAnnotation) {
	in.annotate(ip, func(r *record, _ time.Time) bool { r.geo = g; return false })
}

func (in *Inventory) annotate(ip string, f func(*record, time.Time) bool) {
	if ip == "" {
		return
	}
	in.mu.Lock()
	defer in.mu.Unlock()
	id, ok := in.byAddr[ip]
	if !ok {
		return
	}
	if f(in.devs[id], in.now()) {
		in.dirty[id] = true
	}
}

// MarkStale removes devices not seen for age and returns how many.
func (in *Inventory) MarkStale(age time.Duration) int {
	in.mu.Lock()
	defer in.mu.Unlock()
	cutoff := in.now().Add(-age)
	removed := 0
	for id, r := range in.devs {
		if r.last.Before(cutoff) {
			in.remove(id)
			removed++
		}
	}
	return removed
}

func (in *Inventory) remove(id string) {
	for a, owner := range in.byAddr {
		if owner == id {
			delete(in.byAddr, a)
		}
	}
	for a, to := range in.alias {
		if to == id {
			delete(in.alias, a)
		}
	}
	delete(in.devs, id)
	delete(in.dirty, id)
	in.gone[id] = true
}

// DeviceState is a device as it is stored: its evidence, history
// included, and the IDs folded into it.
type DeviceState struct {
	ID        string
	FirstSeen time.Time
	LastSeen  time.Time
	Evidence  []Evidence
	Aliases   []string
}

// Changes returns the devices changed and the IDs removed since the last
// call, for the store.
func (in *Inventory) Changes() (changed []DeviceState, removed []string) {
	in.mu.Lock()
	defer in.mu.Unlock()
	for id := range in.dirty {
		if r := in.devs[id]; r != nil {
			changed = append(changed, in.stateOf(r))
		}
	}
	for id := range in.gone {
		removed = append(removed, id)
	}
	in.dirty, in.gone = map[string]bool{}, map[string]bool{}
	return changed, removed
}

func (in *Inventory) stateOf(r *record) DeviceState {
	s := DeviceState{ID: r.id, FirstSeen: r.first, LastSeen: r.last, Evidence: slices.Clone(r.ev)}
	for a, to := range in.alias {
		if to == r.id {
			s.Aliases = append(s.Aliases, a)
		}
	}
	sort.Strings(s.Aliases)
	return s
}

// Load puts stored devices back, at start.
func (in *Inventory) Load(states []DeviceState) {
	in.mu.Lock()
	defer in.mu.Unlock()
	for _, s := range states {
		r := &record{id: s.ID, first: s.FirstSeen, last: s.LastSeen, ev: slices.Clone(s.Evidence)}
		in.devs[s.ID] = r
		for _, a := range s.Aliases {
			in.alias[a] = s.ID
		}
		for _, e := range r.current(AttrAddress) {
			// The device that saw an address last holds it.
			if cur, ok := in.byAddr[e.Value]; ok {
				if c := in.devs[cur]; c != nil && lastOf(c, e.Value).After(e.Last) {
					continue
				}
			}
			in.byAddr[e.Value] = s.ID
		}
	}
}

func lastOf(r *record, addr string) time.Time {
	for _, e := range r.current(AttrAddress) {
		if e.Value == addr {
			return e.Last
		}
	}
	return time.Time{}
}

func mergeUniqUint16(a, b []uint16) []uint16 {
	seen := make(map[uint16]struct{}, len(a)+len(b))
	out := make([]uint16, 0, len(a)+len(b))
	for _, v := range a {
		if _, ok := seen[v]; ok {
			continue
		}
		seen[v] = struct{}{}
		out = append(out, v)
	}
	for _, v := range b {
		if _, ok := seen[v]; ok {
			continue
		}
		seen[v] = struct{}{}
		out = append(out, v)
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}

func mergeUniqString(a, b []string) []string {
	seen := make(map[string]struct{}, len(a)+len(b))
	out := make([]string, 0, len(a)+len(b))
	for _, v := range a {
		if _, ok := seen[v]; ok {
			continue
		}
		seen[v] = struct{}{}
		out = append(out, v)
	}
	for _, v := range b {
		if _, ok := seen[v]; ok {
			continue
		}
		seen[v] = struct{}{}
		out = append(out, v)
	}
	sort.Strings(out)
	return out
}

// ipLess orders IPs numerically rather than lexicographically. Treats
// IPv6 as "after" IPv4 by length.
func ipLess(a, b string) bool {
	if strings.Contains(a, ":") != strings.Contains(b, ":") {
		// IPv4 before IPv6
		return !strings.Contains(a, ":")
	}
	return a < b // fallback to lexical
}
