// Package extdata makes the node's external data readable (ADR 0032): one
// catalogue of every data object, whatever store holds its data (threat
// lists and reference sources in the intel store, URL-table aliases in the
// alias feed, IPS rule sources in the IPS rule store), each addressed by a
// key and described by the same entry.
package extdata

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/noahzmr/testudo/internal/aliasfeed"
	"github.com/noahzmr/testudo/internal/intel"
	"github.com/noahzmr/testudo/internal/ips"
	"github.com/noahzmr/testudo/internal/model"
)

// Key kinds (E1).
const (
	KeySource   = "source"   // an intel source: threat list, service ranges, reference data
	KeyList     = "list"     // an operator's URL-table alias
	KeyIPS      = "ips"      // an IPS rule source
	KeyCountry  = "country"  // a country, ISO 3166-1 alpha-2
	KeyRegion   = "region"   // a region of the model (a set of countries)
	KeyAS       = "as"       // an autonomous system
	KeyCategory = "category" // a threat or DNS category
)

// Key addresses one data object: kind:id.
type Key struct{ Kind, ID string }

func (k Key) String() string { return k.Kind + ":" + k.ID }

var (
	uuidRe    = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)
	countryRe = regexp.MustCompile(`^[A-Z]{2}$`)
)

// ErrKey is a key that is not one.
var ErrKey = errors.New("extdata: not a data object key")

// ParseKey reads a key; countries are upper-cased, AS numbers may carry
// their "AS" prefix.
func ParseKey(s string) (Key, error) {
	kind, id, ok := strings.Cut(strings.TrimSpace(s), ":")
	if !ok || id == "" {
		return Key{}, ErrKey
	}
	k := Key{Kind: strings.ToLower(kind), ID: id}
	switch k.Kind {
	case KeySource, KeyList, KeyIPS, KeyRegion:
		k.ID = strings.ToLower(k.ID)
		if !uuidRe.MatchString(k.ID) {
			return Key{}, fmt.Errorf("%w: %s needs an object ID", ErrKey, k.Kind)
		}
	case KeyCountry:
		k.ID = strings.ToUpper(k.ID)
		if !countryRe.MatchString(k.ID) {
			return Key{}, fmt.Errorf("%w: a country is two letters", ErrKey)
		}
	case KeyAS:
		n, err := strconv.ParseUint(strings.TrimPrefix(strings.ToUpper(k.ID), "AS"), 10, 32)
		if err != nil || n == 0 {
			return Key{}, fmt.Errorf("%w: an AS is a number", ErrKey)
		}
		k.ID = strconv.FormatUint(n, 10)
	case KeyCategory:
		k.ID = strings.ToLower(k.ID)
		if !intel.ValidCategory(intel.Category(k.ID)) {
			return Key{}, fmt.Errorf("%w: unknown category %s", ErrKey, k.ID)
		}
	default:
		return Key{}, fmt.Errorf("%w: unknown kind %s", ErrKey, k.Kind)
	}
	return k, nil
}

// Kinds of entries, as the pages group them.
const (
	KindThreatList   = "threat_list"
	KindServiceRange = "service_ranges"
	KindReference    = "reference" // countries and networks
	KindOperatorList = "operator_list"
	KindIPSSource    = "ips_source"
	KindCountry      = "country"
	KindRegion       = "region"
	KindNetwork      = "network"
	KindCategory     = "category"
)

// Origins of a description.
const (
	OriginSource   = "source"   // quoted from the provider
	OriginCurated  = "curated"  // written for Testudo and reviewed
	OriginOperator = "operator" // typed by an operator
)

// Entry describes one data object (E1). Fields a source does not give stay
// empty, and the pages say so; nothing is made up.
type Entry struct {
	Key  string `json:"key"`
	Name string `json:"name"`
	Kind string `json:"kind"`

	Publisher         string `json:"publisher,omitempty"`
	Link              string `json:"link,omitempty"`
	Licence           string `json:"licence,omitempty"`
	Attribution       string `json:"attribution,omitempty"`
	Description       string `json:"description,omitempty"`
	DescriptionOrigin string `json:"description_origin,omitempty"`
	FalsePositive     string `json:"false_positive,omitempty"`

	// Types counts the entries per type (net, domain, url, sha256, rule).
	Types   map[string]int `json:"types,omitempty"`
	Entries int            `json:"entries"`
	// Interval is how often the source is asked.
	Interval string `json:"interval,omitempty"`
	// LastGood is when the data last changed for the better, LastAttempt
	// when the source was last asked, Result how that ended.
	LastGood    time.Time `json:"last_good,omitzero"`
	LastAttempt time.Time `json:"last_attempt,omitzero"`
	Result      string    `json:"result,omitempty"` // ok, failed, waiting
	Error       string    `json:"error,omitempty"`
	Confidence  uint8     `json:"confidence,omitempty"`
	Category    string    `json:"category,omitempty"`
	// Fields are the per-entry attributes the source provides.
	Fields []string `json:"fields,omitempty"`
	// Built is when the source says it built its file.
	Built   string `json:"built,omitempty"`
	Enabled bool   `json:"enabled"`
	// Object is the model object behind the entry, if any.
	Object *ObjectRef `json:"object,omitempty"`
	// Aggregate is a country's or an AS's totals (E4).
	Aggregate *intel.Aggregate `json:"aggregate,omitempty"`

	countries []string // a region's
}

// ObjectRef names a model object.
type ObjectRef struct {
	Kind model.Kind `json:"kind"`
	ID   string     `json:"id"`
}

// Inputs are what the catalogue is built from: the model and what each
// store says of its sources.
type Inputs struct {
	Sources []*model.IntelSource
	Aliases []*model.Alias
	IPS     []*model.IPSRuleSource
	Regions []*model.GeoRegion

	Intel     map[string]intel.Status // by source ID
	Feeds     map[string]aliasfeed.Status
	IPSStatus map[string]ips.SourceStatus
}

// catalogueEntry finds a well-known source's curated entry by URL.
func catalogueEntry(url string) (intel.Entry, bool) {
	for _, e := range intel.Catalog {
		if e.URL == url {
			return e, true
		}
	}
	return intel.Entry{}, false
}

func kindOf(k intel.Kind) string {
	switch k {
	case intel.KindThreat:
		return KindThreatList
	case intel.KindService:
		return KindServiceRange
	case intel.KindGeo, intel.KindASN:
		return KindReference
	}
	return KindThreatList
}

func result(err string, failures int, attempted time.Time) string {
	switch {
	case err != "":
		return "failed"
	case attempted.IsZero():
		return "waiting"
	}
	return "ok"
}

// Source describes an intel source.
func (in Inputs) source(s *model.IntelSource) Entry {
	st := in.Intel[s.ID]
	e := Entry{Key: Key{KeySource, s.ID}.String(), Name: s.Name, Enabled: s.Enabled, Licence: s.License,
		Entries: st.Records, Interval: s.Refresh, LastGood: st.Updated, LastAttempt: st.Checked,
		Result: result(st.Error, st.Failures, st.Checked), Error: st.Error, Category: s.Category,
		Confidence: uint8(min(max(s.Confidence, 0), 100)), Fields: st.Fields, Built: st.Meta["built"],
		Object: &ObjectRef{model.KindIntelSource, s.ID}}
	if imp, ok := intel.ImporterNamed(s.Importer); ok {
		e.Kind = kindOf(imp.Kind)
		if e.Interval == "" {
			e.Interval = imp.Refresh.String()
		}
	} else {
		e.Kind = KindThreatList
	}
	if len(st.Types) > 0 {
		e.Types = map[string]int{}
		for t, n := range st.Types {
			e.Types[string(t)] = n
		}
	}
	if c, ok := catalogueEntry(s.URL); ok && s.URL != "" {
		e.Publisher, e.Link, e.Attribution, e.FalsePositive = c.Publisher, c.Homepage, c.Attribution, c.FalsePositive
		e.Description, e.DescriptionOrigin = c.Description, OriginCurated
		if e.Licence == "" {
			e.Licence = c.License
		}
		if e.Confidence == 0 {
			e.Confidence = c.Confidence
		}
	} else if s.Description != "" {
		e.Description, e.DescriptionOrigin = s.Description, OriginOperator
	}
	if s.Description != "" && e.DescriptionOrigin == OriginCurated {
		// The operator's own words are kept beside the curated ones.
		e.Description += " " + s.Description
	}
	return e
}

func (in Inputs) list(a *model.Alias) Entry {
	st := in.Feeds[a.ID]
	e := Entry{Key: Key{KeyList, a.ID}.String(), Name: a.Name, Kind: KindOperatorList, Enabled: true, Link: a.URL,
		Entries: st.Entries, Interval: a.Refresh, LastGood: st.Refreshed, LastAttempt: st.Refreshed,
		Result: result(st.Error, 0, st.Refreshed), Error: st.Error, Object: &ObjectRef{model.KindAlias, a.ID}}
	if a.Description != "" {
		e.Description, e.DescriptionOrigin = a.Description, OriginOperator
	}
	if st.Entries > 0 {
		e.Types = map[string]int{"net": st.Entries}
	}
	return e
}

func (in Inputs) ips(s *model.IPSRuleSource) Entry {
	st := in.IPSStatus[s.ID]
	e := Entry{Key: Key{KeyIPS, s.ID}.String(), Name: s.Name, Kind: KindIPSSource, Enabled: s.Enabled, Link: s.URL,
		Licence: s.License, Entries: st.Rules, Interval: s.Refresh, LastGood: st.Updated, LastAttempt: st.Checked,
		Result: result(st.Error, st.Failures, st.Checked), Error: st.Error, Object: &ObjectRef{model.KindIPSRuleSource, s.ID}}
	if st.Rules > 0 {
		e.Types = map[string]int{"rule": st.Rules}
	}
	if s.Description != "" {
		e.Description, e.DescriptionOrigin = s.Description, OriginOperator
	}
	return e
}

func (in Inputs) region(r *model.GeoRegion) Entry {
	e := Entry{Key: Key{KeyRegion, r.ID}.String(), Name: r.Name, Kind: KindRegion, Enabled: true,
		Entries: len(r.Countries), Types: map[string]int{"country": len(r.Countries)}, Object: &ObjectRef{model.KindGeoRegion, r.ID},
		countries: r.Countries}
	if r.Description != "" {
		e.Description, e.DescriptionOrigin = r.Description, OriginOperator
	}
	return e
}

// categoryEntry describes a category: the sources that fill it.
func (in Inputs) category(c intel.Category) Entry {
	e := Entry{Key: Key{KeyCategory, string(c)}.String(), Name: string(c), Kind: KindCategory, Enabled: true,
		Description: categoryText[c], DescriptionOrigin: OriginCurated}
	for _, s := range in.Sources {
		if s.Category == string(c) {
			e.Entries += in.Intel[s.ID].Records
		}
	}
	return e
}

// categoryText says what each category holds, curated.
var categoryText = map[intel.Category]string{
	"c2":           "Command-and-control servers of malware.",
	"malware":      "Hosts and URLs that distribute malware.",
	"phishing":     "Sites that steal credentials.",
	"botnet":       "Infected hosts in botnets.",
	"attacker":     "Hosts that attack: exploits, brute force, hijacked networks.",
	"scanner":      "Hosts that scan the internet.",
	"spam":         "Sources of spam.",
	"tor":          "Exit relays of the Tor network.",
	"anonymizer":   "Open proxies and VPN services.",
	"cryptomining": "Mining pools and in-browser miners.",
	"ads":          "Advertising servers.",
	"tracking":     "Tracking and analytics servers.",
	"adult":        "Adult content.",
	"gambling":     "Gambling.",
	"other":        "Whatever else a source lists.",
}

// Catalogue lists every data object the model has, sorted by kind and
// name, and every category some source fills.
func (in Inputs) Catalogue() []Entry {
	var out []Entry
	cats := map[intel.Category]bool{}
	for _, s := range in.Sources {
		out = append(out, in.source(s))
		if s.Category != "" {
			cats[intel.Category(s.Category)] = true
		}
	}
	for _, a := range in.Aliases {
		if a.Type == "url_table" {
			out = append(out, in.list(a))
		}
	}
	for _, s := range in.IPS {
		out = append(out, in.ips(s))
	}
	for _, r := range in.Regions {
		out = append(out, in.region(r))
	}
	for _, c := range intel.Categories {
		if cats[c] {
			out = append(out, in.category(c))
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Kind != out[j].Kind {
			return out[i].Kind < out[j].Kind
		}
		return out[i].Name < out[j].Name
	})
	return out
}

// ErrNotFound is a key that names nothing the node knows.
var ErrNotFound = errors.New("extdata: no such data object")

// Get describes one data object. Countries and autonomous systems are
// derived entries: Get answers them with what their key says; the
// enrichment index fills in the rest (E4).
func (in Inputs) Get(k Key) (Entry, error) {
	switch k.Kind {
	case KeySource:
		for _, s := range in.Sources {
			if s.ID == k.ID {
				return in.source(s), nil
			}
		}
	case KeyList:
		for _, a := range in.Aliases {
			if a.ID == k.ID && a.Type == "url_table" {
				return in.list(a), nil
			}
		}
	case KeyIPS:
		for _, s := range in.IPS {
			if s.ID == k.ID {
				return in.ips(s), nil
			}
		}
	case KeyRegion:
		for _, r := range in.Regions {
			if r.ID == k.ID {
				return in.region(r), nil
			}
		}
	case KeyCategory:
		return in.category(intel.Category(k.ID)), nil
	case KeyCountry:
		return Entry{Key: k.String(), Name: k.ID, Kind: KindCountry, Enabled: true}, nil
	case KeyAS:
		return Entry{Key: k.String(), Name: "AS" + k.ID, Kind: KindNetwork, Enabled: true}, nil
	}
	return Entry{}, ErrNotFound
}

// Kinds lists the entry kinds in the order the pages show them.
var Kinds = []string{KindThreatList, KindServiceRange, KindReference, KindOperatorList, KindIPSSource, KindRegion, KindCategory, KindCountry, KindNetwork}

// ValidKind reports whether k is an entry kind.
func ValidKind(k string) bool { return slices.Contains(Kinds, k) }
