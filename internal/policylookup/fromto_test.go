package policylookup

import (
	"context"
	"net/netip"
	"strings"
	"testing"

	"github.com/noahzmr/testudo/internal/confstore"
	"github.com/noahzmr/testudo/internal/model"
)

// The lookup with the From/To model (ADR P2-P4 and P6 in docs/design/policy):
// interfaces narrow their zone, locations decide from the country and AS
// data, an unknown country fails an include and passes an exclude, and
// This firewall is a zone.
func TestLookupInterfacesAndLocations(t *testing.T) {
	st, err := confstore.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	m := func(n int, name string) model.Meta { return model.Meta{ID: id(n), Name: name} }
	zr := func(n int) []model.Ref[model.Zone] { return []model.Ref[model.Zone]{{ID: id(n)}} }
	fw := []model.Ref[model.Zone]{{ID: model.ThisFirewall}}
	atNode := func(meta model.Meta) model.Meta { meta.Scope = model.NodeScope(id(21)); return meta }
	for _, e := range []model.Entity{
		&model.Site{Meta: m(20, "hq")},
		&model.ClusterNode{Meta: m(21, "fw1"), Site: model.Ref[model.Site]{ID: id(20)}, Hostname: "fw1", Address: "10.1.0.1"},
		&model.Zone{Meta: m(1, "lan"), DefaultAction: "drop"},
		&model.Zone{Meta: m(2, "wan"), DefaultAction: "drop"},
		&model.Interface{Meta: atNode(m(3, "lan-a")), Device: "lan0", Zone: model.Ref[model.Zone]{ID: id(1)}, Enabled: true, Addresses: []string{"10.1.0.1/24"}},
		&model.Interface{Meta: atNode(m(4, "lan-b")), Device: "lan1", Zone: model.Ref[model.Zone]{ID: id(1)}, Enabled: true, Addresses: []string{"10.2.0.1/24"}},
		&model.Interface{Meta: atNode(m(5, "wan0")), Device: "wan0", Zone: model.Ref[model.Zone]{ID: id(2)}, Enabled: true, Addresses: []string{"198.51.100.2/24"}},
		&model.GeoRegion{Meta: m(6, "dach"), Countries: []string{"DE", "AT", "CH"}},
		&model.FirewallPolicy{Meta: m(7, "default"), DefaultDeny: true},
		// Only lan-a of lan may reach the firewall's SSH.
		&model.FilterRule{Meta: m(10, "ssh-from-lan-a"), Enabled: true, Sequence: 10, Action: "accept", FromZones: zr(1),
			FromInterfaces: []model.ObjRef{{ID: id(3)}}, ToZones: fw, Protocol: "tcp", Services: model.LiteralMatches("22")},
		// Web from DACH only; drop everything not from DE/AT/CH.
		&model.FilterRule{Meta: m(11, "web-from-dach"), Enabled: true, Sequence: 20, Action: "accept", FromZones: zr(2), ToZones: zr(1),
			FromLocations: &model.Locations{Mode: "include", Regions: []model.Ref[model.GeoRegion]{{ID: id(6)}}}, Protocol: "tcp", Services: model.LiteralMatches("443")},
		&model.FilterRule{Meta: m(12, "not-from-as64500"), Enabled: true, Sequence: 30, Action: "accept", FromZones: zr(2), ToZones: zr(1),
			FromLocations: &model.Locations{Mode: "exclude", ASNs: []string{"AS64500"}}, Protocol: "tcp", Services: model.LiteralMatches("8443")},
	} {
		if _, err := st.Create(context.Background(), "test", e); err != nil {
			t.Fatalf("%s: %v", e.GetMeta().Name, err)
		}
	}
	a := netip.MustParseAddr
	located := map[string][2]any{"203.0.113.5": {"DE", uint32(3320)}, "203.0.113.6": {"FR", uint32(64500)}, "203.0.113.7": {"", uint32(0)}}
	locate := func(x netip.Addr) (string, uint32) {
		v, ok := located[x.String()]
		if !ok {
			return "", 0
		}
		return v[0].(string), v[1].(uint32)
	}
	for name, c := range map[string]struct {
		q       Query
		verdict string
		rule    string
		because string
	}{
		"ssh from the narrowed interface":  {Query{Src: a("10.1.0.20"), Dst: a("10.1.0.1"), Port: 22, Direction: "in"}, "accept", "ssh-from-lan-a", "arrives on lan-a"},
		"ssh from the other lan interface": {Query{Src: a("10.2.0.20"), Dst: a("10.1.0.1"), Port: 22, Direction: "in"}, "drop", "", ""},
		"web from Germany (in DACH)":       {Query{Src: a("203.0.113.5"), Dst: a("10.1.0.10"), Port: 443, SrcZone: "wan"}, "accept", "web-from-dach", "is in DE"},
		"web from France":                  {Query{Src: a("203.0.113.6"), Dst: a("10.1.0.10"), Port: 443, SrcZone: "wan"}, "drop", "", ""},
		"web from an unknown country":      {Query{Src: a("203.0.113.7"), Dst: a("10.1.0.10"), Port: 443, SrcZone: "wan"}, "drop", "", ""},
		"8443 from the excluded AS":        {Query{Src: a("203.0.113.6"), Dst: a("10.1.0.10"), Port: 8443, SrcZone: "wan"}, "drop", "", ""},
		"8443 from an unknown country":     {Query{Src: a("203.0.113.7"), Dst: a("10.1.0.10"), Port: 8443, SrcZone: "wan"}, "accept", "not-from-as64500", "unknown country"},
	} {
		c.q.SiteID, c.q.NodeID, c.q.Locate = id(20), id(21), locate
		r, err := Lookup(st.Current(), c.q)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		got := ""
		if r.Rule != nil {
			got = r.Rule.Name
		}
		if r.Verdict != c.verdict || got != c.rule || !strings.Contains(strings.Join(r.Because, "; "), c.because) {
			t.Errorf("%s: %s by %q because %v (maybe %v), want %s by %q because %q", name, r.Verdict, got, r.Because, r.Maybe, c.verdict, c.rule, c.because)
		}
	}
	// Without the data, a location is a condition.
	r, _ := Lookup(st.Current(), Query{Src: a("203.0.113.5"), Dst: a("10.1.0.10"), Port: 443, SrcZone: "wan", SiteID: id(20), NodeID: id(21)})
	if len(r.Maybe) == 0 || !strings.Contains(r.Maybe[0].If, "the source is in region") {
		t.Errorf("without Locate: %+v", r)
	}
}
