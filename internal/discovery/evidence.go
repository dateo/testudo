package discovery

import (
	"math"
	"net/netip"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
)

// The device evidence model (docs/integration/adr-journeys.md, I1): a
// device is what every source said about it, each statement an Evidence
// entry with its source, time and confidence. The fields a Device shows
// are resolved from the entries by a fixed precedence, and nothing a
// source says overwrites what another said.

// Evidence is one statement about a device.
type Evidence struct {
	Attr   string `json:"attr"`
	Value  string `json:"value"`
	Source string `json:"source"`
	// Reporter is who saw it: a node, a switch, a scan job.
	Reporter string    `json:"reporter,omitempty"`
	First    time.Time `json:"first"`
	Last     time.Time `json:"last"`
	// Until closes the entry: the source said something else since, a
	// later scan did not find it, or the address moved to another device.
	// A closed entry is history and resolves nothing.
	Until      time.Time `json:"until,omitzero"`
	Confidence int       `json:"confidence"`
	// Device is, in a merged device's evidence, the device it was said of.
	Device string `json:"device,omitempty"`
}

// Current reports whether the entry still holds.
func (e Evidence) Current() bool { return e.Until.IsZero() }

// Provenance is where a resolved field comes from, for "from nmap, 2 h
// ago, 96 %".
type Provenance struct {
	Source     string    `json:"source"`
	At         time.Time `json:"at"`
	Confidence int       `json:"confidence"`
}

// The attributes evidence is about. Multi-valued ones collect every
// current value; the others resolve to one.
const (
	AttrAddress  = "address"
	AttrMAC      = "mac"
	AttrName     = "name"
	AttrVendor   = "vendor"
	AttrOS       = "os"
	AttrOSFamily = "os_family"
	AttrKind     = "kind"
	AttrPort     = "port"
	AttrService  = "service"
	AttrIface    = "iface"
	AttrSysName  = "sys_name"
	AttrSysDescr = "sys_descr"
	AttrSysOID   = "sys_object_id"
	AttrContact  = "sys_contact"
	AttrLocation = "sys_location"
	AttrUptime   = "sys_uptime"
	AttrIfCount  = "if_count"
	AttrChassis  = "lldp_chassis"
	AttrLLDPPort = "lldp_port"
	AttrPortDesc = "lldp_port_desc"
	AttrMgmt     = "lldp_mgmt"
	AttrCaps     = "lldp_capability"
	AttrLocalIf  = "lldp_local_iface"
	// What DHCP, NAC, the identity map and the switches say (step 3.3).
	AttrClientID    = "client_id"        // DHCP option 61, or a DHCPv6 DUID
	AttrFingerprint = "dhcp_fingerprint" // DHCP option 55, the options asked for
	AttrVendorClass = "dhcp_vendor"      // DHCP option 60
	AttrUser        = "user"
	AttrNACIdentity = "nac_identity" // 802.1X identity or certificate name
	AttrNACRole     = "nac_role"
	AttrSwitch      = "switch"
	AttrSwitchPort  = "switch_port"
	AttrVLAN        = "vlan"
	// The client certificate a device authenticated with (serial and
	// issuer), and the MACs attached to it by an exact identifier (I2).
	AttrCertificate = "certificate"
	AttrAttached    = "attached_mac"
)

// PersonalAttr reports an attribute that names a person: shown only to
// those who may see personal data (view.personal).
func PersonalAttr(attr string) bool { return attr == AttrUser || attr == AttrNACIdentity }

var multiValued = map[string]bool{AttrAddress: true, AttrPort: true, AttrService: true, AttrMgmt: true, AttrCaps: true, AttrAttached: true}

// SourceManual is what a person entered; it wins over every other source.
const SourceManual = "manual"

// rank orders the sources per attribute: a higher rank wins whatever its
// confidence or age. Sources not listed rank 50, so among them the
// confidence and freshness decide. The table is the precedence of I1 and
// is rendered into the documentation.
var rank = map[string]map[string]int{
	AttrName: {SourceManual: 100, "host": 95, "dhcp": 80, "nac": 75, "lldp": 70, "cdp": 70, "snmp": 65,
		"nmap": 55, "mdns": 50, "netbios": 45, "rdns": 30},
	AttrOS:       {SourceManual: 100, "nmap": 80, "dhcp_fp": 60, "lldp": 55, "snmp": 55, "classifier": 20, "ttl": 10},
	AttrOSFamily: {SourceManual: 100, "nmap": 80, "dhcp_fp": 60, "lldp": 55, "snmp": 55, "classifier": 20, "ttl": 10},
	AttrKind:     {SourceManual: 100, "lldp": 70, "snmp": 70, "nmap": 60, "dhcp_fp": 50, "classifier": 30},
	AttrVendor:   {SourceManual: 100, "nmap": 70, "dhcp": 60},
}

// confidence is a source's confidence when it states none itself.
var confidence = map[string]int{
	"arp": 100, "arp-sweep": 100, "dhcp": 100, "lldp": 100, "snmp": 100, "nac": 100, "host": 100, SourceManual: 100,
	"nmap": 90, "tcp-probe": 90, "udp-probe": 60, "icmp": 100, "passive": 80,
	"mdns": 70, "netbios": 70, "rdns": 50, "classifier": 40,
	"identity": 100, "mac_table": 100, "dhcp_fp": 70,
}

// halfLife is how fast a source's word fades: after one half-life its
// weight within its rank is halved.
var halfLife = map[string]time.Duration{
	"arp": time.Hour, "arp-sweep": time.Hour, "icmp": time.Hour, "passive": time.Hour,
	"dhcp": 24 * time.Hour, "nmap": 7 * 24 * time.Hour, "tcp-probe": 24 * time.Hour, "udp-probe": 24 * time.Hour,
	"lldp": 24 * time.Hour, "snmp": 24 * time.Hour,
	"nac": 8 * time.Hour, "identity": 8 * time.Hour, "mac_table": time.Hour, "dhcp_fp": 7 * 24 * time.Hour,
}

// scanSources report every open port in the range they scanned, so a port
// they no longer report is closed. The others report what they happened
// to see.
var scanSources = map[string]bool{"nmap": true}

// historyPerAttr bounds the closed entries kept per attribute and source.
const historyPerAttr = 50

func rankOf(attr, source string) int {
	if r, ok := rank[attr][source]; ok {
		return r
	}
	if source == SourceManual {
		return 100
	}
	return 50
}

func confidenceOf(source string) int {
	if c, ok := confidence[source]; ok {
		return c
	}
	return 70
}

// weight is an entry's standing within its rank: its confidence, halved
// per half-life of its source since it was last seen.
func weight(e Evidence, now time.Time) float64 {
	hl, ok := halfLife[e.Source]
	if !ok {
		hl = 24 * time.Hour
	}
	age := now.Sub(e.Last)
	if age < 0 {
		age = 0
	}
	return float64(e.Confidence) * math.Pow(0.5, float64(age)/float64(hl))
}

// better reports whether a should resolve an attribute rather than b.
func better(attr string, a, b Evidence, now time.Time) bool {
	ra, rb := rankOf(attr, a.Source), rankOf(attr, b.Source)
	if ra != rb {
		return ra > rb
	}
	wa, wb := weight(a, now), weight(b, now)
	if wa != wb {
		return wa > wb
	}
	return a.Last.After(b.Last)
}

// deviceNS is the namespace of device IDs made from a hardware address,
// so every member names the same machine the same.
var deviceNS = uuid.MustParse("6f0b7b58-6c1e-4b0e-9a55-2f6d1f6c2a10")

// DeviceIDForMAC is the device ID of a machine with a globally unique
// hardware address.
func DeviceIDForMAC(mac string) string {
	return uuid.NewSHA1(deviceNS, []byte("mac:"+strings.ToUpper(mac))).String()
}

func deviceIDForChassis(chassis string) string {
	return uuid.NewSHA1(deviceNS, []byte("lldp-chassis:"+chassis)).String()
}

// portOf reads the port of a port or service value ("22", "22/tcp ssh …").
func portOf(v string) (uint16, bool) {
	head, _, _ := strings.Cut(v, "/")
	head, _, _ = strings.Cut(head, " ")
	n, err := strconv.ParseUint(head, 10, 16)
	return uint16(n), err == nil
}

// PortScope is the set of ports a scan covered, as nmap states it
// ("1-1000,3389"). Empty covers every port.
type PortScope string

// Covers reports whether the scan covered port p.
func (s PortScope) Covers(p uint16) bool {
	if s == "" {
		return true
	}
	for _, part := range strings.Split(string(s), ",") {
		lo, hi, isRange := strings.Cut(strings.TrimSpace(part), "-")
		a, err := strconv.ParseUint(lo, 10, 16)
		if err != nil {
			continue
		}
		b := a
		if isRange {
			if b, err = strconv.ParseUint(hi, 10, 16); err != nil {
				continue
			}
		}
		if uint64(p) >= a && uint64(p) <= b {
			return true
		}
	}
	return false
}

func isAddress(s string) bool {
	_, err := netip.ParseAddr(s)
	return err == nil
}

// record is one device in the inventory.
type record struct {
	id          string
	first, last time.Time
	ev          []Evidence
	geo         GeoAnnotation
}

// current returns the entries of attr that still hold.
func (r *record) current(attr string) []Evidence {
	var out []Evidence
	for _, e := range r.ev {
		if e.Attr == attr && e.Current() {
			out = append(out, e)
		}
	}
	return out
}

// state reports a statement: it refreshes the entry that says the same,
// or adds one. A single-valued attribute's earlier entry of the same
// source is closed when the value changes.
func (r *record) state(attr, value, source string, conf int, now time.Time) bool {
	if value == "" {
		return false
	}
	if conf <= 0 {
		conf = confidenceOf(source)
	}
	for i := range r.ev {
		e := &r.ev[i]
		if e.Attr != attr || e.Source != source || !e.Current() {
			continue
		}
		if e.Value == value {
			e.Last, e.Confidence = now, conf
			return true
		}
		if !multiValued[attr] {
			e.Until = now
		}
	}
	r.ev = append(r.ev, Evidence{Attr: attr, Value: value, Source: source, First: now, Last: now, Confidence: conf})
	r.trim(attr, source)
	return true
}

// close ends the current entries of attr for which drop says so.
func (r *record) close(attr string, now time.Time, drop func(Evidence) bool) bool {
	changed := false
	for i := range r.ev {
		e := &r.ev[i]
		if e.Attr == attr && e.Current() && drop(*e) {
			e.Until = now
			changed = true
		}
	}
	return changed
}

// trim keeps the newest historyPerAttr closed entries of attr and source.
func (r *record) trim(attr, source string) {
	n := 0
	for _, e := range r.ev {
		if e.Attr == attr && e.Source == source && !e.Current() {
			n++
		}
	}
	if n <= historyPerAttr {
		return
	}
	drop := n - historyPerAttr
	r.ev = slices.DeleteFunc(r.ev, func(e Evidence) bool {
		if drop > 0 && e.Attr == attr && e.Source == source && !e.Current() {
			drop--
			return true
		}
		return false
	})
}

// best is the entry attr resolves to.
func (r *record) best(attr string, now time.Time) (Evidence, bool) {
	var out Evidence
	found := false
	for _, e := range r.ev {
		if e.Attr == attr && e.Current() && (!found || better(attr, e, out, now)) {
			out, found = e, true
		}
	}
	return out, found
}

// values are the current values of a multi-valued attribute, the most
// recently seen first.
func (r *record) values(attr string) []string {
	cur := r.current(attr)
	slices.SortStableFunc(cur, func(a, b Evidence) int { return b.Last.Compare(a.Last) })
	var out []string
	for _, e := range cur {
		if !slices.Contains(out, e.Value) {
			out = append(out, e.Value)
		}
	}
	return out
}

// resolve computes the device the entries describe.
func (r *record) resolve(now time.Time) Device {
	d := Device{ID: r.id, FirstSeen: r.first, LastSeen: r.last, Provenance: map[string]Provenance{}}
	one := func(attr string, set func(string)) {
		if e, ok := r.best(attr, now); ok {
			set(e.Value)
			d.Provenance[attr] = Provenance{Source: e.Source, At: e.Last, Confidence: e.Confidence}
		}
	}
	one(AttrMAC, func(v string) { d.MAC = v })
	one(AttrName, func(v string) { d.Hostname = v })
	one(AttrVendor, func(v string) { d.Vendor = v })
	one(AttrOS, func(v string) { d.OSHint = v })
	one(AttrOSFamily, func(v string) { d.OSFamily = v })
	one(AttrKind, func(v string) { d.DeviceType = v })
	one(AttrIface, func(v string) { d.Iface = v })
	one(AttrSysName, func(v string) { d.SysName = v })
	one(AttrSysDescr, func(v string) { d.SysDescr = v })
	one(AttrSysOID, func(v string) { d.SysObjectID = v })
	one(AttrContact, func(v string) { d.SysContact = v })
	one(AttrLocation, func(v string) { d.SysLocation = v })
	one(AttrUptime, func(v string) { d.SysUptime = v })
	one(AttrIfCount, func(v string) { d.IfCount, _ = strconv.Atoi(v) })
	one(AttrChassis, func(v string) { d.LLDPChassisID = v })
	one(AttrLLDPPort, func(v string) { d.LLDPPortID = v })
	one(AttrPortDesc, func(v string) { d.LLDPPortDesc = v })
	one(AttrLocalIf, func(v string) { d.LLDPLocalIface = v })
	one(AttrClientID, func(v string) { d.ClientID = v })
	one(AttrFingerprint, func(v string) { d.DHCPFingerprint = v })
	one(AttrVendorClass, func(v string) { d.DHCPVendorClass = v })
	one(AttrUser, func(v string) { d.User = v })
	one(AttrNACIdentity, func(v string) { d.NACIdentity = v })
	one(AttrNACRole, func(v string) { d.NACRole = v })
	one(AttrSwitch, func(v string) { d.Switch = v })
	one(AttrSwitchPort, func(v string) { d.SwitchPort = v })
	one(AttrVLAN, func(v string) { d.VLAN, _ = strconv.Atoi(v) })
	one(AttrCertificate, func(v string) { d.Certificate = v })
	d.AttachedMACs = r.values(AttrAttached)

	d.Addresses = r.values(AttrAddress)
	slices.SortStableFunc(d.Addresses, func(a, b string) int {
		// IPv4 first, then the most recently seen.
		return boolCmp(strings.Contains(a, ":"), strings.Contains(b, ":"))
	})
	switch {
	case len(d.Addresses) > 0:
		d.IP = d.Addresses[0]
	case d.LLDPChassisID != "":
		d.IP = "lldp:" + d.LLDPChassisID
	}
	for _, v := range r.values(AttrPort) {
		if p, ok := portOf(v); ok && !slices.Contains(d.OpenPorts, p) {
			d.OpenPorts = append(d.OpenPorts, p)
		}
	}
	slices.Sort(d.OpenPorts)
	d.Services = r.values(AttrService)
	slices.Sort(d.Services)
	d.LLDPMgmtAddrs = r.values(AttrMgmt)
	slices.Sort(d.LLDPMgmtAddrs)
	d.LLDPCapabilities = r.values(AttrCaps)
	slices.Sort(d.LLDPCapabilities)

	if d.MAC != "" {
		d.MACType = classifyMAC(d.MAC)
		if d.Vendor == "" {
			d.Vendor = vendorFor(d.MAC)
		}
	}
	// Source is the source of the latest statement, for the views that
	// show one.
	var latest time.Time
	for _, e := range r.ev {
		if e.Current() && e.Last.After(latest) {
			latest, d.Source = e.Last, e.Source
		}
	}
	g := r.geo
	d.CountryISO, d.CountryName, d.ASN, d.ASOrg = g.CountryISO, g.CountryName, g.ASN, g.ASOrg
	d.IsAnonymous, d.IsVPN, d.IsTor, d.IsHosting = g.IsAnonymous, g.IsVPN, g.IsTor, g.IsHosting
	d.IsPublicProxy, d.IsResidProxy, d.ThreatLevel = g.IsPublicProxy, g.IsResidProxy, g.ThreatLevel
	return d
}

func boolCmp(a, b bool) int {
	switch {
	case a == b:
		return 0
	case !a:
		return -1
	}
	return 1
}
