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
		&model.FilterRule{Meta: m(10, "lan-out"), Enabled: true, Sequence: 10, Action: "accept", FromZones: []model.Ref[model.Zone]{zr(1)}, ToZones: []model.Ref[model.Zone]{zr(2)}, Protocol: "any"},
		&model.FilterRule{Meta: m(11, "guest-web"), Enabled: true, Sequence: 20, Action: "accept", FromZones: []model.Ref[model.Zone]{zr(3)}, ToZones: []model.Ref[model.Zone]{zr(2)}, Protocol: "tcp", Services: model.LiteralMatches("443")},
		&model.FilterRule{Meta: m(12, "guest-nas"), Enabled: true, Sequence: 30, Action: "drop", FromZones: []model.Ref[model.Zone]{zr(3)}, ToZones: []model.Ref[model.Zone]{zr(1)}, Protocol: "any",
			ToAddresses: model.RefMatches(id(5))},
		&model.FilterRule{Meta: m(13, "guest-lan"), Enabled: true, Sequence: 40, Action: "accept", FromZones: []model.Ref[model.Zone]{zr(3)}, ToZones: []model.Ref[model.Zone]{zr(1)}, Protocol: "any"},
		&model.FilterRule{Meta: m(14, "ssh"), Enabled: true, Sequence: 50, Action: "accept", FromZones: []model.Ref[model.Zone]{zr(1)}, ToZones: []model.Ref[model.Zone]{{ID: model.ThisFirewall}}, Protocol: "tcp", Services: model.LiteralMatches("22")},
	} {
		if _, err := st.Create(context.Background(), "test", e); err != nil {
			t.Fatalf("%s: %v", e.GetMeta().Name, err)
		}
	}
	cells, err := Matrix(st.Current(), "", "", []int{22}, nil)
	if err != nil {
		t.Fatal(err)
	}
	reach := map[[2]string]string{}
	for _, c := range cells {
		reach[[2]string{c.From, c.To}] = c.Reach
	}
	for pair, want := range map[[2]string]string{
		{id(1), id(2)}: "all", {id(3), id(2)}: "some", {id(3), id(1)}: "some", {id(2), id(1)}: "none",
		{id(1), ""}: "some", {id(2), ""}: "some", // SSH to the firewall stays open from anywhere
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
			p.SrcZone, p.DstZone, p.Direction, p.ProtectedTCPPorts = c.From, c.To, "forward", []int{22}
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

// TestDefaultsOpenTheFirewall: a connection to the firewall itself meets
// its defaults before any rule, as in the kernel's input chain.
func TestDefaultsOpenTheFirewall(t *testing.T) {
	st, err := confstore.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	for _, e := range []model.Entity{
		&model.Zone{Meta: model.Meta{ID: id(2), Name: "wan"}, DefaultAction: "drop"},
		&model.FirewallPolicy{Meta: model.Meta{ID: id(7), Name: "default"}, DefaultDeny: true, AllowICMP: true, AllowUDPPorts: []string{"51820"}},
	} {
		if _, err := st.Create(context.Background(), "test", e); err != nil {
			t.Fatal(err)
		}
	}
	a := netip.MustParseAddr
	for _, c := range []struct {
		proto   string
		port    int
		verdict string
	}{{"tcp", 22, "accept"}, {"tcp", 8443, "accept"}, {"tcp", 80, "drop"}, {"icmp", 0, "accept"}, {"udp", 51820, "accept"}, {"udp", 53, "drop"}} {
		r, err := Lookup(st.Current(), Query{Src: a("203.0.113.5"), Dst: a("198.51.100.2"), Proto: c.proto, Port: c.port, Direction: "in",
			SrcZone: "wan", ProtectedTCPPorts: []int{22, 8443}})
		if err != nil {
			t.Fatal(err)
		}
		if r.Verdict != c.verdict {
			t.Errorf("%s %d to the firewall: %s (%s), want %s", c.proto, c.port, r.Verdict, r.Default, c.verdict)
		}
	}
}
