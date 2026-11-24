package infra

import (
	"context"
	"fmt"
	"net"
	"net/netip"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"
)

// Var is one variable a walk returned: its OID (dotted, no leading dot)
// and its value as bytes (octet strings, IP addresses), a number (integers,
// counters, gauges, time ticks) or an OID (object identifiers).
type Var struct {
	OID   string
	Bytes []byte
	Num   uint64
	ObjID string
	// IsNum says the value is a number (Num), not bytes.
	IsNum bool
	// Tag is the value's ASN.1 type as the device sent it (2 integer,
	// 4 octet string, 6 OID, 64 IP address, 65 counter, 66 gauge,
	// 67 time ticks, 70 counter64; 0 when not known), kept so a walk can be
	// recorded and replayed as it was.
	Tag byte
}

// Walker reads one subtree of a device. A subtree the device does not
// have yields nothing and no error.
type Walker interface {
	Walk(ctx context.Context, root string) ([]Var, error)
}

// The roots of what Poll reads (ADR 0018).
const (
	oidSystem       = "1.3.6.1.2.1.1"
	oidIfTable      = "1.3.6.1.2.1.2.2.1"
	oidIfXTable     = "1.3.6.1.2.1.31.1.1.1"
	oidIPAddrTable  = "1.3.6.1.2.1.4.20.1"
	oidNetToMedia   = "1.3.6.1.2.1.4.22.1"
	oidNetToPhys    = "1.3.6.1.2.1.4.35.1"
	oidEntPhysical  = "1.3.6.1.2.1.47.1.1.1.1"
	oidBasePort     = "1.3.6.1.2.1.17.1.4.1.2"
	oidTpFdb        = "1.3.6.1.2.1.17.4.3.1"
	oidQTpFdb       = "1.3.6.1.2.1.17.7.1.2.2.1"
	oidQVlanCurrent = "1.3.6.1.2.1.17.7.1.4.2.1"
	oidQVlanStatic  = "1.3.6.1.2.1.17.7.1.4.3.1"
	oidQPortVlan    = "1.3.6.1.2.1.17.7.1.4.5.1.1"
	oidLLDPLocal    = "1.0.8802.1.1.2.1.3"
	oidLLDPRem      = "1.0.8802.1.1.2.1.4.1.1"
	oidLLDPRemMan   = "1.0.8802.1.1.2.1.4.2.1"
	oidCDPCache     = "1.3.6.1.4.1.9.9.23.1.2.1.1"
)

// Sections of a device, each read on its own interval (N3 of
// docs/design/network-devices/adr-network-devices.md): what changes by the
// second (state), the learned addresses, the configuration, and what the
// device is (inventory).
const (
	SectionInventory = "inventory"
	SectionConfig    = "configuration"
	SectionState     = "state"
	SectionAddresses = "addresses"
)

// Sections in the order a full read walks them: inventory first, as the
// system group says which vendor adapter applies.
var Sections = []string{SectionInventory, SectionConfig, SectionState, SectionAddresses}

type table struct{ name, root, section string }

// tables are walked in this order per section; a read keeps going when
// one is empty.
var tables = []table{
	{"system", oidSystem, SectionInventory},
	{"entPhysicalTable", oidEntPhysical, SectionInventory},
	{"entAliasMappingTable", oidEntAlias, SectionInventory},
	{"ipAddrTable", oidIPAddrTable, SectionConfig},
	{"dot1dBasePortTable", oidBasePort, SectionConfig},
	{"dot1qVlanCurrentTable", oidQVlanCurrent, SectionConfig},
	{"dot1qVlanStaticTable", oidQVlanStatic, SectionConfig},
	{"dot1qPortVlanTable", oidQPortVlan, SectionConfig},
	{"lldpLocal", oidLLDPLocal, SectionConfig},
	{"lldpRemTable", oidLLDPRem, SectionConfig},
	{"lldpRemManAddrTable", oidLLDPRemMan, SectionConfig},
	{"cdpCacheTable", oidCDPCache, SectionConfig},
	{"dot3adAggPortTable", oidLagPort, SectionConfig},
	{"ifStackTable", oidIfStack, SectionConfig},
	{"ifTable", oidIfTable, SectionState},
	{"ifXTable", oidIfXTable, SectionState},
	{"dot3StatsTable", oidDot3Stats, SectionState},
	{"dot1dStp", oidStp, SectionState},
	{"pethMainPseTable", oidPethMain, SectionState},
	{"pethPsePortTable", oidPethPort, SectionState},
	{"ipNetToMediaTable", oidNetToMedia, SectionAddresses},
	{"ipNetToPhysicalTable", oidNetToPhys, SectionAddresses},
	{"dot1dTpFdbTable", oidTpFdb, SectionAddresses},
	{"dot1qTpFdbTable", oidQTpFdb, SectionAddresses},
}

// SectionRead is when a section was last read, and what of it the device
// did not have.
type SectionRead struct {
	ReadAt  time.Time `json:"read_at"`
	Missing []string  `json:"missing,omitempty"`
}

// Reader keeps a device's walks between reads, so a section read on its
// own interval updates its part and the rest stays as last read.
type Reader struct {
	Address, Profile string
	// Force names the vendor adapter to use ("generic": none) instead of
	// the one the sysObjectID chooses.
	Force string

	got      map[string][]Var
	sections map[string]SectionRead
	adapter  *adapter
}

// NewReader starts a device with nothing read yet.
func NewReader(address, profile string) *Reader {
	return &Reader{Address: address, Profile: profile, got: map[string][]Var{}, sections: map[string]SectionRead{}}
}

// Read walks the given sections (every section when none is given; the
// inventory too while the device's vendor is not known yet) and answers
// the device as all reads so far describe it. A table that fails keeps
// its last walk; a table the device answers empty is gone. Only a read in
// which nothing answers is an error.
func (r *Reader) Read(ctx context.Context, w Walker, opts PollOptions, sections ...string) (Device, error) {
	start := time.Now()
	want := map[string]bool{}
	for _, s := range sections {
		want[s] = true
	}
	if len(sections) == 0 || r.got[oidSystem] == nil {
		if len(sections) == 0 {
			for _, s := range Sections {
				want[s] = true
			}
		}
		want[SectionInventory] = true
	}
	answered := false
	for _, sec := range Sections {
		if !want[sec] {
			continue
		}
		var missing []string
		ts := tablesOf(sec, r.adapter)
		for _, t := range ts {
			if err := ctx.Err(); err != nil {
				return Device{}, err
			}
			vars, err := w.Walk(ctx, t.root)
			switch {
			case err != nil && !answered && t.root == oidSystem:
				return Device{}, fmt.Errorf("%s: %w", r.Address, err)
			case err != nil:
				missing = append(missing, t.name)
			case len(vars) == 0:
				missing = append(missing, t.name)
				delete(r.got, t.root)
			default:
				answered = true
				r.got[t.root] = vars
			}
			if t.root == oidSystem && r.got[oidSystem] != nil {
				r.adapter = adapterFor(parseSystem(r.got[oidSystem]).ObjectID)
				if r.Force != "" {
					r.adapter = adapterNamed(r.Force)
				}
			}
		}
		if sec == SectionInventory && r.adapter != nil {
			// The vendor's inventory tables, now that it is known.
			for _, t := range r.adapter.tables {
				if t.section != SectionInventory || hasTable(ts, t) {
					continue
				}
				if vars, err := w.Walk(ctx, t.root); err == nil && len(vars) > 0 {
					r.got[t.root], answered = vars, true
				} else {
					missing = append(missing, t.name)
				}
			}
		}
		if sec == SectionAddresses && r.adapter != nil && r.adapter.extra != nil && opts.VLAN != nil {
			r.adapter.extra(ctx, r.got, opts.VLAN)
		}
		r.sections[sec] = SectionRead{ReadAt: start.UTC(), Missing: missing}
	}
	if !answered {
		return Device{}, fmt.Errorf("%s answered nothing", r.Address)
	}
	d := parseDevice(r.Address, r.Profile, r.got, r.adapter)
	d.PolledAt = start.UTC()
	d.Sections = map[string]SectionRead{}
	for k, v := range r.sections {
		d.Sections[k] = v
		d.Missing = append(d.Missing, v.Missing...)
	}
	sort.Strings(d.Missing)
	d.Took = time.Since(start).Round(time.Millisecond).String()
	return d, nil
}

// tablesOf are a section's standard tables, then its vendor's.
func tablesOf(section string, ad *adapter) []table {
	var out []table
	for _, t := range tables {
		if t.section == section {
			out = append(out, t)
		}
	}
	if ad != nil {
		for _, t := range ad.tables {
			if t.section == section {
				out = append(out, t)
			}
		}
	}
	return out
}

func hasTable(ts []table, t table) bool {
	for _, x := range ts {
		if x.root == t.root {
			return true
		}
	}
	return false
}

// Poll reads one device. Only a device that answers nothing at all is an
// error; tables it does not have are listed in Missing.
func Poll(ctx context.Context, w Walker, address, profile string) (Device, error) {
	return PollWith(ctx, w, address, profile, PollOptions{})
}

// PollWith reads every section of one device, with its vendor's adapter
// where there is one (and, for Cisco, its per-VLAN bridge tables when
// opts.VLAN is set).
func PollWith(ctx context.Context, w Walker, address, profile string, opts PollOptions) (Device, error) {
	return NewReader(address, profile).Read(ctx, w, opts)
}

// parseDevice makes the device out of its walks.
func parseDevice(address, profile string, got map[string][]Var, ad *adapter) Device {
	d := Device{Address: address, Profile: profile}
	d.System = parseSystem(got[oidSystem])
	if ad != nil {
		d.Adapter = ad.name
	}
	d.Ports = parsePorts(got[oidIfTable], got[oidIfXTable])
	d.Addresses = parseAddresses(got[oidIPAddrTable])
	d.ARP = parseARP(got[oidNetToMedia], got[oidNetToPhys])
	d.Chassis = parseEntity(got[oidEntPhysical])
	bridge := parseBasePorts(got[oidBasePort])
	for i := range d.Ports {
		for bp, idx := range bridge {
			if idx == d.Ports[i].IfIndex {
				d.Ports[i].BridgePort = bp
			}
		}
	}
	parseCounters(&d, got[oidIfTable], got[oidIfXTable], got[oidDot3Stats])
	parsePositions(&d, got[oidEntPhysical], got[oidEntAlias])
	parseStack(&d, got[oidEntPhysical])
	parseSTP(&d, got[oidStp], bridge)
	parsePoE(&d, got[oidPethMain], got[oidPethPort])
	parseLAG(&d, got[oidLagPort], got[oidIfStack])
	d.FDB = parseFDB(got[oidTpFdb], got[oidQTpFdb], bridge)
	d.VLANs = parseVLANs(&d, got[oidQVlanStatic], got[oidQVlanCurrent], got[oidQPortVlan], bridge)
	var locPorts map[int]string
	d.ChassisID, locPorts = parseLLDPLocal(got[oidLLDPLocal])
	d.Neighbors = parseLLDP(&d, got[oidLLDPRem], got[oidLLDPRemMan], locPorts)
	d.Neighbors = append(d.Neighbors, parseCDP(&d, got[oidCDPCache])...)
	if ad != nil {
		ad.apply(&d, got, bridge)
	}
	switch {
	case d.ChassisID != "":
		d.ID = d.ChassisID
	case d.System.Name != "":
		d.ID = strings.ToLower(d.System.Name)
	default:
		d.ID = address
	}
	return d
}

// ---- helpers

// rows splits a table walk into columns by the arc after the table's
// entry OID: col -> index suffix -> var.
func rows(vars []Var, root string) map[int]map[string]Var {
	out := map[int]map[string]Var{}
	for _, v := range vars {
		rest, ok := strings.CutPrefix(v.OID, root+".")
		if !ok {
			continue
		}
		c, idx, _ := strings.Cut(rest, ".")
		col, err := strconv.Atoi(c)
		if err != nil {
			continue
		}
		if out[col] == nil {
			out[col] = map[string]Var{}
		}
		out[col][idx] = v
	}
	return out
}

func text(v Var) string {
	if v.IsNum {
		return strconv.FormatUint(v.Num, 10)
	}
	if v.ObjID != "" {
		return v.ObjID
	}
	return strings.TrimRight(string(v.Bytes), "\x00")
}

// printable is text a person can read; else the bytes are a MAC or binary.
func printable(b []byte) bool {
	if len(b) == 0 {
		return false
	}
	for _, r := range string(b) {
		if r == unicode.ReplacementChar || (!unicode.IsPrint(r) && r != ' ') {
			return false
		}
	}
	return true
}

func mac(b []byte) string {
	if len(b) != 6 {
		return ""
	}
	return fmt.Sprintf("%02x:%02x:%02x:%02x:%02x:%02x", b[0], b[1], b[2], b[3], b[4], b[5])
}

// ident turns an LLDP/CDP id into text: a MAC when it is six bytes that are
// not printable (or the subtype says MAC), the text otherwise. A MAC given
// as text (RouterOS: "0C:00:37:31:35:00") is written as the bytes would
// be, so both forms name the same device.
func ident(b []byte, subtype uint64) string {
	if subtype == 4 && len(b) == 6 || (len(b) == 6 && !printable(b)) {
		return mac(b)
	}
	if printable(b) {
		return NormMAC(strings.TrimSpace(string(b)))
	}
	return fmt.Sprintf("%x", b)
}

// NormMAC writes a MAC in text (aa:bb:cc:dd:ee:ff, aa-bb-..., aabb.ccdd.eeff,
// either case) as aa:bb:cc:dd:ee:ff; anything else is returned as it is.
func NormMAC(s string) string {
	if hw, err := net.ParseMAC(s); err == nil && len(hw) == 6 {
		return hw.String()
	}
	return s
}

// index parses a dotted index into numbers.
func index(s string) []int {
	var out []int
	for _, p := range strings.Split(s, ".") {
		n, err := strconv.Atoi(p)
		if err != nil {
			return nil
		}
		out = append(out, n)
	}
	return out
}

func ticks(n uint64) string { return (time.Duration(n) * 10 * time.Millisecond).String() }

// ---- the tables

func parseSystem(vars []Var) System {
	var s System
	for _, v := range vars {
		switch v.OID {
		case oidSystem + ".1.0":
			s.Descr = text(v)
		case oidSystem + ".2.0":
			s.ObjectID = strings.TrimPrefix(text(v), ".")
		case oidSystem + ".3.0":
			s.Uptime = ticks(v.Num)
		case oidSystem + ".4.0":
			s.Contact = text(v)
		case oidSystem + ".5.0":
			s.Name = text(v)
		case oidSystem + ".6.0":
			s.Location = text(v)
		}
	}
	return s
}

var ifStatus = map[uint64]string{1: "up", 2: "down", 3: "testing", 4: "unknown", 5: "dormant", 6: "notPresent", 7: "lowerLayerDown"}

func parsePorts(ifTable, ifX []Var) []Port {
	t, x := rows(ifTable, oidIfTable), rows(ifX, oidIfXTable)
	byIdx := map[int]*Port{}
	get := func(idx string) *Port {
		n, err := strconv.Atoi(idx)
		if err != nil {
			return nil
		}
		if byIdx[n] == nil {
			byIdx[n] = &Port{IfIndex: n}
		}
		return byIdx[n]
	}
	for idx, v := range t[2] {
		if p := get(idx); p != nil {
			p.Descr = text(v)
		}
	}
	for idx, v := range t[3] {
		if p := get(idx); p != nil {
			p.Type = int(v.Num)
		}
	}
	for idx, v := range t[4] {
		if p := get(idx); p != nil {
			p.MTU = int(v.Num)
		}
	}
	for idx, v := range t[5] {
		if p := get(idx); p != nil && p.SpeedMbps == 0 {
			p.SpeedMbps = v.Num / 1_000_000
		}
	}
	for idx, v := range t[6] {
		if p := get(idx); p != nil {
			p.MAC = mac(v.Bytes)
		}
	}
	for idx, v := range t[7] {
		if p := get(idx); p != nil {
			p.Admin = ifStatus[v.Num]
		}
	}
	for idx, v := range t[8] {
		if p := get(idx); p != nil {
			p.Oper = ifStatus[v.Num]
		}
	}
	for idx, v := range t[9] {
		if p := get(idx); p != nil {
			p.LastChange = ticks(v.Num)
		}
	}
	for idx, v := range x[1] {
		if p := get(idx); p != nil {
			p.Name = text(v)
		}
	}
	for idx, v := range x[15] {
		if p := get(idx); p != nil && v.Num > 0 {
			p.SpeedMbps = v.Num
		}
	}
	for idx, v := range x[18] {
		if p := get(idx); p != nil {
			p.Alias = text(v)
		}
	}
	out := make([]Port, 0, len(byIdx))
	for _, p := range byIdx {
		if p.Name == "" {
			p.Name = p.Descr
		}
		out = append(out, *p)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].IfIndex < out[j].IfIndex })
	return out
}

func parseAddresses(vars []Var) []IfAddress {
	r := rows(vars, oidIPAddrTable)
	var out []IfAddress
	for ip, v := range r[2] {
		addr, err := netip.ParseAddr(ip)
		if err != nil {
			continue
		}
		bits := 32
		if m, ok := r[3][ip]; ok && len(m.Bytes) == 4 {
			if p, err := netip.ParseAddr(fmt.Sprintf("%d.%d.%d.%d", m.Bytes[0], m.Bytes[1], m.Bytes[2], m.Bytes[3])); err == nil {
				bits = maskBits(p)
			}
		}
		out = append(out, IfAddress{Address: netip.PrefixFrom(addr, bits).String(), IfIndex: int(v.Num)})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Address < out[j].Address })
	return out
}

func maskBits(m netip.Addr) int {
	n := 0
	for _, b := range m.AsSlice() {
		for i := 7; i >= 0; i-- {
			if b&(1<<i) == 0 {
				return n
			}
			n++
		}
	}
	return n
}

func parseARP(media, phys []Var) []ARPEntry {
	seen := map[string]bool{}
	var out []ARPEntry
	add := func(ip netip.Addr, b []byte, ifIndex int) {
		m := mac(b)
		if m == "" || m == "00:00:00:00:00:00" || !ip.IsValid() {
			return
		}
		k := ip.String() + m
		if seen[k] {
			return
		}
		seen[k] = true
		out = append(out, ARPEntry{IP: ip.String(), MAC: m, IfIndex: ifIndex})
	}
	r := rows(media, oidNetToMedia)
	for idx, v := range r[2] { // ifIndex.a.b.c.d -> physAddress
		if t, ok := r[4][idx]; ok && t.Num == 2 { // invalid
			continue
		}
		n := index(idx)
		if len(n) != 5 {
			continue
		}
		add(netip.AddrFrom4([4]byte{byte(n[1]), byte(n[2]), byte(n[3]), byte(n[4])}), v.Bytes, n[0])
	}
	p := rows(phys, oidNetToPhys)
	for idx, v := range p[4] { // ifIndex.type.len.addr... -> physAddress
		n := index(idx)
		if len(n) < 3 {
			continue
		}
		if s, ok := p[6][idx]; ok && s.Num == 2 { // invalid
			continue
		}
		var ip netip.Addr
		switch {
		case n[1] == 1 && n[2] == 4 && len(n) == 7:
			ip = netip.AddrFrom4([4]byte{byte(n[3]), byte(n[4]), byte(n[5]), byte(n[6])})
		case n[1] == 2 && n[2] == 16 && len(n) == 19:
			var a [16]byte
			for i := range a {
				a[i] = byte(n[3+i])
			}
			ip = netip.AddrFrom16(a)
			if ip.IsLinkLocalUnicast() {
				continue
			}
		default:
			continue
		}
		add(ip, v.Bytes, n[0])
	}
	sort.Slice(out, func(i, j int) bool { return out[i].IP < out[j].IP })
	return out
}

func parseEntity(vars []Var) Chassis {
	r := rows(vars, oidEntPhysical)
	var keys []string
	for idx, v := range r[5] {
		if v.Num == 3 { // chassis
			keys = append(keys, idx)
		}
	}
	if len(keys) == 0 {
		return Chassis{}
	}
	sort.Slice(keys, func(i, j int) bool {
		a, b := index(keys[i]), index(keys[j])
		return len(a) > 0 && len(b) > 0 && a[0] < b[0]
	})
	k := keys[0]
	model := text(r[13][k])
	if model == "" {
		model = text(r[2][k])
	}
	return Chassis{Vendor: text(r[12][k]), Model: model, Serial: text(r[11][k]),
		Hardware: text(r[8][k]), Firmware: text(r[9][k]), Software: text(r[10][k])}
}

// parseBasePorts maps bridge port numbers to ifIndex.
func parseBasePorts(vars []Var) map[int]int {
	out := map[int]int{}
	for _, v := range vars {
		bp, err := strconv.Atoi(strings.TrimPrefix(v.OID, oidBasePort+"."))
		if err == nil {
			out[bp] = int(v.Num)
		}
	}
	return out
}

var fdbStatus = map[uint64]string{1: "other", 2: "invalid", 3: "learned", 4: "self", 5: "mgmt"}

func parseFDB(plain, q []Var, bridge map[int]int) []FDBEntry {
	ifOf := func(bp uint64) int {
		if i, ok := bridge[int(bp)]; ok {
			return i
		}
		return 0
	}
	seen := map[string]bool{}
	var out []FDBEntry
	qr := rows(q, oidQTpFdb)
	for idx, v := range qr[2] { // fdbId.m1..m6 -> port
		n := index(idx)
		if len(n) != 7 {
			continue
		}
		m := fmt.Sprintf("%02x:%02x:%02x:%02x:%02x:%02x", n[1], n[2], n[3], n[4], n[5], n[6])
		e := FDBEntry{MAC: m, VLAN: n[0], IfIndex: ifOf(v.Num), Status: fdbStatus[qr[3][idx].Num]}
		seen[m+"/"+strconv.Itoa(e.IfIndex)] = true
		out = append(out, e)
	}
	pr := rows(plain, oidTpFdb)
	for idx, v := range pr[2] { // m1..m6 -> port
		n := index(idx)
		if len(n) != 6 {
			continue
		}
		m := fmt.Sprintf("%02x:%02x:%02x:%02x:%02x:%02x", n[0], n[1], n[2], n[3], n[4], n[5])
		e := FDBEntry{MAC: m, IfIndex: ifOf(v.Num), Status: fdbStatus[pr[3][idx].Num]}
		if seen[m+"/"+strconv.Itoa(e.IfIndex)] {
			continue
		}
		out = append(out, e)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].IfIndex != out[j].IfIndex {
			return out[i].IfIndex < out[j].IfIndex
		}
		return out[i].MAC < out[j].MAC
	})
	return out
}

// portList decodes a Q-BRIDGE PortList: bit 1 (the first octet's high bit)
// is bridge port 1.
func portList(b []byte) []int {
	var out []int
	for i, o := range b {
		for bit := 0; bit < 8; bit++ {
			if o&(0x80>>bit) != 0 {
				out = append(out, i*8+bit+1)
			}
		}
	}
	return out
}

// parseVLANs reads the VLANs, and for each port its PVID and its untagged
// and tagged VLANs (egress minus untagged).
func parseVLANs(d *Device, static, current, pvids []Var, bridge map[int]int) []VLAN {
	names := map[int]string{}
	egress := map[int][]int{}   // vlan -> bridge ports
	untagged := map[int][]int{} // vlan -> bridge ports
	sr := rows(static, oidQVlanStatic)
	for idx, v := range sr[1] {
		if n, err := strconv.Atoi(idx); err == nil {
			names[n] = text(v)
		}
	}
	for idx, v := range sr[2] {
		if n, err := strconv.Atoi(idx); err == nil {
			egress[n] = portList(v.Bytes)
		}
	}
	for idx, v := range sr[4] {
		if n, err := strconv.Atoi(idx); err == nil {
			untagged[n] = portList(v.Bytes)
		}
	}
	// The current table (timeMark.vlan) where the static one is missing.
	cr := rows(current, oidQVlanCurrent)
	for idx, v := range cr[4] {
		n := index(idx)
		if len(n) != 2 {
			continue
		}
		if _, ok := egress[n[1]]; !ok {
			egress[n[1]] = portList(v.Bytes)
			if u, ok := cr[5][idx]; ok {
				untagged[n[1]] = portList(u.Bytes)
			}
		}
		if _, ok := names[n[1]]; !ok {
			names[n[1]] = ""
		}
	}
	for vid := range egress {
		if _, ok := names[vid]; !ok {
			names[vid] = ""
		}
	}
	portOf := func(bp int) *Port {
		if idx, ok := bridge[bp]; ok {
			return d.Port(idx)
		}
		return nil
	}
	for vid, bps := range egress {
		un := map[int]bool{}
		for _, bp := range untagged[vid] {
			un[bp] = true
		}
		for _, bp := range bps {
			p := portOf(bp)
			if p == nil {
				continue
			}
			if un[bp] {
				p.Untagged = append(p.Untagged, vid)
			} else {
				p.Tagged = append(p.Tagged, vid)
			}
		}
	}
	for _, v := range pvids {
		bp, err := strconv.Atoi(strings.TrimPrefix(v.OID, oidQPortVlan+"."))
		if err != nil {
			continue
		}
		if p := portOf(bp); p != nil {
			p.PVID = int(v.Num)
		}
	}
	for i := range d.Ports {
		sort.Ints(d.Ports[i].Untagged)
		sort.Ints(d.Ports[i].Tagged)
	}
	var out []VLAN
	for vid, n := range names {
		out = append(out, VLAN{ID: vid, Name: n})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

// parseLLDPLocal returns the device's chassis id and its LLDP port names
// (lldpLocPortNum -> id or description).
func parseLLDPLocal(vars []Var) (string, map[int]string) {
	var sub uint64
	var id []byte
	ports := map[int]string{}
	pr := rows(vars, oidLLDPLocal+".7.1")
	for _, v := range vars {
		switch v.OID {
		case oidLLDPLocal + ".1.0":
			sub = v.Num
		case oidLLDPLocal + ".2.0":
			id = v.Bytes
		}
	}
	for idx, v := range pr[3] {
		n, err := strconv.Atoi(idx)
		if err != nil {
			continue
		}
		ports[n] = ident(v.Bytes, pr[2][idx].Num)
		if d, ok := pr[4][idx]; ok && text(d) != "" && !printable(v.Bytes) {
			ports[n] = text(d)
		}
	}
	if len(id) == 0 {
		return "", ports
	}
	return ident(id, sub), ports
}

var lldpCaps = []string{"other", "repeater", "bridge", "wlan-ap", "router", "telephone", "docsis", "station", "c-vlan", "s-vlan", "tpmr"}

func capsOf(b []byte) []string {
	var out []string
	for i, name := range lldpCaps {
		if i/8 < len(b) && b[i/8]&(0x80>>(i%8)) != 0 {
			out = append(out, name)
		}
	}
	return out
}

// localIf finds the device's port for an LLDP local port number: its
// ifIndex when one has it, else by the name LLDP gives the port.
func localIf(d *Device, locPort int, name string) (int, string) {
	if name != "" {
		for _, p := range d.Ports {
			if p.Name == name || p.Descr == name || p.Alias == name || (p.MAC != "" && p.MAC == name) {
				return p.IfIndex, p.Name
			}
		}
	}
	if p := d.Port(locPort); p != nil {
		return p.IfIndex, p.Name
	}
	return 0, name
}

func parseLLDP(d *Device, rem, man []Var, locPorts map[int]string) []Neighbor {
	r := rows(rem, oidLLDPRem)
	byKey := map[string]*Neighbor{} // localPort.remIndex
	var keys []string
	for idx, v := range r[5] { // timeMark.localPort.remIndex -> chassis id
		n := index(idx)
		if len(n) != 3 {
			continue
		}
		key := fmt.Sprintf("%d.%d", n[1], n[2])
		ifIndex, local := localIf(d, n[1], locPorts[n[1]])
		nb := &Neighbor{Protocol: "lldp", IfIndex: ifIndex, LocalPort: local,
			ChassisID: ident(v.Bytes, r[4][idx].Num), PortID: ident(r[7][idx].Bytes, r[6][idx].Num),
			PortDescr: text(r[8][idx]), SysName: text(r[9][idx]), SysDescr: text(r[10][idx]), Caps: capsOf(r[12][idx].Bytes)}
		if _, dup := byKey[key]; !dup {
			keys = append(keys, key)
		}
		byKey[key] = nb
	}
	for _, v := range man { // lldpRemManAddrTable.col.timeMark.localPort.remIndex.subtype.len.addr...
		rest, ok := strings.CutPrefix(v.OID, oidLLDPRemMan+".")
		if !ok {
			continue
		}
		n := index(rest)
		if len(n) < 7 || n[0] != 3 { // column lldpRemManAddrIfSubtype: present for every row
			continue
		}
		nb := byKey[fmt.Sprintf("%d.%d", n[2], n[3])]
		if nb == nil {
			continue
		}
		var ip netip.Addr
		switch {
		case n[4] == 1 && n[5] == 4 && len(n) == 10:
			ip = netip.AddrFrom4([4]byte{byte(n[6]), byte(n[7]), byte(n[8]), byte(n[9])})
		case n[4] == 2 && n[5] == 16 && len(n) == 22:
			var a [16]byte
			for i := range a {
				a[i] = byte(n[6+i])
			}
			ip = netip.AddrFrom16(a)
		default:
			continue
		}
		nb.Management = append(nb.Management, ip.String())
	}
	out := make([]Neighbor, 0, len(keys))
	for _, k := range keys {
		sort.Strings(byKey[k].Management)
		out = append(out, *byKey[k])
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].IfIndex != out[j].IfIndex {
			return out[i].IfIndex < out[j].IfIndex
		}
		return out[i].ChassisID < out[j].ChassisID
	})
	return out
}

func parseCDP(d *Device, vars []Var) []Neighbor {
	r := rows(vars, oidCDPCache)
	var out []Neighbor
	for idx, v := range r[6] { // ifIndex.devIndex -> deviceId
		n := index(idx)
		if len(n) != 2 {
			continue
		}
		nb := Neighbor{Protocol: "cdp", IfIndex: n[0], ChassisID: text(v), SysName: text(v),
			PortID: text(r[7][idx]), SysDescr: text(r[5][idx])}
		if p := d.Port(n[0]); p != nil {
			nb.LocalPort = p.Name
		}
		if a := r[4][idx].Bytes; len(a) == 4 && r[3][idx].Num == 1 {
			nb.Management = []string{netip.AddrFrom4([4]byte{a[0], a[1], a[2], a[3]}).String()}
		}
		out = append(out, nb)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].IfIndex < out[j].IfIndex })
	return out
}
