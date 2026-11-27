// Package intel keeps network intelligence on the node: where addresses
// are (country), who runs them (autonomous system), which service they
// belong to (cloud and SaaS ranges), and which are known to be hostile
// (threat lists of addresses, domains and URLs).
//
// Every source, whatever its vendor or format, is turned by an importer
// into the same Record. Records are stored locally per source and updated
// with conditional requests at the source's pace; lookups never leave the
// node. The packet filter, the DNS resolver, the IPS and the flow view all
// read the same records.
package intel

import (
	"fmt"
	"net/netip"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Type is what a record's value is.
type Type string

const (
	Network Type = "net"    // an address or a network, as a prefix
	Domain  Type = "domain" // a DNS name and everything below it
	URL     Type = "url"
	SHA256  Type = "sha256" // a file's hash
	ASNum   Type = "asn"    // an autonomous system, by number: facts about a network, not addresses
	// Meta is no record: what a file says about itself (when it was
	// built, its sync token), which the store keeps on the source's status
	// (ADR 0032, E2). An importer emits it with Extra.
	Meta Type = "meta"
)

// Category is what a hostile record is known for. The vocabulary is fixed
// so that every source's records can be selected the same way.
type Category string

// Categories, from the most to the least specific.
var Categories = []Category{
	"c2",         // command and control of malware
	"malware",    // malware distribution
	"phishing",   // credential theft
	"botnet",     // infected hosts
	"attacker",   // hosts that attack (exploits, brute force, hijacked networks)
	"scanner",    // hosts that scan
	"spam",       // spam sources
	"tor",        // Tor exit nodes
	"anonymizer", // open proxies and VPN services
	"cryptomining",
	"ads",
	"tracking",
	"adult",
	"gambling",
	"other",
}

// ValidCategory reports whether c is in the vocabulary.
func ValidCategory(c Category) bool { return slices.Contains(Categories, c) }

// Attrs are the facets of a record. A source fills those it knows.
type Attrs struct {
	Country    string   `json:"cc,omitempty"`   // ISO 3166-1 alpha-2, upper case
	ASN        uint32   `json:"asn,omitempty"`  // autonomous system number
	Org        string   `json:"org,omitempty"`  // the organisation behind the ASN or range
	Service    string   `json:"svc,omitempty"`  // provider[/service], lower case: aws/s3, microsoft365/exchange
	Region     string   `json:"rg,omitempty"`   // the provider's region
	Category   Category `json:"cat,omitempty"`  // for hostile records
	Confidence uint8    `json:"conf,omitempty"` // 1..100; 0 means not stated
	Tags       []string `json:"tags,omitempty"`
}

// Record is one piece of intelligence in the form every importer emits.
// Besides the facets the index uses, it keeps what the source says about
// the entry (ADR 0032, E2): the malware family, when the source first
// listed it, its status there, and a few more of the source's fields.
type Record struct {
	Type  Type   `json:"t"`
	Value string `json:"v"`
	Attrs
	Family      string            `json:"fam,omitempty"`
	FirstListed string            `json:"first,omitempty"` // as the source writes it, normalised to RFC 3339 where it can be read
	Status      string            `json:"st,omitempty"`    // the source's status of the entry, such as online
	Extra       map[string]string `json:"x,omitempty"`
}

// Bounds of what a record keeps from its source.
const (
	maxExtra      = 8
	maxExtraKey   = 32
	maxExtraValue = 128
)

// boundExtra keeps at most maxExtra fields, each cut to its bounds, the
// first by name: the source's own fields never grow a record without end.
func boundExtra(x map[string]string) map[string]string {
	if len(x) == 0 {
		return nil
	}
	keys := make([]string, 0, len(x))
	for k := range x {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	out := map[string]string{}
	for _, k := range keys {
		v := strings.TrimSpace(x[k])
		if v == "" || k == "" || len(k) > maxExtraKey {
			continue
		}
		if len(out) == maxExtra {
			break
		}
		if len(v) > maxExtraValue {
			v = v[:maxExtraValue]
		}
		out[k] = v
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// listedAt reads the dates sources write (RFC 3339, "2006-01-02 15:04:05",
// a date) into RFC 3339; what it cannot read stays as written.
func listedAt(s string) string {
	s = strings.TrimSpace(s)
	for _, layout := range []string{time.RFC3339Nano, "2006-01-02 15:04:05", "2006-01-02T15:04:05", "2006-01-02"} {
		if t, err := time.Parse(layout, s); err == nil {
			return t.UTC().Format(time.RFC3339)
		}
	}
	if len(s) > maxExtraValue {
		s = s[:maxExtraValue]
	}
	return s
}

// Normalize brings a record into its canonical form: networks as masked
// prefixes (an address as /32 or /128), domains and services in lower case
// without a trailing dot, countries in upper case. It rejects what is not
// valid.
func (r *Record) Normalize() error {
	switch r.Type {
	case Network:
		p, err := ParsePrefix(r.Value)
		if err != nil {
			return err
		}
		r.Value = p.String()
	case Domain:
		d, ok := NormalizeDomain(r.Value)
		if !ok {
			return fmt.Errorf("intel: %q is not a domain", r.Value)
		}
		r.Value = d
	case URL:
		if !strings.HasPrefix(r.Value, "http://") && !strings.HasPrefix(r.Value, "https://") {
			return fmt.Errorf("intel: %q is not a URL", r.Value)
		}
	case ASNum:
		n, err := strconv.ParseUint(strings.TrimPrefix(strings.ToUpper(strings.TrimSpace(r.Value)), "AS"), 10, 32)
		if err != nil || n == 0 {
			return fmt.Errorf("intel: %q is not an AS number", r.Value)
		}
		r.Value = strconv.FormatUint(n, 10)
		r.ASN = uint32(n)
	case SHA256:
		v := strings.ToLower(r.Value)
		if len(v) != 64 || strings.Trim(v, "0123456789abcdef") != "" {
			return fmt.Errorf("intel: %q is not a SHA-256", r.Value)
		}
		r.Value = v
	default:
		return fmt.Errorf("intel: unknown record type %q", r.Type)
	}
	r.Country = strings.ToUpper(strings.TrimSpace(r.Country))
	if len(r.Country) != 2 && r.Country != "" {
		r.Country = "" // "ZZ"-style placeholders and names are no country
	}
	if r.Country == "ZZ" || r.Country == "--" {
		r.Country = ""
	}
	r.Service = strings.ToLower(strings.TrimSpace(r.Service))
	r.Region = strings.ToLower(strings.TrimSpace(r.Region))
	if r.Category != "" && !ValidCategory(r.Category) {
		return fmt.Errorf("intel: unknown category %q", r.Category)
	}
	if r.Confidence > 100 {
		r.Confidence = 100
	}
	if len(r.Tags) > 1 {
		sort.Strings(r.Tags)
		r.Tags = slices.Compact(r.Tags)
	}
	r.Family = strings.ToLower(strings.TrimSpace(r.Family))
	if len(r.Family) > maxExtraValue {
		r.Family = r.Family[:maxExtraValue]
	}
	r.Status = strings.ToLower(strings.TrimSpace(r.Status))
	if len(r.Status) > maxExtraKey {
		r.Status = r.Status[:maxExtraKey]
	}
	if r.FirstListed != "" {
		r.FirstListed = listedAt(r.FirstListed)
	}
	r.Extra = boundExtra(r.Extra)
	return nil
}

// ParsePrefix reads an address or a network into a masked prefix.
func ParsePrefix(s string) (netip.Prefix, error) {
	s = strings.TrimSpace(s)
	if strings.Contains(s, "/") {
		p, err := netip.ParsePrefix(s)
		if err != nil {
			return netip.Prefix{}, fmt.Errorf("intel: %q is not a network", s)
		}
		if p.Addr().Is4In6() {
			p = netip.PrefixFrom(p.Addr().Unmap(), p.Bits()-96)
		}
		return p.Masked(), nil
	}
	a, err := netip.ParseAddr(s)
	if err != nil {
		return netip.Prefix{}, fmt.Errorf("intel: %q is not an address", s)
	}
	a = a.Unmap().WithZone("")
	return netip.PrefixFrom(a, a.BitLen()), nil
}

// NormalizeDomain lower-cases a DNS name and drops a trailing dot and a
// leading "*." (a record for a domain covers its subdomains anyway).
func NormalizeDomain(s string) (string, bool) {
	d := strings.TrimSuffix(strings.ToLower(strings.TrimSpace(s)), ".")
	d = strings.TrimPrefix(d, "*.")
	if d == "" || len(d) > 253 || !strings.Contains(d, ".") {
		return "", false
	}
	for _, label := range strings.Split(d, ".") {
		if label == "" || len(label) > 63 {
			return "", false
		}
		for _, c := range label {
			if !(c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '-' || c == '_') {
				return "", false
			}
		}
	}
	if _, err := netip.ParseAddr(d); err == nil {
		return "", false // an address is no domain
	}
	return d, true
}
