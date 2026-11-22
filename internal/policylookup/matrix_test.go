package policylookup

import (
	"context"
	"net/netip"
	"testing"

	"github.com/noahzmr/testudo/internal/confstore"
	"github.com/noahzmr/testudo/internal/model"
)

// TestMatrixAgreesWithTheLookup: a cell that says all traffic passes has
// every concrete connection between its zones accepted, one that says
// none has every one dropped, one that says some has both.
func TestMatrixAgreesWithTheLookup(t *testing.T) {
	st, err := confstore.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	m := func(n int, name string) model.Meta { return model.Meta{ID: id(n), Name: name} }
	zr := func(n int) model.Ref[model.Zone] { return model.Ref[model.Zone]{ID: id(n)} }
	for _, e := range []model.Entity{
		&model.Zone{Meta: m(1, "lan"), DefaultAction: "accept"},
		&model.Zone{Meta: m(2, "wan"), DefaultAction: "drop"},
		&model.Zone{Meta: m(3, "guest"), DefaultAction: "drop"},
		&model.Alias{Meta: m(5, "nas"), Type: "host", Entries: []string{"10.1.0.10"}},
		&model.FirewallPolicy{Meta: m(7, "default"), DefaultDeny: true},
		&model.FilterRule{Meta: m(10, "lan-out"), Enabled: true, Sequence: 10, Action: "accept", Direction: "forward", Protocol: "any", SourceZone: zr(1), DestinationZone: zr(2)},
		&model.FilterRule{Meta: m(11, "guest-web"), Enabled: true, Sequence: 20, Action: "accept", Direction: "forward", Protocol: "tcp", SourceZone: zr(3), DestinationZone: zr(2), Ports: []string{"443"}},
		&model.FilterRule{Meta: m(12, "guest-nas"), Enabled: true, Sequence: 30, Action: "drop", Direction: "forward", Protocol: "any", SourceZone: zr(3), DestinationZone: zr(1),
			Destination: []model.Ref[model.Alias]{{ID: id(5)}}},
		&model.FilterRule{Meta: m(13, "guest-lan"), Enabled: true, Sequence: 40, Action: "accept", Direction: "forward", Protocol: "any", SourceZone: zr(3), DestinationZone: zr(1)},
		&model.FilterRule{Meta: m(14, "ssh"), Enabled: true, Sequence: 50, Action: "accept", Direction: "in", Protocol: "tcp", SourceZone: zr(1), Ports: []string{"22"}},
	} {
		if _, err := st.Create(context.Background(), "test", e); err != nil {
			t.Fatalf("%s: %v", e.GetMeta().Name, err)
		}
	}
	cells, err := Matrix(st.Current(), "", "")
	if err != nil {
		t.Fatal(err)
	}
	reach := map[[2]string]string{}
	for _, c := range cells {
		reach[[2]string{c.From, c.To}] = c.Reach
	}
	for pair, want := range map[[2]string]string{
		{id(1), id(2)}: "all", {id(3), id(2)}: "some", {id(3), id(1)}: "some", {id(2), id(1)}: "none",
		{id(1), ""}: "some", {id(2), ""}: "none",
	} {
		if reach[pair] != want {
			t.Errorf("%v: %q, want %q", pair, reach[pair], want)
		}
	}
	// Concrete connections between the zones of each cell.
	a := netip.MustParseAddr
	probes := []Query{}
	for _, src := range []string{"10.1.0.20", "10.3.0.5"} {
		for _, dst := range []string{"10.1.0.10", "10.1.0.11", "192.0.2.1"} {
			for _, proto := range []string{"tcp", "udp"} {
				for _, port := range []int{22, 80, 443} {
					probes = append(probes, Query{Src: a(src), Dst: a(dst), Proto: proto, Port: port})
				}
			}
		}
	}
	for _, c := range cells {
		seen := map[string]bool{}
		for _, p := range probes {
			p.SrcZone, p.DstZone, p.Direction = c.From, c.To, "forward"
			if c.To == "" {
				p.Direction = "in"
			}
			r, err := Lookup(st.Current(), p)
			if err != nil {
				t.Fatal(err)
			}
			seen[r.Verdict] = true
		}
		switch c.Reach {
		case "all":
			if len(seen) != 1 || !seen["accept"] {
				t.Errorf("%s -> %s says all, the lookup says %v", c.From, c.To, seen)
			}
		case "none":
			if seen["accept"] {
				t.Errorf("%s -> %s says none, the lookup accepts some", c.From, c.To)
			}
		case "some":
			if !seen["accept"] || len(seen) < 2 {
				t.Errorf("%s -> %s says some, the lookup says %v", c.From, c.To, seen)
			}
		}
	}
}
