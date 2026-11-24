package policylookup

import (
	"context"
	"fmt"
	"net/netip"
	"testing"

	"github.com/noahzmr/testudo/internal/confstore"
	"github.com/noahzmr/testudo/internal/model"
)

func id(n int) string { return fmt.Sprintf("00000000-0000-4000-8000-%012d", n) }

func TestLookup(t *testing.T) {
	st, err := confstore.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	m := func(n int, name string) model.Meta { return model.Meta{ID: id(n), Name: name} }
	zr := func(n int) model.Ref[model.Zone] { return model.Ref[model.Zone]{ID: id(n)} }
	ar := func(n int) []model.Ref[model.Alias] { return []model.Ref[model.Alias]{{ID: id(n)}} }
	atNode := func(meta model.Meta) model.Meta { meta.Scope = model.NodeScope(id(21)); return meta }
	for _, e := range []model.Entity{
		&model.Site{Meta: m(20, "hq")},
		&model.ClusterNode{Meta: m(21, "fw1"), Site: model.Ref[model.Site]{ID: id(20)}, Hostname: "fw1", Address: "10.1.0.1"},
		&model.Zone{Meta: m(1, "lan"), DefaultAction: "accept"},
		&model.Zone{Meta: m(2, "wan"), DefaultAction: "drop"},
		&model.Interface{Meta: atNode(m(3, "lan0")), Device: "lan0", Zone: zr(1), Enabled: true, Addresses: []string{"10.1.0.1/16"}},
		&model.Interface{Meta: atNode(m(4, "wan0")), Device: "wan0", Zone: zr(2), Enabled: true, Addresses: []string{"198.51.100.2/24"}},
		&model.Alias{Meta: m(5, "web"), Type: "host", Entries: []string{"10.1.0.10"}},
		&model.Alias{Meta: m(6, "bad-feed"), Type: "url_table", URL: "https://lists.example/bad.txt"},
		&model.FirewallPolicy{Meta: m(7, "default"), DefaultDeny: true},
		&model.FilterRule{Meta: m(10, "block-feed"), Enabled: true, Sequence: 10, Action: "drop", Direction: "forward", Protocol: "any", Source: model.RefMatches(model.ObjIDs(model.AliasObjs(ar(6)))...)},
		&model.FilterRule{Meta: m(11, "web-in"), Enabled: true, Sequence: 20, Action: "accept", Direction: "forward", Protocol: "tcp",
			SourceZone: zr(2), DestinationZone: zr(1), Destination: model.RefMatches(model.ObjIDs(model.AliasObjs(ar(5)))...), Services: model.LiteralMatches("443", "8000-8100")},
		&model.FilterRule{Meta: m(12, "lan-out"), Enabled: true, Sequence: 30, Action: "accept", Direction: "forward", Protocol: "any", SourceZone: zr(1)},
		&model.NATRule{Meta: m(13, "publish"), Enabled: true, Type: "dnat", Protocol: "tcp", Destination: "198.51.100.2", Port: "443", TranslateTo: "10.1.0.10"},
	} {
		if _, err := st.Create(context.Background(), "test", e); err != nil {
			t.Fatalf("%s: %v", e.GetMeta().Name, err)
		}
	}
	a := netip.MustParseAddr
	for name, c := range map[string]struct {
		q       Query
		verdict string
		rule    string
		maybe   int
	}{
		"web from outside":  {Query{Src: a("203.0.113.5"), Dst: a("10.1.0.10"), Port: 443, SrcZone: "wan"}, "accept", "web-in", 1},
		"a port of a range": {Query{Src: a("203.0.113.5"), Dst: a("10.1.0.10"), Port: 8050, SrcZone: "wan"}, "accept", "web-in", 1},
		"another port":      {Query{Src: a("203.0.113.5"), Dst: a("10.1.0.10"), Port: 22, SrcZone: "wan"}, "drop", "", 1},
		"no port given":     {Query{Src: a("203.0.113.5"), Dst: a("10.1.0.10"), SrcZone: "wan"}, "drop", "", 2},
		"out of the lan":    {Query{Src: a("10.1.0.20"), Dst: a("192.0.2.1"), Port: 80}, "accept", "lan-out", 1},
		"udp to the web":    {Query{Src: a("203.0.113.5"), Dst: a("10.1.0.10"), Port: 443, Proto: "udp", SrcZone: "wan"}, "drop", "", 1},
	} {
		c.q.SiteID, c.q.NodeID = id(20), id(21)
		r, err := Lookup(st.Current(), c.q)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		got := ""
		if r.Rule != nil {
			got = r.Rule.Name
		}
		if r.Verdict != c.verdict || got != c.rule || len(r.Maybe) != c.maybe {
			t.Errorf("%s: %+v", name, r)
		}
	}
	// An address on no interface's network has no zone the model can tell.
	r, _ := Lookup(st.Current(), Query{Src: a("203.0.113.5"), Dst: a("198.51.100.2"), Port: 443, SiteID: id(20), NodeID: id(21)})
	if r.NAT == nil || r.NAT.Name != "publish" || r.NAT.To != "10.1.0.10" || r.SrcZone != "" || r.DstZone != "wan" {
		t.Errorf("nat: %+v", r)
	}
	if r.Default != "the policy denies what no rule accepts" {
		t.Errorf("default: %+v", r)
	}
	if _, err := Lookup(st.Current(), Query{Src: a("10.0.0.1")}); err == nil {
		t.Error("a query without a destination")
	}
}

// TestLookupHonoursNot: a rule with a "not" entry does not match an
// address inside it, and matches one outside.
func TestLookupHonoursNot(t *testing.T) {
	store, err := confstore.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	if _, err := store.Create(context.Background(), "test", &model.FilterRule{Meta: model.Meta{ID: "00000000-0000-4000-8000-0000000000a1", Name: "lan-not-lab"}, Enabled: true, Sequence: 1, Action: "drop",
		Direction: "forward", Protocol: "any", Source: []model.Match{{Literal: "10.0.0.0/8"}, {Literal: "10.9.0.0/16", Negate: true}}}); err != nil {
		t.Fatal(err)
	}
	st := store.Current()
	in, err := Lookup(st, Query{Src: netip.MustParseAddr("10.9.1.1"), Dst: netip.MustParseAddr("192.0.2.1"), Proto: "tcp", Port: 443, Direction: "forward"})
	if err != nil || in.Rule != nil {
		t.Errorf("an address inside the not entry must not meet the rule: %+v %v", in.Rule, err)
	}
	out, err := Lookup(st, Query{Src: netip.MustParseAddr("10.1.1.1"), Dst: netip.MustParseAddr("192.0.2.1"), Proto: "tcp", Port: 443, Direction: "forward"})
	if err != nil || out.Rule == nil || out.Rule.Name != "lan-not-lab" {
		t.Errorf("an address outside it meets the rule: %+v %v", out.Rule, err)
	}
}
