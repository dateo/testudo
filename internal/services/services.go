// Package services names L4 ports (ADR 0016): a small curated overlay of
// the protocols that carry most traffic, with friendly names and whether
// they are encrypted, over the IANA Service Name and Port Number Registry
// (embedded, rebuilt by go generate). The overlay is also the
// catalogue rules may name (service groups render its entries into
// ports); the registry only names what is seen. Precedence where a port
// is named: the model's services, then the overlay, then IANA.
package services

//go:generate go run ./ianagen -out iana.tsv.gz

import (
	"bufio"
	"bytes"
	"compress/gzip"
	_ "embed"
	"sort"
	"strconv"
	"strings"
	"sync"
)

// portKey combines proto and port for the map lookup.
type portKey struct {
	proto string // "tcp" or "udp"
	port  uint16
}

// catalog is the in-memory lookup table. Lower-case proto for normalisation.
var catalog = map[portKey]Service{
	// Well-known and high-traffic services.
	{"tcp", 22}:    {"SSH", true},
	{"tcp", 23}:    {"Telnet", false},
	{"tcp", 25}:    {"SMTP", false},
	{"tcp", 53}:    {"DNS", false},
	{"udp", 53}:    {"DNS", false},
	{"tcp", 67}:    {"DHCP", false},
	{"udp", 67}:    {"DHCP", false},
	{"udp", 68}:    {"DHCP", false},
	{"tcp", 80}:    {"HTTP", false},
	{"udp", 123}:   {"NTP", false},
	{"tcp", 143}:   {"IMAP", false},
	{"tcp", 161}:   {"SNMP", false},
	{"udp", 161}:   {"SNMP", false},
	{"tcp", 389}:   {"LDAP", false},
	{"tcp", 443}:   {"HTTPS", true},
	{"udp", 443}:   {"QUIC", true},
	{"tcp", 445}:   {"SMB", true},
	{"tcp", 465}:   {"SMTPS", true},
	{"udp", 514}:   {"Syslog", false},
	{"tcp", 587}:   {"SMTP-Sub", true},
	{"tcp", 636}:   {"LDAPS", true},
	{"tcp", 993}:   {"IMAPS", true},
	{"tcp", 995}:   {"POP3S", true},
	{"tcp", 1080}:  {"SOCKS", false},
	{"tcp", 1194}:  {"OpenVPN", true},
	{"udp", 1194}:  {"OpenVPN", true},
	{"udp", 1701}:  {"L2TP", false},
	{"tcp", 1723}:  {"PPTP", false},
	{"tcp", 1812}:  {"RADIUS-Auth", false},
	{"udp", 1812}:  {"RADIUS-Auth", false},
	{"tcp", 2049}:  {"NFS", false},
	{"tcp", 2375}:  {"Docker", false},
	{"tcp", 2376}:  {"Docker-TLS", true},
	{"tcp", 3000}:  {"Grafana", false},
	{"tcp", 3306}:  {"MySQL", false},
	{"tcp", 3389}:  {"RDP", true},
	{"tcp", 4789}:  {"VXLAN", false},
	{"udp", 4789}:  {"VXLAN", false},
	{"udp", 5060}:  {"SIP", false},
	{"tcp", 5060}:  {"SIP", false},
	{"udp", 5353}:  {"mDNS", false},
	{"tcp", 5432}:  {"PostgreSQL", false},
	{"tcp", 5601}:  {"Kibana", false},
	{"tcp", 6379}:  {"Redis", false},
	{"tcp", 8080}:  {"HTTP-Alt", false},
	{"tcp", 8443}:  {"HTTPS-Alt", true},
	{"tcp", 8086}:  {"InfluxDB", false},
	{"tcp", 9090}:  {"Prometheus", false},
	{"tcp", 9092}:  {"Kafka", false},
	{"tcp", 9200}:  {"Elastic", false},
	{"tcp", 9418}:  {"Git", false},
	{"udp", 51820}: {"WireGuard", true},
	{"udp", 51821}: {"WireGuard", true},
}

// Service holds metadata about a known port assignment.
type Service struct {
	Name      string // canonical short name
	Encrypted bool   // hint for the TUI to colour traffic
}

// Lookup returns service metadata for a port, or zero-value when unknown:
// the overlay's, else the IANA registry's. proto is case-insensitive;
// only tcp/udp are recognised.
func Lookup(proto string, port uint16) Service {
	k := portKey{strings.ToLower(proto), port}
	if svc, ok := catalog[k]; ok {
		return svc
	}
	reg := registry()
	if e, ok := reg.single[k]; ok {
		return Service{Name: e.Name}
	}
	for _, e := range reg.ranges {
		if e.Proto == k.proto && port >= e.Port && port <= e.To {
			return Service{Name: e.Name}
		}
	}
	return Service{}
}

//go:embed iana.tsv.gz
var ianaTable []byte

type ianaIndex struct {
	single map[portKey]Entry
	ranges []Entry
	all    []Entry
	header string
}

var (
	ianaOnce sync.Once
	iana     ianaIndex
)

// registry reads the embedded IANA table once.
func registry() *ianaIndex {
	ianaOnce.Do(func() {
		iana.single = map[portKey]Entry{}
		zr, err := gzip.NewReader(bytes.NewReader(ianaTable))
		if err != nil {
			return
		}
		sc := bufio.NewScanner(zr)
		var head []string
		for sc.Scan() {
			line := sc.Text()
			if strings.HasPrefix(line, "# ") {
				head = append(head, strings.TrimPrefix(line, "# "))
				continue
			}
			f := strings.Split(line, "\t")
			if len(f) < 4 {
				continue
			}
			a, err1 := strconv.Atoi(f[1])
			b, err2 := strconv.Atoi(f[2])
			if err1 != nil || err2 != nil {
				continue
			}
			e := Entry{Proto: f[0], Port: uint16(a), To: uint16(b), Name: f[3], Source: "iana"}
			if len(f) > 4 {
				e.Description = f[4]
			}
			iana.all = append(iana.all, e)
			if a == b {
				iana.single[portKey{e.Proto, e.Port}] = e
			} else {
				iana.ranges = append(iana.ranges, e)
			}
		}
		iana.header = strings.Join(head, "; ")
	})
	return &iana
}

// Registry lists the IANA assignments, by port, and says where they come
// from and when they were read.
func Registry() (entries []Entry, about string) {
	r := registry()
	return r.all, r.header
}

// Name is a convenience that returns the service name or an empty string.
func Name(proto string, port uint16) string {
	return Lookup(proto, port).Name
}

// IsEncrypted reports whether the well-known service on (proto, port) is
// known to use encryption at the application layer (HTTPS, SSH, SMB, etc).
func IsEncrypted(proto string, port uint16) bool {
	return Lookup(proto, port).Encrypted
}

// Entry is one service of the catalogue.
type Entry struct {
	Proto string `json:"proto"`
	Port  uint16 `json:"port"`
	// To is the last port of a range; equal to Port or empty for one.
	To          uint16 `json:"to,omitempty"`
	Name        string `json:"name"`
	Encrypted   bool   `json:"encrypted,omitempty"`
	Description string `json:"description,omitempty"`
	// Source is "built-in" (the overlay) or "iana".
	Source string `json:"source"`
}

// Catalog lists the built-in services, by name, then port and protocol.
func Catalog() []Entry {
	out := make([]Entry, 0, len(catalog))
	for k, v := range catalog {
		out = append(out, Entry{Proto: k.proto, Port: k.port, Name: v.Name, Encrypted: v.Encrypted, Source: "built-in"})
	}
	sort.Slice(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if a.Name != b.Name {
			return a.Name < b.Name
		}
		if a.Port != b.Port {
			return a.Port < b.Port
		}
		return a.Proto < b.Proto
	})
	return out
}
