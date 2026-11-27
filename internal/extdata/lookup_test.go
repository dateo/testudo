package extdata

import (
	"errors"
	"testing"
	"time"

	"github.com/noahzmr/testudo/internal/intel"
	"github.com/noahzmr/testudo/internal/model"
)

// A lookup names every threat list, listed or not, the facets with their
// sources, cloud for published cloud ranges, and the attribution of every
// source it shows.
func TestLookup(t *testing.T) {
	var dbip, drop, aws string
	for _, e := range intel.Catalog {
		switch e.Name {
		case "dbip-country-lite":
			dbip = e.URL
		case "spamhaus-drop-v4":
			drop = e.URL
		case "aws":
			aws = e.URL
		}
	}
	const g, d, o, a = "00000000-0000-4000-8000-000000000001", "00000000-0000-4000-8000-000000000002", "00000000-0000-4000-8000-000000000003", "00000000-0000-4000-8000-000000000004"
	in := Inputs{Sources: []*model.IntelSource{
		{Meta: meta(g, "dbip-country-lite", ""), Enabled: true, Importer: "dbip-country-csv", URL: dbip},
		{Meta: meta(d, "spamhaus-drop-v4", ""), Enabled: true, Importer: "spamhaus-drop", URL: drop, Category: "attacker"},
		{Meta: meta(o, "ours", ""), Enabled: true, Importer: "lines", Category: "scanner"},
		{Meta: meta(a, "aws", ""), Enabled: true, Importer: "aws", URL: aws},
	}}
	x := intel.IndexOf(map[string][]intel.Record{
		"dbip-country-lite": {{Type: intel.Network, Value: "192.0.2.0/24", Attrs: intel.Attrs{Country: "DE"}}},
		"spamhaus-drop-v4":  {{Type: intel.Network, Value: "192.0.2.0/25", Attrs: intel.Attrs{Category: "attacker"}}},
		"aws":               {{Type: intel.Network, Value: "198.51.100.0/24", Attrs: intel.Attrs{Service: "aws/ec2"}}},
	})
	e := intel.BuildEnrichment(x, nil, time.Now())
	got, err := in.Lookup("192.0.2.7", x, e)
	if err != nil {
		t.Fatal(err)
	}
	if got.Kind != "address" || got.Country != "DE" || len(got.Lists) != 2 || !got.Lists[0].Listed || got.Lists[0].Name != "spamhaus-drop-v4" ||
		got.Lists[1].Listed || len(got.Attribution) != 2 {
		t.Errorf("address: %+v", got)
	}
	if got, _ := in.Lookup("198.51.100.0/24", x, e); got.Kind != "network" || got.NetKind != intel.KindCloud {
		t.Errorf("network: %+v", got)
	}
	if got, _ := in.Lookup("AS3320", x, e); got.Kind != "as" {
		t.Errorf("as: %+v", got)
	}
	if got, _ := in.Lookup("example.com", x, e); got.Kind != "domain" || len(got.Lists) != 2 {
		t.Errorf("domain: %+v", got)
	}
	for _, bad := range []string{"", "AS0", "not a thing", "300.1.1.1/8"} {
		if _, err := in.Lookup(bad, x, e); !errors.Is(err, ErrQuery) {
			t.Errorf("%q: %v", bad, err)
		}
	}
}
