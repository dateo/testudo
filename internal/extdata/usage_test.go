package extdata

import (
	"testing"

	"github.com/noahzmr/testudo/internal/model"
)

// Selectors, rule locations (with regions' countries), regions, DNS and
// IPS categories name keys; a source is used by whatever uses its
// category.
func TestUsage(t *testing.T) {
	const feodo, dach, rule = "00000000-0000-4000-8000-000000000001", "00000000-0000-4000-8000-000000000002", "00000000-0000-4000-8000-000000000003"
	u := BuildUsage(UsageInputs{
		Sources: []*model.IntelSource{{Meta: meta(feodo, "feodo-tracker", ""), Category: "c2"}},
		Aliases: []*model.Alias{
			{Meta: meta("a1", "threats", ""), Type: "intel", Entries: []string{"source:feodo-tracker", "asn:AS3320&category:botnet"}},
			{Meta: meta("a2", "geo", ""), Type: "geoip", Entries: []string{"de"}},
		},
		Regions: []*model.GeoRegion{{Meta: meta(dach, "DACH", ""), Countries: []string{"DE", "AT", "CH"}}},
		Rules: []*model.FilterRule{{Meta: meta(rule, "from-dach", ""),
			FromLocations: &model.Locations{Regions: []model.Ref[model.GeoRegion]{{ID: dach}}, ASNs: []string{"AS13335"}}}},
		Resolvers: []*model.DNSResolver{{Meta: meta("r1", "resolver", ""), BlockCategories: []string{"c2"}}},
		IPS:       []*model.IPSPolicy{{Meta: meta("i1", "ips", ""), ThreatCategories: []string{"c2"}}},
	})
	names := func(key string) map[string]string {
		out := map[string]string{}
		for _, x := range u[key] {
			out[x.Name+"/"+x.Field] = x.Via
		}
		return out
	}
	if got := names("country:DE"); len(got) != 3 || got["from-dach/from_locations"] != "region DACH" || got["DACH/countries"] != "" {
		t.Errorf("DE: %v", got)
	}
	if got := names("source:" + feodo); len(got) != 3 || got["threats/entries"] != "" || got["resolver/block_categories"] != "category c2" {
		t.Errorf("feodo: %v", got)
	}
	if got := names("as:3320"); len(got) != 1 {
		t.Errorf("AS3320: %v", got)
	}
	if got := names("as:13335"); len(got) != 1 {
		t.Errorf("AS13335: %v", got)
	}
	if got := names("region:" + dach); len(got) != 1 {
		t.Errorf("region: %v", got)
	}
	if got := names("category:botnet"); len(got) != 1 {
		t.Errorf("botnet: %v", got)
	}
}
