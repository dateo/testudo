package extdata

import (
	"errors"
	"net/netip"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/noahzmr/testudo/internal/dnstap"
	"github.com/noahzmr/testudo/internal/intel"
)

// Lookup answers what the external data says of an address, a network, a
// domain or an AS (ADR 0032, E4): the enrichment's facets with the source
// and time of each, the network kind and why, the services, and every
// list checked, listed or not.
type Lookup struct {
	Query string `json:"query"`
	Kind  string `json:"kind"` // address, network, domain, as
	// Address and network.
	intel.Enriched
	Services []string `json:"services,omitempty"`
	// Lists are the threat lists checked, listed or not.
	Lists []ListAnswer `json:"lists,omitempty"`
	// AS is an AS's aggregate (kind as).
	Aggregate *intel.Aggregate `json:"aggregate,omitempty"`
	// Attribution is every source whose data the answer shows.
	Attribution []string `json:"attribution,omitempty"`
	// Names is what the resolver's answers of the last day said of an
	// address: its reverse name, if a client asked, and the names clients
	// resolved to it. Never a live query.
	Names *dnstap.Seen `json:"names,omitempty"`
}

// ListAnswer is one list's answer.
type ListAnswer struct {
	Key      string    `json:"key"`
	Name     string    `json:"name"`
	Listed   bool      `json:"listed"`
	Category string    `json:"category,omitempty"`
	Updated  time.Time `json:"updated,omitzero"`
}

// ErrQuery is a query that is no address, network, domain or AS.
var ErrQuery = errors.New("extdata: an address, a network, a domain or an AS such as AS3320")

// Lookup answers a query from the index and the enrichment.
func (in Inputs) Lookup(q string, x *intel.Index, e *intel.Enrichment) (Lookup, error) {
	q = strings.TrimSpace(q)
	out := Lookup{Query: q}
	attr := map[string]bool{}
	cite := func(sourceID string) {
		for _, s := range in.Sources {
			if s.ID == sourceID || s.Name == sourceID {
				if c, ok := catalogueEntry(s.URL); ok && c.Attribution != "" {
					attr[c.Attribution] = true
				}
			}
		}
	}
	upper := strings.ToUpper(q)
	switch {
	case strings.HasPrefix(upper, "AS"):
		n, err := strconv.ParseUint(upper[2:], 10, 32)
		if err != nil || n == 0 {
			return out, ErrQuery
		}
		out.Kind = "as"
		if e != nil {
			if ag, ok := e.ASes[uint32(n)]; ok {
				out.Aggregate = ag
			}
		}
	case strings.Contains(q, "/"):
		p, err := netip.ParsePrefix(q)
		if err != nil {
			return out, ErrQuery
		}
		out.Kind = "network"
		in.addrAnswer(&out, p.Masked().Addr(), x, e, cite)
	default:
		if a, err := netip.ParseAddr(q); err == nil {
			out.Kind = "address"
			in.addrAnswer(&out, a, x, e, cite)
			break
		}
		if _, ok := intel.NormalizeDomain(q); !ok {
			return out, ErrQuery
		}
		out.Kind = "domain"
		info := x.LookupDomain(q)
		out.Services = info.Services
		in.lists(&out, info, cite)
	}
	for a := range attr {
		out.Attribution = append(out.Attribution, a)
	}
	sort.Strings(out.Attribution)
	return out, nil
}

func (in Inputs) addrAnswer(out *Lookup, a netip.Addr, x *intel.Index, e *intel.Enrichment, cite func(string)) {
	if e != nil {
		out.Enriched = e.Lookup(a)
	} else {
		out.NetKind = intel.KindUnknown
	}
	if out.CountryBy != nil {
		cite(out.CountryBy.ID)
	}
	if out.ASBy != nil {
		cite(out.ASBy.ID)
	}
	info := x.Lookup(a)
	out.Services = info.Services
	// An address in a cloud provider's published ranges is cloud, exactly.
	for _, svc := range info.Services {
		if isCloud(svc) {
			out.NetKind, out.NetKindBy = intel.KindCloud, "published ranges of "+svc
			break
		}
	}
	in.lists(out, info, cite)
}

// isCloud reports whether a service of the catalogue is compute anyone can
// rent: AWS, Google Cloud (not Google's own services), Azure.
func isCloud(svc string) bool {
	return strings.HasPrefix(svc, "aws/") || svc == "google/cloud" || strings.HasPrefix(svc, "azure")
}

// lists says, for every threat list of the model, whether it holds the
// query.
func (in Inputs) lists(out *Lookup, info intel.Info, cite func(string)) {
	listed := map[string]intel.Category{}
	for _, t := range info.Threats {
		listed[t.Source] = t.Category
	}
	for _, s := range in.Sources {
		imp, ok := intel.ImporterNamed(s.Importer)
		if !ok || imp.Kind != intel.KindThreat || !s.Enabled {
			continue
		}
		c, hit := listed[s.Name]
		a := ListAnswer{Key: Key{KeySource, s.ID}.String(), Name: s.Name, Listed: hit, Updated: in.Intel[s.ID].Updated}
		if hit {
			a.Category = string(c)
			cite(s.ID)
		}
		out.Lists = append(out.Lists, a)
	}
	sort.SliceStable(out.Lists, func(i, j int) bool {
		if out.Lists[i].Listed != out.Lists[j].Listed {
			return out.Lists[i].Listed
		}
		return out.Lists[i].Name < out.Lists[j].Name
	})
}

// Describe fills a country's or an AS's entry from the enrichment's
// aggregates.
func Describe(en Entry, e *intel.Enrichment) Entry {
	if e == nil {
		return en
	}
	k, err := ParseKey(en.Key)
	if err != nil {
		return en
	}
	switch k.Kind {
	case KeyCountry:
		if ag, ok := e.Countries[k.ID]; ok {
			en.Entries = ag.Ranges
			en.Types = map[string]int{"net": ag.Ranges}
			en.Aggregate = ag
		}
	case KeyAS:
		n, _ := strconv.ParseUint(k.ID, 10, 32)
		if ag, ok := e.ASes[uint32(n)]; ok {
			en.Entries = ag.Ranges
			en.Types = map[string]int{"net": ag.Ranges}
			en.Aggregate = ag
			if ag.AS != nil && ag.AS.Org != "" {
				en.Name = "AS" + k.ID + " " + ag.AS.Org
			}
		}
	}
	return en
}
