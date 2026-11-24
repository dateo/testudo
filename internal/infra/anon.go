package infra

import (
	"crypto/hmac"
	"crypto/sha256"
	"fmt"
	"net/netip"
	"regexp"
	"strconv"
	"strings"
)

// Anonymiser makes a recording fit for the repository (N1): MACs keep
// their vendor prefix (the OUI says the vendor, not the owner) and get
// another device part; IPv4 networks are renumbered per /24 into 10/8
// with the host part kept (so subnets still line up), IPv6 into fd00::/8;
// system names, contacts, locations, serials, port descriptions and VLAN
// names are replaced. The same value always gets the same replacement,
// also across the recordings of one run, so tables and links between
// devices still join. MACs and addresses inside table indexes are
// rewritten too.
type Anonymiser struct {
	key       []byte
	KeepVLANs bool // keep VLAN names (they are rarely personal)

	macs  map[string][]byte
	nets4 map[[3]byte][3]byte
	nets6 map[[8]byte]int
	names map[string]string
	n     map[string]int
}

// NewAnonymiser starts a run; key makes the replacements unguessable
// from the recording (a random key per run).
func NewAnonymiser(key []byte) *Anonymiser {
	return &Anonymiser{key: key, macs: map[string][]byte{}, nets4: map[[3]byte][3]byte{},
		nets6: map[[8]byte]int{}, names: map[string]string{}, n: map[string]int{}}
}

// Columns whose value is a MAC (6 octets), an address in text or binary,
// or words that may name people, places or the organisation.
var (
	anonMAC = []string{
		"1.3.6.1.2.1.2.2.1.6.",            // ifPhysAddress
		"1.3.6.1.2.1.17.1.1.",             // dot1dBaseBridgeAddress
		"1.3.6.1.2.1.17.2.5.",             // dot1dStpDesignatedRoot (priority + MAC)
		"1.3.6.1.2.1.17.2.15.1.6.",        // dot1dStpPortDesignatedRoot
		"1.3.6.1.2.1.17.2.15.1.8.",        // dot1dStpPortDesignatedBridge
		"1.3.6.1.2.1.17.4.3.1.1.",         // dot1dTpFdbAddress
		"1.3.6.1.2.1.4.22.1.2.",           // ipNetToMediaPhysAddress
		"1.3.6.1.2.1.4.35.1.4.",           // ipNetToPhysicalPhysAddress
		"1.0.8802.1.1.2.1.3.2.",           // lldpLocChassisId
		"1.0.8802.1.1.2.1.3.7.1.3.",       // lldpLocPortId
		"1.0.8802.1.1.2.1.4.1.1.5.",       // lldpRemChassisId
		"1.0.8802.1.1.2.1.4.1.1.7.",       // lldpRemPortId
		"1.2.840.10006.300.43.1.1.1.1.4.", // dot3adAggActorSystemID
		"1.2.840.10006.300.43.1.2.1.1.5.", // dot3adAggPortActorSystemID
	}
	// Port ids (MAC, address or text); a subset of anonMAC.
	anonPortID = []string{"1.0.8802.1.1.2.1.3.7.1.3.", "1.0.8802.1.1.2.1.4.1.1.7."}
	anonText   = map[string]string{
		"1.3.6.1.2.1.1.4.":              "contact",  // sysContact
		"1.3.6.1.2.1.1.5.":              "device",   // sysName
		"1.3.6.1.2.1.1.6.":              "location", // sysLocation
		"1.3.6.1.2.1.31.1.1.1.18.":      "port",     // ifAlias
		"1.3.6.1.2.1.47.1.1.1.1.11.":    "serial",   // entPhysicalSerialNum
		"1.3.6.1.2.1.47.1.1.1.1.14.":    "alias",    // entPhysicalAlias
		"1.3.6.1.2.1.47.1.1.1.1.15.":    "asset",    // entPhysicalAssetID
		"1.0.8802.1.1.2.1.3.3.":         "device",   // lldpLocSysName
		"1.0.8802.1.1.2.1.4.1.1.9.":     "device",   // lldpRemSysName
		"1.3.6.1.4.1.9.9.23.1.2.1.1.6.": "device",   // cdpCacheDeviceId
		"1.0.8802.1.1.2.1.4.1.1.8.":     "portdesc", // lldpRemPortDesc
		"1.0.8802.1.1.2.1.3.7.1.4.":     "portdesc", // lldpLocPortDesc
		"1.3.6.1.2.1.17.7.1.4.3.1.1.":   "vlan",     // dot1qVlanStaticName
		"1.3.6.1.4.1.9.9.46.1.3.1.1.4.": "vlan",     // vtpVlanName
	}
	// Binary addresses in values: cdpCacheAddress (4 octets).
	anonBinAddr = []string{"1.3.6.1.4.1.9.9.23.1.2.1.1.4."}
)

// Tables whose index holds a MAC or an address: the prefix of a column's
// OID, and how many index arcs come before the MAC or address.
type anonIndex struct {
	prefix string
	skip   int
	kind   string // mac, ip4, addr (type.len.bytes), lenaddr (len.bytes after a subtype)
}

var anonIndexes = []anonIndex{
	{"1.3.6.1.2.1.17.4.3.1.", 1, "mac"},     // dot1dTpFdbEntry.col.MAC
	{"1.3.6.1.2.1.17.7.1.2.2.1.", 2, "mac"}, // dot1qTpFdbEntry.col.fdbId.MAC
	{"1.3.6.1.2.1.17.7.1.3.1.1.", 3, "mac"}, // dot1qStaticUnicastEntry.col.fdbId.MAC
	{"1.3.6.1.2.1.4.20.1.", 1, "ip4"},       // ipAddrEntry.col.IP
	{"1.3.6.1.2.1.4.22.1.", 2, "ip4"},       // ipNetToMediaEntry.col.ifIndex.IP
	{"1.3.6.1.2.1.4.35.1.", 2, "addr"},      // ipNetToPhysicalEntry.col.ifIndex.type.len.bytes
	{"1.3.6.1.2.1.4.34.1.", 1, "addr"},      // ipAddressEntry.col.type.len.bytes
	{"1.0.8802.1.1.2.1.4.2.1.", 4, "addr"},  // lldpRemManAddrEntry.col.time.port.index.subtype.len.bytes
	{"1.0.8802.1.1.2.1.3.8.1.", 1, "addr"},  // lldpLocManAddrEntry.col.subtype.len.bytes
}

var (
	reIPv4    = regexp.MustCompile(`\b(\d{1,3})\.(\d{1,3})\.(\d{1,3})\.(\d{1,3})\b`)
	reMACText = regexp.MustCompile(`(?i)\b([0-9a-f]{2})[:-]([0-9a-f]{2})[:-]([0-9a-f]{2})[:-]([0-9a-f]{2})[:-]([0-9a-f]{2})[:-]([0-9a-f]{2})\b`)
	reMACDot  = regexp.MustCompile(`(?i)\b([0-9a-f]{4})\.([0-9a-f]{4})\.([0-9a-f]{4})\b`)
	reIfName  = regexp.MustCompile(`^[A-Za-z][A-Za-z -]*\d+([/:.]\d+)*$`)
)

// Vars anonymises one context's variables.
func (a *Anonymiser) Vars(vs []Var) []Var {
	out := make([]Var, 0, len(vs))
	for _, v := range vs {
		v.OID = a.index(v.OID)
		v = a.value(v)
		out = append(out, v)
	}
	// Names may recur inside other text (a description naming a device).
	for i := range out {
		if !out[i].IsNum && out[i].ObjID == "" && plainText(out[i].Bytes) {
			out[i].Bytes = []byte(a.scrub(string(out[i].Bytes)))
		}
	}
	return out
}

// Recording anonymises every context and marks the header.
func (a *Anonymiser) Recording(r *Recording) {
	for c, vs := range r.Contexts {
		r.Contexts[c] = a.Vars(vs)
	}
	for i := range r.Header {
		if r.Header[i][0] == "device" || r.Header[i][0] == "address" {
			r.Header[i][1] = a.scrub(r.Header[i][1])
		}
	}
	r.Set("anonymised", "yes")
}

func hasAnyPrefix(s string, ps []string) bool {
	for _, p := range ps {
		if strings.HasPrefix(s, p) {
			return true
		}
	}
	return false
}

func (a *Anonymiser) value(v Var) Var {
	switch {
	case v.Tag == 64 && len(v.Bytes) == 4:
		v.Bytes = a.ip(v.Bytes)
	case hasAnyPrefix(v.OID, anonMAC) && len(v.Bytes) == 6:
		v.Bytes = a.mac(v.Bytes)
	case hasAnyPrefix(v.OID, anonMAC) && len(v.Bytes) == 8:
		// A bridge id: two octets of priority, then the MAC.
		v.Bytes = append(append([]byte(nil), v.Bytes[:2]...), a.mac(v.Bytes[2:])...)
	case hasAnyPrefix(v.OID, anonMAC) && len(v.Bytes) == 5 && v.Bytes[0] == 1:
		// An LLDP chassis or port id of subtype network address: IPv4.
		v.Bytes = append([]byte{1}, a.ip(v.Bytes[1:])...)
	case hasAnyPrefix(v.OID, anonBinAddr) && len(v.Bytes) == 4:
		v.Bytes = a.ip(v.Bytes)
	case hasAnyPrefix(v.OID, anonPortID) && len(v.Bytes) > 0 && plainText(v.Bytes):
		// A port id in text: an interface name says nothing about anyone.
		if !reIfName.MatchString(string(v.Bytes)) {
			v.Bytes = []byte(a.name("portid", string(v.Bytes)))
		}
	case hasAnyPrefix(v.OID, anonMAC) && len(v.Bytes) > 0 && plainText(v.Bytes):
		// A chassis id in text (a local name): a device name.
		v.Bytes = []byte(a.name("device", string(v.Bytes)))
	}
	for p, kind := range anonText {
		if strings.HasPrefix(v.OID, p) && len(v.Bytes) > 0 {
			s := string(v.Bytes)
			switch {
			case kind == "vlan" && a.KeepVLANs:
			case kind == "vlan":
				v.Bytes = []byte("vlan-" + lastArc(v.OID))
			case kind == "portdesc" && reIfName.MatchString(s):
				// An interface name ("Gi1/0/14") says nothing about anyone.
			case kind == "port":
				v.Bytes = []byte("port " + lastArc(v.OID))
			default:
				v.Bytes = []byte(a.name(kind, s))
			}
		}
	}
	return v
}

func lastArc(oid string) string {
	if i := strings.LastIndexByte(oid, '.'); i >= 0 {
		return oid[i+1:]
	}
	return oid
}

// index rewrites a MAC or address inside a table's index.
func (a *Anonymiser) index(oid string) string {
	for _, ix := range anonIndexes {
		rest, ok := strings.CutPrefix(oid, ix.prefix)
		if !ok {
			continue
		}
		arcs := strings.Split(rest, ".")
		if len(arcs) <= ix.skip {
			return oid
		}
		head, tail := arcs[:ix.skip], arcs[ix.skip:]
		nums, ok := atois(tail)
		if !ok {
			return oid
		}
		switch ix.kind {
		case "mac":
			if len(nums) != 6 {
				return oid
			}
			copy(nums, toInts(a.mac(toBytes(nums))))
		case "ip4":
			if len(nums) != 4 {
				return oid
			}
			copy(nums, toInts(a.ip(toBytes(nums))))
		case "addr":
			// type (1 IPv4, 2 IPv6), then the length, then the octets.
			if len(nums) < 2 || nums[1] != len(nums)-2 {
				return oid
			}
			if nums[1] == 4 || nums[1] == 16 {
				copy(nums[2:], toInts(a.ip(toBytes(nums[2:]))))
			}
		}
		return ix.prefix + strings.Join(append(head, itoas(nums)...), ".")
	}
	return oid
}

func atois(ss []string) ([]int, bool) {
	out := make([]int, len(ss))
	for i, s := range ss {
		n, err := strconv.Atoi(s)
		if err != nil {
			return nil, false
		}
		out[i] = n
	}
	return out, true
}

func itoas(ns []int) []string {
	out := make([]string, len(ns))
	for i, n := range ns {
		out[i] = strconv.Itoa(n)
	}
	return out
}

func toBytes(ns []int) []byte {
	b := make([]byte, len(ns))
	for i, n := range ns {
		b[i] = byte(n)
	}
	return b
}

func toInts(b []byte) []int {
	out := make([]int, len(b))
	for i, c := range b {
		out[i] = int(c)
	}
	return out
}

func (a *Anonymiser) mac(m []byte) []byte {
	if len(m) != 6 {
		return m
	}
	key := string(m)
	if r, ok := a.macs[key]; ok {
		return r
	}
	if allSame(m, 0) || allSame(m, 0xff) {
		return m
	}
	h := hmac.New(sha256.New, a.key)
	h.Write(m)
	sum := h.Sum(nil)
	r := []byte{m[0], m[1], m[2], sum[0], sum[1], sum[2]}
	a.macs[key] = r
	return r
}

func allSame(b []byte, c byte) bool {
	for _, x := range b {
		if x != c {
			return false
		}
	}
	return true
}

// ip renumbers an address: IPv4 per /24 into 10.x.y.0/24 (host part
// kept), IPv6 per /64 into fd00:0:0:n::/64 (interface id from the key).
// Loopback, unspecified, link-local and multicast stay as they are.
func (a *Anonymiser) ip(b []byte) []byte {
	addr, ok := netip.AddrFromSlice(b)
	if !ok || addr.IsLoopback() || addr.IsUnspecified() || addr.IsMulticast() || addr.IsLinkLocalUnicast() || addr == netip.AddrFrom4([4]byte{255, 255, 255, 255}) {
		return b
	}
	if addr.Is4() {
		var net [3]byte
		copy(net[:], b[:3])
		r, ok := a.nets4[net]
		if !ok {
			n := len(a.nets4) + 1
			r = [3]byte{10, byte(n >> 8), byte(n)}
			a.nets4[net] = r
		}
		return []byte{r[0], r[1], r[2], b[3]}
	}
	var net [8]byte
	copy(net[:], b[:8])
	n, ok := a.nets6[net]
	if !ok {
		n = len(a.nets6) + 1
		a.nets6[net] = n
	}
	h := hmac.New(sha256.New, a.key)
	h.Write(b)
	sum := h.Sum(nil)
	out := make([]byte, 16)
	out[0] = 0xfd
	out[6], out[7] = byte(n>>8), byte(n)
	copy(out[8:], sum[:8])
	return out
}

func (a *Anonymiser) name(kind, s string) string {
	if s == "" {
		return s
	}
	key := kind + "\x00" + s
	if r, ok := a.names[key]; ok {
		return r
	}
	a.n[kind]++
	var r string
	switch kind {
	case "contact":
		r = "netops@example.org"
	case "location":
		r = fmt.Sprintf("site %d", a.n[kind])
	case "serial":
		r = fmt.Sprintf("SN%06d", a.n[kind])
	case "portdesc":
		r = fmt.Sprintf("port description %d", a.n[kind])
	case "portid":
		r = fmt.Sprintf("port-%d", a.n[kind])
	default:
		r = fmt.Sprintf("%s-%d", kind, a.n[kind])
	}
	a.names[key] = r
	// A device name is replaced wherever it appears in other text.
	if kind == "device" {
		a.names["device-text\x00"+s] = r
	}
	return r
}

// scrub replaces addresses, MACs and the device names already seen
// inside free text (descriptions, sysDescr).
func (a *Anonymiser) scrub(s string) string {
	s = reIPv4.ReplaceAllStringFunc(s, func(m string) string {
		addr, err := netip.ParseAddr(m)
		if err != nil || !addr.Is4() {
			return m
		}
		r, _ := netip.AddrFromSlice(a.ip(addr.AsSlice()))
		return r.String()
	})
	s = reMACText.ReplaceAllStringFunc(s, func(m string) string {
		sep := m[2:3]
		b, err := parseHexBytes(strings.NewReplacer(":", "", "-", "").Replace(m))
		if err != nil {
			return m
		}
		r := a.mac(b)
		parts := make([]string, 6)
		for i, c := range r {
			parts[i] = fmt.Sprintf("%02x", c)
		}
		return strings.Join(parts, sep)
	})
	s = reMACDot.ReplaceAllStringFunc(s, func(m string) string {
		b, err := parseHexBytes(strings.ReplaceAll(m, ".", ""))
		if err != nil {
			return m
		}
		r := a.mac(b)
		return fmt.Sprintf("%02x%02x.%02x%02x.%02x%02x", r[0], r[1], r[2], r[3], r[4], r[5])
	})
	for k, r := range a.names {
		if orig, ok := strings.CutPrefix(k, "device-text\x00"); ok && len(orig) >= 3 {
			s = strings.ReplaceAll(s, orig, r)
		}
	}
	return s
}

func parseHexBytes(s string) ([]byte, error) {
	if len(s)%2 != 0 {
		return nil, fmt.Errorf("odd length")
	}
	out := make([]byte, len(s)/2)
	for i := range out {
		n, err := strconv.ParseUint(s[2*i:2*i+2], 16, 8)
		if err != nil {
			return nil, err
		}
		out[i] = byte(n)
	}
	return out, nil
}
