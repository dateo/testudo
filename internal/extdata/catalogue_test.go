package extdata

import (
	"errors"
	"testing"
	"time"

	"github.com/noahzmr/testudo/internal/aliasfeed"
	"github.com/noahzmr/testudo/internal/intel"
	"github.com/noahzmr/testudo/internal/ips"
	"github.com/noahzmr/testudo/internal/model"
)

func TestParseKey(t *testing.T) {
	id := "0b6a7a2e-2d3c-4f5a-9b8c-1d2e3f4a5b6c"
	for in, want := range map[string]string{
		"country:de": "country:DE", "as:AS3320": "as:3320", "as:13335": "as:13335", "category:C2": "category:c2",
		"source:" + id: "source:" + id, "region:" + id: "region:" + id,
	} {
		k, err := ParseKey(in)
		if err != nil || k.String() != want {
			t.Errorf("%s: %v %v, want %s", in, k, err, want)
		}
	}
	for _, bad := range []string{"", "country", "country:DEU", "as:0", "as:x", "category:nope", "source:12", "planet:x"} {
		if _, err := ParseKey(bad); !errors.Is(err, ErrKey) {
			t.Errorf("%q: %v", bad, err)
		}
	}
}

func meta(id, name, desc string) model.Meta {
	return model.Meta{ID: id, Name: name, Description: desc}
}

func TestCatalogue(t *testing.T) {
	const drop, own, list, rules, dach = "00000000-0000-4000-8000-000000000001", "00000000-0000-4000-8000-000000000002",
		"00000000-0000-4000-8000-000000000003", "00000000-0000-4000-8000-000000000004", "00000000-0000-4000-8000-000000000005"
	var dropURL string
	for _, e := range intel.Catalog {
		if e.Name == "spamhaus-drop-v4" {
			dropURL = e.URL
		}
	}
	at := time.Date(2026, 11, 27, 6, 0, 0, 0, time.UTC)
	in := Inputs{
		Sources: []*model.IntelSource{
			{Meta: meta(drop, "spamhaus-drop-v4", ""), Enabled: true, Importer: "spamhaus-drop", URL: dropURL, Category: "attacker"},
			{Meta: meta(own, "our-blocklist", "What the SOC blocks."), Enabled: true, Importer: "lines", Transport: "local", Category: "attacker"},
		},
		Aliases: []*model.Alias{{Meta: meta(list, "partner-feed", ""), Type: "url_table", URL: "https://example.com/list.txt"}, {Meta: meta("x", "hosts", ""), Type: "host"}},
		IPS:     []*model.IPSRuleSource{{Meta: meta(rules, "et-open", ""), Enabled: true, URL: "https://example.com/rules.tar.gz"}},
		Regions: []*model.GeoRegion{{Meta: meta(dach, "DACH", ""), Countries: []string{"DE", "AT", "CH"}}},
		Intel: map[string]intel.Status{drop: {Records: 1737, Updated: at, Checked: at, Types: map[intel.Type]int{"net": 1737},
			Fields: []string{"rir"}, Meta: map[string]string{"built": "2026-11-26T00:00:00Z"}}},
		Feeds:     map[string]aliasfeed.Status{list: {Entries: 12, Error: "HTTP 404"}},
		IPSStatus: map[string]ips.SourceStatus{rules: {Rules: 40000, Checked: at}},
	}
	got := map[string]Entry{}
	for _, e := range in.Catalogue() {
		got[e.Key] = e
	}
	if len(got) != 6 {
		t.Fatalf("%d entries: %v", len(got), got)
	}
	d := got["source:"+drop]
	if d.Kind != KindThreatList || d.Publisher != "The Spamhaus Project" || d.DescriptionOrigin != OriginCurated ||
		d.Attribution == "" || d.Entries != 1737 || d.Types["net"] != 1737 || d.Built != "2026-11-26T00:00:00Z" || d.Result != "ok" || d.Confidence != 95 {
		t.Errorf("drop: %+v", d)
	}
	o := got["source:"+own]
	if o.Publisher != "" || o.Description != "What the SOC blocks." || o.DescriptionOrigin != OriginOperator || o.Result != "waiting" {
		t.Errorf("own: %+v", o)
	}
	if l := got["list:"+list]; l.Kind != KindOperatorList || l.Result != "failed" || l.Description != "" {
		t.Errorf("list: %+v", l)
	}
	if r := got["region:"+dach]; r.Entries != 3 {
		t.Errorf("region: %+v", r)
	}
	if c := got["category:attacker"]; c.Entries != 1737 || c.Description == "" {
		t.Errorf("category: %+v", c)
	}
	if _, err := in.Get(Key{KeySource, "00000000-0000-4000-8000-0000000000ff"}); !errors.Is(err, ErrNotFound) {
		t.Errorf("unknown source: %v", err)
	}
	if e, err := in.Get(Key{KeyCountry, "DE"}); err != nil || e.Kind != KindCountry {
		t.Errorf("country: %+v %v", e, err)
	}
}
