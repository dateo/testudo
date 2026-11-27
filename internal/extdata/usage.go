package extdata

import (
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/noahzmr/testudo/internal/model"
)

// Usage (ADR 0032, E6): which objects of the model use a data object,
// derived on every model change and never stored. Selectors in intel
// aliases, countries and networks in rule locations, regions' countries,
// DNS filtering's and the IPS's categories name keys; a source is used by
// whatever uses its category.

// Use is one object that uses a data object.
type Use struct {
	Kind  model.Kind `json:"kind"`
	ID    string     `json:"id"`
	Name  string     `json:"name"`
	Field string     `json:"field"`
	// Via says what the use goes through ("region DACH", "category c2").
	Via string `json:"via,omitempty"`
}

// Usage maps keys to the objects that use them.
type Usage map[string][]Use

// UsageInputs are the model's objects that can name external data.
type UsageInputs struct {
	Sources   []*model.IntelSource
	Aliases   []*model.Alias
	Rules     []*model.FilterRule
	Regions   []*model.GeoRegion
	Resolvers []*model.DNSResolver
	IPS       []*model.IPSPolicy
}

// BuildUsage derives the usage of every key.
func BuildUsage(in UsageInputs) Usage {
	u := Usage{}
	add := func(key string, use Use) { u[key] = append(u[key], use) }
	byName := map[string]string{}
	for _, s := range in.Sources {
		byName[s.Name] = s.ID
	}
	regionCountries := map[string]*model.GeoRegion{}
	for _, r := range in.Regions {
		regionCountries[r.ID] = r
		use := Use{Kind: model.KindGeoRegion, ID: r.ID, Name: r.Name, Field: "countries"}
		for _, c := range r.Countries {
			add(Key{KeyCountry, strings.ToUpper(c)}.String(), use)
		}
	}
	for _, a := range in.Aliases {
		use := Use{Kind: model.KindAlias, ID: a.ID, Name: a.Name, Field: "entries"}
		switch a.Type {
		case "geoip":
			for _, c := range a.Entries {
				if len(c) == 2 {
					add(Key{KeyCountry, strings.ToUpper(c)}.String(), use)
				}
			}
		case "intel":
			for _, entry := range a.Entries {
				for _, part := range strings.Split(entry, "&") {
					k, v, ok := strings.Cut(strings.TrimSpace(part), ":")
					if !ok {
						continue
					}
					v = strings.TrimSpace(v)
					switch strings.ToLower(k) {
					case "source":
						if id, ok := byName[v]; ok {
							v = id
						}
						add(Key{KeySource, strings.ToLower(v)}.String(), use)
					case "category":
						add(Key{KeyCategory, strings.ToLower(v)}.String(), use)
					case "country":
						add(Key{KeyCountry, strings.ToUpper(v)}.String(), use)
					case "asn":
						if n, err := strconv.ParseUint(strings.TrimPrefix(strings.ToUpper(v), "AS"), 10, 32); err == nil {
							add(Key{KeyAS, strconv.FormatUint(n, 10)}.String(), use)
						}
					}
				}
			}
		}
	}
	// What each intel and GeoIP alias names, for the rules that use them.
	aliasKeys := map[string][]string{}
	aliasName := map[string]string{}
	for k, uses := range u {
		for _, x := range uses {
			if x.Kind == model.KindAlias {
				aliasKeys[x.ID] = append(aliasKeys[x.ID], k)
				aliasName[x.ID] = x.Name
			}
		}
	}
	for _, r := range in.Rules {
		for field, ms := range map[string][]model.Match{"from_addresses": r.FromAddresses, "to_addresses": r.ToAddresses} {
			for _, m := range ms {
				if m.Ref == "" || m.Negate {
					continue
				}
				for _, k := range aliasKeys[m.Ref] {
					add(k, Use{Kind: model.KindFilterRule, ID: r.ID, Name: r.Name, Field: field, Via: "list " + aliasName[m.Ref]})
				}
			}
		}
		for field, l := range map[string]*model.Locations{"from_locations": r.FromLocations, "to_locations": r.ToLocations} {
			if l == nil {
				continue
			}
			use := Use{Kind: model.KindFilterRule, ID: r.ID, Name: r.Name, Field: field}
			for _, c := range l.Countries {
				add(Key{KeyCountry, strings.ToUpper(c)}.String(), use)
			}
			for _, as := range l.ASNs {
				if n, err := strconv.ParseUint(strings.TrimPrefix(strings.ToUpper(as), "AS"), 10, 32); err == nil {
					add(Key{KeyAS, strconv.FormatUint(n, 10)}.String(), use)
				}
			}
			for _, ref := range l.Regions {
				add(Key{KeyRegion, ref.ID}.String(), use)
				if reg := regionCountries[ref.ID]; reg != nil {
					via := use
					via.Via = "region " + reg.Name
					for _, c := range reg.Countries {
						add(Key{KeyCountry, strings.ToUpper(c)}.String(), via)
					}
				}
			}
		}
	}
	for _, d := range in.Resolvers {
		use := Use{Kind: model.KindDNSResolver, ID: d.ID, Name: d.Name, Field: "block_categories"}
		for _, c := range d.BlockCategories {
			add(Key{KeyCategory, c}.String(), use)
		}
	}
	for _, p := range in.IPS {
		use := Use{Kind: model.KindIPSPolicy, ID: p.ID, Name: p.Name, Field: "threat_categories"}
		for _, c := range p.ThreatCategories {
			add(Key{KeyCategory, c}.String(), use)
		}
	}
	// A source is used by whatever uses its category.
	for _, s := range in.Sources {
		if s.Category == "" {
			continue
		}
		for _, use := range u[Key{KeyCategory, s.Category}.String()] {
			use.Via = "category " + s.Category
			add(Key{KeySource, s.ID}.String(), use)
		}
	}
	for k, uses := range u {
		sort.SliceStable(uses, func(i, j int) bool {
			a, b := uses[i], uses[j]
			return string(a.Kind)+"\x00"+a.Name+"\x00"+a.Field+"\x00"+a.Via < string(b.Kind)+"\x00"+b.Name+"\x00"+b.Field+"\x00"+b.Via
		})
		// One use per object, field and way.
		out := uses[:0]
		for i, x := range uses {
			if i > 0 && x == uses[i-1] {
				continue
			}
			out = append(out, x)
		}
		u[k] = out
	}
	return u
}

// RuleKeys are the external data objects each rule matches on directly:
// its locations' countries, regions and AS, and what the lists it names
// select (a region's countries count as the region).
func (u Usage) RuleKeys() map[string][]string {
	out := map[string][]string{}
	for k, uses := range u {
		for _, x := range uses {
			// Derived uses (a region's countries, a category's sources) are
			// not the rule's own.
			if x.Kind != model.KindFilterRule || strings.HasPrefix(x.Via, "region ") || strings.HasPrefix(x.Via, "category ") || slices.Contains(out[x.ID], k) {
				continue
			}
			out[x.ID] = append(out[x.ID], k)
		}
	}
	return out
}

// Lister lists the objects of a kind (the model's current state).
type Lister interface {
	List(model.Kind) []model.Entity
}

// UsageOf collects the objects that can name external data.
func UsageOf(st Lister) UsageInputs {
	var in UsageInputs
	for _, e := range st.List(model.KindIntelSource) {
		in.Sources = append(in.Sources, e.(*model.IntelSource))
	}
	for _, e := range st.List(model.KindAlias) {
		in.Aliases = append(in.Aliases, e.(*model.Alias))
	}
	for _, e := range st.List(model.KindFilterRule) {
		in.Rules = append(in.Rules, e.(*model.FilterRule))
	}
	for _, e := range st.List(model.KindGeoRegion) {
		in.Regions = append(in.Regions, e.(*model.GeoRegion))
	}
	for _, e := range st.List(model.KindDNSResolver) {
		in.Resolvers = append(in.Resolvers, e.(*model.DNSResolver))
	}
	for _, e := range st.List(model.KindIPSPolicy) {
		in.IPS = append(in.IPS, e.(*model.IPSPolicy))
	}
	return in
}
