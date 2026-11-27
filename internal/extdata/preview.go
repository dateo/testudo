package extdata

import (
	"strconv"
	"time"

	"github.com/noahzmr/testudo/internal/intel"
)

// Preview is what the PreviewCard shows (ADR 0032, E8): small, so that
// a card opens fast.
type Preview struct {
	Key         string         `json:"key"`
	Name        string         `json:"name"`
	Kind        string         `json:"kind"`
	Publisher   string         `json:"publisher,omitempty"`
	Licence     string         `json:"licence,omitempty"`
	Attribution string         `json:"attribution,omitempty"`
	Types       map[string]int `json:"types,omitempty"`
	Entries     int            `json:"entries"`
	V4          uint64         `json:"v4,omitempty"`
	V6          uint64         `json:"v6_48,omitempty"`
	Updated     time.Time      `json:"updated,omitzero"`
	Interval    string         `json:"interval,omitempty"`
	Confidence  uint8          `json:"confidence,omitempty"`
	// Today's matches.
	Blocked    int64 `json:"blocked_today"`
	Allowed    int64 `json:"allowed_today"`
	DNSBlocked int64 `json:"dns_blocked_today"`
	// Used by: how many, and the first three names.
	UsedBy      int      `json:"used_by"`
	UsedByNames []string `json:"used_by_names,omitempty"`
	// Warning is the one that matters, if any: held_back, failed, stale,
	// data_centres.
	Warning     string `json:"warning,omitempty"`
	WarningText string `json:"warning_text,omitempty"`
	// HostingShare is a country's or region's share of hosting and cloud
	// addresses, in percent (IPv4).
	HostingShare float64 `json:"hosting_share,omitempty"`
	// BiggestAS is a country's biggest network.
	BiggestAS *intel.ASShare `json:"biggest_as,omitempty"`
}

// HostingWarning is the share above which a country or region warns that
// it includes data centres (E10).
const HostingWarning = 5.0

// hostingShare is the hosting and cloud share of IPv4 addresses in
// aggregates.
func hostingShare(ags ...*intel.Aggregate) (float64, uint64, uint64) {
	var all, dc, v6 uint64
	for _, a := range ags {
		if a == nil {
			continue
		}
		all += a.V4
		v6 += a.V6
		dc += a.Kinds[intel.KindHosting] + a.Kinds[intel.KindCloud]
	}
	if all == 0 {
		return 0, 0, v6
	}
	return 100 * float64(dc) / float64(all), all, v6
}

// MakePreview builds a card from an entry, the enrichment, today's
// matches, the usage and whether a version is held back.
func MakePreview(en Entry, e *intel.Enrichment, today Today, uses []Use, held bool, now time.Time) Preview {
	p := Preview{Key: en.Key, Name: en.Name, Kind: en.Kind, Publisher: en.Publisher, Licence: en.Licence,
		Attribution: en.Attribution, Types: en.Types, Entries: en.Entries, Updated: en.LastGood, Interval: en.Interval,
		Confidence: en.Confidence, Blocked: today.Blocked, Allowed: today.Allowed, DNSBlocked: today.DNSBlocked, UsedBy: len(uses)}
	seen := map[string]bool{}
	for _, u := range uses {
		if len(p.UsedByNames) == 3 {
			break
		}
		if !seen[u.Name] {
			seen[u.Name] = true
			p.UsedByNames = append(p.UsedByNames, u.Name)
		}
	}
	k, _ := ParseKey(en.Key)
	if e != nil {
		var ags []*intel.Aggregate
		switch k.Kind {
		case KeyCountry:
			ags = append(ags, e.Countries[k.ID])
			if ag := e.Countries[k.ID]; ag != nil && len(ag.TopAS) > 0 {
				b := ag.TopAS[0]
				p.BiggestAS = &b
			}
		case KeyAS:
			n, _ := strconv.ParseUint(k.ID, 10, 32)
			ags = append(ags, e.ASes[uint32(n)])
		case KeyRegion:
			for _, c := range en.countries {
				ags = append(ags, e.Countries[c])
			}
		}
		if len(ags) > 0 {
			p.HostingShare, p.V4, p.V6 = hostingShare(ags...)
		}
	}
	// The one warning that matters, the most serious first.
	switch {
	case held:
		p.Warning, p.WarningText = "held_back", "A newer version is held back: it looked wrong. The last good one is in use."
	case en.Result == "failed":
		p.Warning, p.WarningText = "failed", "The last update failed: "+en.Error
	case stale(en, now):
		p.Warning, p.WarningText = "stale", "Not updated for more than three times its interval."
	case (k.Kind == KeyCountry || k.Kind == KeyRegion) && p.HostingShare > HostingWarning:
		p.Warning, p.WarningText = "data_centres", "Includes data centres: allowing it also allows servers rented there."
	}
	return p
}

// Today is a key's matches today.
type Today struct{ Blocked, Allowed, DNSBlocked int64 }

func stale(en Entry, now time.Time) bool {
	d, err := time.ParseDuration(en.Interval)
	if err != nil || d <= 0 || en.LastGood.IsZero() {
		return false
	}
	return now.Sub(en.LastGood) > 3*d
}
