package intel

import (
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/netip"
	"strconv"
	"strings"
	"time"

	"github.com/oschwald/maxminddb-golang"
)

// The formats. Each is a small parser; a new vendor's format is a new
// entry here, and everything after the import stays the same.

func init() {
	register(Importer{Name: "addresses", Kind: KindThreat, Refresh: time.Hour, MinRefresh: 5 * time.Minute,
		Doc: "One address or network per line; # and ; start comments (FireHOL, Feodo Tracker, Tor exit list, ET compromised, CINS)",
		Parse: func(r io.Reader, emit func(Record) error) error {
			t := &tolerant{emit: emit}
			if err := lines(r, true, func(_ int, line string) error {
				f := strings.Fields(line)[0]
				return t.add(Record{Type: Network, Value: f}, line)
			}); err != nil {
				return err
			}
			return t.done()
		}})
	register(Importer{Name: "domains", Kind: KindThreat, Refresh: time.Hour, MinRefresh: 5 * time.Minute,
		Doc: "One domain per line, hosts-file lines (0.0.0.0 name) or adblock lines (||name^)",
		Parse: func(r io.Reader, emit func(Record) error) error {
			t := &tolerant{emit: emit}
			if err := lines(r, false, func(_ int, line string) error {
				f := strings.Fields(line)
				if strings.HasPrefix(line, "!") || strings.HasPrefix(line, "[") {
					return nil // adblock comments and headers
				}
				names := f[:1]
				if _, err := netip.ParseAddr(f[0]); err == nil { // a hosts-file line
					names = f[1:]
				}
				for _, n := range names {
					n = strings.TrimSuffix(strings.TrimPrefix(n, "||"), "^")
					switch n {
					case "localhost", "localhost.localdomain", "local", "broadcasthost", "ip6-localhost", "ip6-loopback", "0.0.0.0":
						continue
					}
					if err := t.add(Record{Type: Domain, Value: n}, line); err != nil {
						return err
					}
				}
				return nil
			}); err != nil {
				return err
			}
			return t.done()
		}})
	register(Importer{Name: "urls", Kind: KindThreat, Refresh: time.Hour, MinRefresh: 5 * time.Minute,
		Doc: "One URL per line (URLhaus, OpenPhish)",
		Parse: func(r io.Reader, emit func(Record) error) error {
			t := &tolerant{emit: emit}
			if err := lines(r, false, func(_ int, line string) error {
				return t.add(Record{Type: URL, Value: strings.Fields(line)[0]}, line)
			}); err != nil {
				return err
			}
			return t.done()
		}})
	register(Importer{Name: "spamhaus-drop", Kind: KindThreat, Refresh: 12 * time.Hour, MinRefresh: time.Hour,
		Doc: "Spamhaus DROP in its JSON lines form (drop_v4.json and drop_v6.json)",
		Parse: func(r io.Reader, emit func(Record) error) error {
			t := &tolerant{emit: emit}
			if err := lines(r, false, func(_ int, line string) error {
				var v struct {
					CIDR      string `json:"cidr"`
					SBLID     string `json:"sblid"`
					RIR       string `json:"rir"`
					Type      string `json:"type"`
					Timestamp int64  `json:"timestamp"`
					Copyright string `json:"copyright"`
					Terms     string `json:"terms"`
				}
				if err := json.Unmarshal([]byte(line), &v); err != nil {
					return nil
				}
				if v.Type == "metadata" {
					// The file's own line: when Spamhaus built it, and its terms.
					m := map[string]string{"copyright": v.Copyright, "terms": v.Terms}
					if v.Timestamp > 0 {
						m["built"] = time.Unix(v.Timestamp, 0).UTC().Format(time.RFC3339)
					}
					return emit(Record{Type: Meta, Extra: m})
				}
				rec := Record{Type: Network, Value: v.CIDR}
				if v.SBLID != "" {
					rec.Tags = []string{strings.ToLower(v.SBLID)}
				}
				if v.RIR != "" {
					rec.Extra = map[string]string{"rir": v.RIR}
				}
				return t.add(rec, line)
			}); err != nil {
				return err
			}
			return t.done()
		}})
	register(Importer{Name: "feodo-json", Kind: KindThreat, Refresh: time.Hour, MinRefresh: 5 * time.Minute,
		Doc:   "Feodo Tracker's botnet C2 blocklist as JSON (ipblocklist.json): each address with its malware family, port, status and first seen",
		Parse: parseFeodo})
	register(Importer{Name: "dbip-country-csv", Kind: KindGeo, Member: ".csv", Refresh: 7 * 24 * time.Hour, MinRefresh: 24 * time.Hour,
		Doc: "DB-IP's country CSV (start,end,country), such as the free IP to Country Lite (CC BY 4.0)",
		Parse: func(r io.Reader, emit func(Record) error) error {
			return csvRanges(r, 3, func(f []string, rec *Record) { rec.Country = f[2] }, emit)
		}})
	register(Importer{Name: "dbip-asn-csv", Kind: KindASN, Member: ".csv", Refresh: 7 * 24 * time.Hour, MinRefresh: 24 * time.Hour,
		Doc: "DB-IP's ASN CSV (start,end,asn,organisation), such as the free IP to ASN Lite (CC BY 4.0)",
		Parse: func(r io.Reader, emit func(Record) error) error {
			return csvRanges(r, 4, func(f []string, rec *Record) {
				n, _ := strconv.ParseUint(f[2], 10, 32)
				rec.ASN, rec.Org = uint32(n), f[3]
			}, emit)
		}})
	register(Importer{Name: "iptoasn", Kind: KindASN, Refresh: 24 * time.Hour, MinRefresh: 6 * time.Hour,
		Doc: "iptoasn.com's TSV (start, end, ASN, country, description), public domain (PDDL)",
		Parse: func(r io.Reader, emit func(Record) error) error {
			t := &tolerant{emit: emit}
			if err := lines(r, false, func(_ int, line string) error {
				f := strings.Split(line, "\t")
				if len(f) < 5 {
					t.bad++
					return t.check()
				}
				n, _ := strconv.ParseUint(f[2], 10, 32)
				if n == 0 {
					return nil // "Not routed"
				}
				return ranged(t, f[0], f[1], Attrs{ASN: uint32(n), Country: f[3], Org: f[4]}, line)
			}); err != nil {
				return err
			}
			return t.done()
		}})
	register(Importer{Name: "mmdb", Kind: KindGeo, Member: ".mmdb", Refresh: 7 * 24 * time.Hour, MinRefresh: 24 * time.Hour,
		Doc:   "A MaxMind DB file: MaxMind GeoLite2 and GeoIP2 country and ASN, DB-IP Lite, IPinfo Lite",
		Parse: parseMMDB})
	register(Importer{Name: "aws", Kind: KindService, Refresh: 24 * time.Hour, MinRefresh: time.Hour,
		Doc: "Amazon Web Services' ip-ranges.json", Parse: parseAWS})
	register(Importer{Name: "gcp", Kind: KindService, Refresh: 24 * time.Hour, MinRefresh: time.Hour,
		Doc: "Google's cloud.json and goog.json", Parse: parseGCP})
	register(Importer{Name: "azure", Kind: KindService, Refresh: 7 * 24 * time.Hour, MinRefresh: 24 * time.Hour,
		Doc: "Microsoft Azure's service tags (ServiceTags_Public JSON)", Parse: parseAzure})
	register(Importer{Name: "m365", Kind: KindService, Refresh: 24 * time.Hour, MinRefresh: time.Hour,
		Doc: "Microsoft 365 endpoints (endpoints.office.com JSON): networks and domains per service area", Parse: parseM365})
	register(Importer{Name: "github", Kind: KindService, Refresh: 24 * time.Hour, MinRefresh: 6 * time.Hour,
		Doc: "GitHub's meta API (api.github.com/meta)", Parse: parseGitHub})
	register(Importer{Name: "fastly", Kind: KindService, Refresh: 24 * time.Hour, MinRefresh: time.Hour,
		Doc: "Fastly's public-ip-list", Parse: parseFastly})
}

// ranged emits the prefixes of an address range with the given facets.
func ranged(t *tolerant, from, to string, a Attrs, raw string) error {
	lo, err1 := netip.ParseAddr(strings.TrimSpace(from))
	hi, err2 := netip.ParseAddr(strings.TrimSpace(to))
	ps := RangePrefixes(lo, hi)
	if err1 != nil || err2 != nil || len(ps) == 0 {
		t.bad++
		if t.firstBad == "" {
			t.firstBad = raw
		}
		return t.check()
	}
	for _, p := range ps {
		if err := t.add(Record{Type: Network, Value: p.String(), Attrs: a}, raw); err != nil {
			return err
		}
	}
	return nil
}

func csvRanges(r io.Reader, fields int, fill func([]string, *Record), emit func(Record) error) error {
	cr := csv.NewReader(r)
	cr.FieldsPerRecord = -1
	cr.ReuseRecord = true
	t := &tolerant{emit: emit}
	for {
		f, err := cr.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return fmt.Errorf("intel: %w", err)
		}
		if len(f) < fields {
			t.bad++
			if err := t.check(); err != nil {
				return err
			}
			continue
		}
		var rec Record
		fill(f, &rec)
		if err := ranged(t, f[0], f[1], rec.Attrs, strings.Join(f, ",")); err != nil {
			return err
		}
	}
	return t.done()
}

// mmdbRecord holds the fields of MaxMind's, DB-IP's and IPinfo's
// databases.
type mmdbRecord struct {
	Country struct {
		ISO string `maxminddb:"iso_code"`
	} `maxminddb:"country"`
	Registered struct {
		ISO string `maxminddb:"iso_code"`
	} `maxminddb:"registered_country"`
	ASN         uint32 `maxminddb:"autonomous_system_number"`
	ASOrg       string `maxminddb:"autonomous_system_organization"`
	CountryCode string `maxminddb:"country_code"` // IPinfo
	IPinfoASN   string `maxminddb:"asn"`          // IPinfo: "AS13335"
	ASName      string `maxminddb:"as_name"`      // IPinfo
	// Hosting flags of licensed databases (ADR 0032, E5): MaxMind's
	// anonymous IP and insights traits, IPinfo's privacy data.
	HostingProvider bool `maxminddb:"is_hosting_provider"`
	Traits          struct {
		HostingProvider bool `maxminddb:"is_hosting_provider"`
	} `maxminddb:"traits"`
	Hosting bool `maxminddb:"hosting"`
}

func parseMMDB(r io.Reader, emit func(Record) error) error {
	raw, err := io.ReadAll(r)
	if err != nil {
		return err
	}
	db, err := maxminddb.FromBytes(raw)
	if err != nil {
		return fmt.Errorf("intel: not a MaxMind DB file: %w", err)
	}
	defer db.Close()
	t := &tolerant{emit: emit}
	nets := db.Networks(maxminddb.SkipAliasedNetworks)
	for nets.Next() {
		var rec mmdbRecord
		n, err := nets.Network(&rec)
		if err != nil {
			return fmt.Errorf("intel: %w", err)
		}
		a := Attrs{Country: rec.Country.ISO, ASN: rec.ASN, Org: rec.ASOrg}
		if rec.HostingProvider || rec.Traits.HostingProvider || rec.Hosting {
			a.Tags = []string{"hosting"}
		}
		if a.Country == "" {
			a.Country = rec.Registered.ISO
		}
		if a.Country == "" {
			a.Country = rec.CountryCode
		}
		if a.ASN == 0 && strings.HasPrefix(rec.IPinfoASN, "AS") {
			v, _ := strconv.ParseUint(rec.IPinfoASN[2:], 10, 32)
			a.ASN, a.Org = uint32(v), rec.ASName
		}
		if a.Country == "" && a.ASN == 0 && len(a.Tags) == 0 {
			continue
		}
		if err := t.add(Record{Type: Network, Value: n.String(), Attrs: a}, n.String()); err != nil {
			return err
		}
	}
	if err := nets.Err(); err != nil {
		return fmt.Errorf("intel: %w", err)
	}
	return t.done()
}

func serviceName(provider, service string) string {
	s := strings.ToLower(strings.TrimSpace(service))
	s = strings.NewReplacer(" ", "-", "_", "-", "/", "-").Replace(s)
	if s == "" || s == provider {
		return provider
	}
	return provider + "/" + s
}

func decodeJSON(r io.Reader, v any) error {
	if err := json.NewDecoder(r).Decode(v); err != nil {
		return fmt.Errorf("intel: not the expected JSON: %w", err)
	}
	return nil
}

func parseAWS(r io.Reader, emit func(Record) error) error {
	var doc struct {
		SyncToken  string `json:"syncToken"`
		CreateDate string `json:"createDate"`
		Prefixes   []struct {
			IP      string `json:"ip_prefix"`
			Region  string `json:"region"`
			Service string `json:"service"`
		} `json:"prefixes"`
		IPv6 []struct {
			IP      string `json:"ipv6_prefix"`
			Region  string `json:"region"`
			Service string `json:"service"`
		} `json:"ipv6_prefixes"`
	}
	if err := decodeJSON(r, &doc); err != nil {
		return err
	}
	t := &tolerant{emit: emit}
	// createDate is "2026-11-27-08-13-04", UTC.
	built := doc.CreateDate
	if at, err := time.Parse("2006-01-02-15-04-05", doc.CreateDate); err == nil {
		built = at.UTC().Format(time.RFC3339)
	}
	if err := emit(Record{Type: Meta, Extra: map[string]string{"sync_token": doc.SyncToken, "built": built}}); err != nil {
		return err
	}
	for _, p := range doc.Prefixes {
		if err := t.add(Record{Type: Network, Value: p.IP, Attrs: Attrs{Service: serviceName("aws", p.Service), Region: p.Region, Org: "Amazon"}}, p.IP); err != nil {
			return err
		}
	}
	for _, p := range doc.IPv6 {
		if err := t.add(Record{Type: Network, Value: p.IP, Attrs: Attrs{Service: serviceName("aws", p.Service), Region: p.Region, Org: "Amazon"}}, p.IP); err != nil {
			return err
		}
	}
	return t.done()
}

func parseGCP(r io.Reader, emit func(Record) error) error {
	var doc struct {
		SyncToken    string `json:"syncToken"`
		CreationTime string `json:"creationTime"`
		Prefixes     []struct {
			V4      string `json:"ipv4Prefix"`
			V6      string `json:"ipv6Prefix"`
			Service string `json:"service"`
			Scope   string `json:"scope"`
		} `json:"prefixes"`
	}
	if err := decodeJSON(r, &doc); err != nil {
		return err
	}
	t := &tolerant{emit: emit}
	if err := emit(Record{Type: Meta, Extra: map[string]string{"sync_token": doc.SyncToken, "built": listedAt(doc.CreationTime)}}); err != nil {
		return err
	}
	for _, p := range doc.Prefixes {
		svc := "google"
		if p.Service != "" {
			svc = serviceName("google", strings.TrimPrefix(strings.ToLower(p.Service), "google "))
		}
		for _, v := range []string{p.V4, p.V6} {
			if v == "" {
				continue
			}
			if err := t.add(Record{Type: Network, Value: v, Attrs: Attrs{Service: svc, Region: p.Scope, Org: "Google"}}, v); err != nil {
				return err
			}
		}
	}
	return t.done()
}

func parseAzure(r io.Reader, emit func(Record) error) error {
	var doc struct {
		Values []struct {
			Name       string `json:"name"`
			Properties struct {
				Region          string   `json:"region"`
				SystemService   string   `json:"systemService"`
				AddressPrefixes []string `json:"addressPrefixes"`
			} `json:"properties"`
		} `json:"values"`
	}
	if err := decodeJSON(r, &doc); err != nil {
		return err
	}
	t := &tolerant{emit: emit}
	for _, v := range doc.Values {
		svc := v.Properties.SystemService
		if svc == "" {
			svc, _, _ = strings.Cut(v.Name, ".")
		}
		for _, p := range v.Properties.AddressPrefixes {
			if err := t.add(Record{Type: Network, Value: p, Attrs: Attrs{Service: serviceName("azure", svc), Region: v.Properties.Region, Org: "Microsoft"}}, p); err != nil {
				return err
			}
		}
	}
	return t.done()
}

func parseM365(r io.Reader, emit func(Record) error) error {
	var doc []struct {
		ID          int      `json:"id"`
		ServiceArea string   `json:"serviceArea"`
		Category    string   `json:"category"` // Optimize, Allow, Default
		Required    bool     `json:"required"`
		TCPPorts    string   `json:"tcpPorts"`
		UDPPorts    string   `json:"udpPorts"`
		IPs         []string `json:"ips"`
		URLs        []string `json:"urls"`
	}
	if err := decodeJSON(r, &doc); err != nil {
		return err
	}
	t := &tolerant{emit: emit}
	for _, e := range doc {
		a := Attrs{Service: serviceName("microsoft365", e.ServiceArea), Org: "Microsoft"}
		// Microsoft's category and ports of the endpoint set (ADR 0032, E2).
		x := map[string]string{"m365_category": e.Category, "tcp_ports": e.TCPPorts, "udp_ports": e.UDPPorts}
		if e.ID > 0 {
			x["endpoint_set"] = strconv.Itoa(e.ID)
		}
		if e.Required {
			x["required"] = "true"
		}
		for _, ip := range e.IPs {
			if err := t.add(Record{Type: Network, Value: ip, Attrs: a, Extra: x}, ip); err != nil {
				return err
			}
		}
		for _, u := range e.URLs {
			if strings.Contains(strings.TrimPrefix(u, "*."), "*") {
				continue // a pattern inside a name: no domain to match
			}
			if err := t.add(Record{Type: Domain, Value: u, Attrs: a, Extra: x}, u); err != nil {
				return err
			}
		}
	}
	return t.done()
}

func parseGitHub(r io.Reader, emit func(Record) error) error {
	var doc map[string]json.RawMessage
	if err := decodeJSON(r, &doc); err != nil {
		return err
	}
	t := &tolerant{emit: emit}
	for key, raw := range doc {
		var list []string
		if json.Unmarshal(raw, &list) != nil {
			continue // keys, flags and nested documents
		}
		for _, v := range list {
			if _, err := ParsePrefix(v); err != nil {
				continue // the domains lists
			}
			if err := t.add(Record{Type: Network, Value: v, Attrs: Attrs{Service: serviceName("github", key), Org: "GitHub"}}, v); err != nil {
				return err
			}
		}
	}
	return t.done()
}

func parseFastly(r io.Reader, emit func(Record) error) error {
	var doc struct {
		V4 []string `json:"addresses"`
		V6 []string `json:"ipv6_addresses"`
	}
	if err := decodeJSON(r, &doc); err != nil {
		return err
	}
	t := &tolerant{emit: emit}
	for _, v := range append(doc.V4, doc.V6...) {
		if err := t.add(Record{Type: Network, Value: v, Attrs: Attrs{Service: "fastly", Org: "Fastly"}}, v); err != nil {
			return err
		}
	}
	return t.done()
}

// parseFeodo reads abuse.ch Feodo Tracker's JSON blocklist, keeping what it
// says of each address (ADR 0032, E2). The AS and country stay in the
// record's extra fields: facets of a threat list would split its table.
func parseFeodo(r io.Reader, emit func(Record) error) error {
	var doc []struct {
		IP         string  `json:"ip_address"`
		Port       int     `json:"port"`
		Status     string  `json:"status"`
		Hostname   *string `json:"hostname"`
		ASN        uint32  `json:"as_number"`
		ASName     string  `json:"as_name"`
		Country    string  `json:"country"`
		FirstSeen  string  `json:"first_seen"`
		LastOnline string  `json:"last_online"`
		Malware    string  `json:"malware"`
	}
	if err := decodeJSON(r, &doc); err != nil {
		return err
	}
	t := &tolerant{emit: emit}
	for _, e := range doc {
		x := map[string]string{"last_online": e.LastOnline, "as_name": e.ASName, "country": e.Country}
		if e.Port > 0 {
			x["port"] = strconv.Itoa(e.Port)
		}
		if e.ASN > 0 {
			x["asn"] = strconv.FormatUint(uint64(e.ASN), 10)
		}
		if e.Hostname != nil {
			x["hostname"] = *e.Hostname
		}
		rec := Record{Type: Network, Value: e.IP, Family: e.Malware, FirstListed: e.FirstSeen, Status: e.Status, Extra: x}
		if err := t.add(rec, e.IP); err != nil {
			return err
		}
	}
	return t.done()
}
