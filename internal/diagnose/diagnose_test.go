package diagnose

import (
	"context"
	"fmt"
	"net/netip"
	"strings"
	"testing"
	"time"

	"github.com/noahzmr/testudo/internal/confstore"
	"github.com/noahzmr/testudo/internal/model"
	"github.com/noahzmr/testudo/internal/netops"
)

func id(n int) string { return fmt.Sprintf("00000000-0000-4000-8000-%012d", n) }

// A node with a lan and a wan, a rule out of the lan, a masquerade on
// the wan and an IPS on the wan zone.
func rig(t *testing.T) Deps {
	t.Helper()
	st, err := confstore.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	m := func(n int, name string) model.Meta { return model.Meta{ID: id(n), Name: name} }
	zr := func(n int) model.Ref[model.Zone] { return model.Ref[model.Zone]{ID: id(n)} }
	atNode := func(meta model.Meta) model.Meta { meta.Scope = model.NodeScope(id(21)); return meta }
	for _, e := range []model.Entity{
		&model.Site{Meta: m(20, "hq")},
		&model.ClusterNode{Meta: m(21, "fw1"), Site: model.Ref[model.Site]{ID: id(20)}, Hostname: "fw1", Address: "10.1.0.1"},
		&model.Zone{Meta: m(1, "lan"), DefaultAction: "accept"},
		&model.Zone{Meta: m(2, "wan"), DefaultAction: "drop"},
		&model.Interface{Meta: atNode(m(3, "lan0")), Device: "lan0", Zone: zr(1), Enabled: true, Addresses: []string{"10.1.0.1/16"}},
		&model.Interface{Meta: atNode(m(4, "wan0")), Device: "wan0", Zone: zr(2), Enabled: true, Addresses: []string{"198.51.100.2/24"}},
		&model.FirewallPolicy{Meta: m(7, "default"), DefaultDeny: true},
		&model.FilterRule{Meta: m(12, "lan-out"), Enabled: true, Sequence: 30, Action: "accept", FromZones: []model.Ref[model.Zone]{zr(1)}, Protocol: "any"},
		&model.NATRule{Meta: m(13, "out"), Enabled: true, Type: "masquerade", Protocol: "any", Interface: model.Ref[model.Interface]{ID: id(4)}},
		&model.IPSPolicy{Meta: m(14, "edge"), Enabled: true, Mode: "ips", Zones: []model.Ref[model.Zone]{zr(2)}},
	} {
		if _, err := st.Create(context.Background(), "test", e); err != nil {
			t.Fatalf("%s: %v", e.GetMeta().Name, err)
		}
	}
	return Deps{State: st.Current(), SiteID: id(20), NodeID: id(21),
		Route: func(dst, src netip.Addr, iif string) (netops.RouteDecision, error) {
			switch {
			case dst.String() == "198.51.100.2":
				return netops.RouteDecision{Kind: "local", Iface: "lo"}, nil
			case strings.HasPrefix(dst.String(), "10.1."):
				return netops.RouteDecision{Kind: "unicast", Iface: "lan0"}, nil
			case dst.String() == "192.0.2.99":
				return netops.RouteDecision{Kind: "unreachable"}, nil
			}
			return netops.RouteDecision{Kind: "unicast", Iface: "wan0", Gateway: "198.51.100.1"}, nil
		}}
}

func step(r Report, id string) Step {
	for _, s := range r.Steps {
		if s.ID == id {
			return s
		}
	}
	return Step{}
}

// Out of the lan to the internet: routed on the wan, so the wan is the
// zone it goes to even though no interface network holds the address;
// the rule lets it out, the masquerade rewrites it and the IPS sees it.
func TestOutToTheInternet(t *testing.T) {
	r, err := Run(context.Background(), rig(t), Query{Src: "10.1.0.20", Dst: "203.0.113.9", Port: 443})
	if err != nil {
		t.Fatal(err)
	}
	if r.Verdict != Pass || r.Direction != "forward" {
		t.Fatalf("verdict: %+v", r)
	}
	for id, want := range map[string]string{
		"route": "Out on wan0 via 198.51.100.1", "zones": "From lan to wan", "rules": "lan-out (30) accepts",
		"snat": "out rewrites the source to the address of wan0", "ips": "edge: inspected",
	} {
		if s := step(r, id); !strings.Contains(s.Text, want) {
			t.Errorf("%s: %q, want %q", id, s.Text, want)
		}
	}
}

// From the wan inward, nothing lets it in: the default of the wan drops
// it, and the report says that is where it stops.
func TestInwardIsDropped(t *testing.T) {
	r, err := Run(context.Background(), rig(t), Query{Src: "203.0.113.9", Dst: "10.1.0.20", Port: 22, Iif: "wan0"})
	if err != nil {
		t.Fatal(err)
	}
	if r.Verdict != Block || r.Where != "rules" {
		t.Fatalf("verdict: %s at %s", r.Verdict, r.Where)
	}
	if s := step(r, "zones"); s.Text != "From wan to lan." {
		t.Errorf("zones: %q", s.Text)
	}
	if s := step(r, "rules"); s.Text != "No rule matches: the policy denies what no rule accepts, so it is dropped." {
		t.Errorf("rules: %q", s.Text)
	}
	if step(r, "snat").ID != "" {
		t.Error("a source NAT step after the rule that drops it")
	}
}

// No route is the first place it stops.
func TestNoRoute(t *testing.T) {
	r, _ := Run(context.Background(), rig(t), Query{Src: "10.1.0.20", Dst: "192.0.2.99", Port: 80})
	if r.Verdict != Block || r.Where != "route" {
		t.Fatalf("verdict: %s at %s", r.Verdict, r.Where)
	}
}

// To the firewall itself the direction is in; logged packets and the
// connections of the pair are counted.
func TestToTheFirewallWithEvidence(t *testing.T) {
	d := rig(t)
	now := time.Date(2026, 11, 23, 10, 0, 0, 0, time.UTC)
	d.Log = func() []LogRecord {
		return []LogRecord{
			{Time: now, Src: "10.1.0.20", Dst: "198.51.100.2", DstPort: 22, Action: "DROP", Rule: "default drop"},
			{Time: now.Add(-time.Minute), Src: "10.1.0.20", Dst: "198.51.100.2", DstPort: 22, Action: "DROP", Rule: "default drop"},
			{Time: now, Src: "10.1.0.21", Dst: "198.51.100.2", DstPort: 22},
		}
	}
	d.Conns = func(src, dst netip.Addr) ([]netops.ConntrackFlow, error) {
		return []netops.ConntrackFlow{{Proto: "tcp", OrigSrc: "10.1.0.20", OrigDst: "198.51.100.2", OrigSport: 40000, OrigDport: 22, State: "SYN_SENT"}}, nil
	}
	r, err := Run(context.Background(), d, Query{Src: "10.1.0.20", Dst: "198.51.100.2", Port: 22})
	if err != nil {
		t.Fatal(err)
	}
	if r.Direction != "in" {
		t.Fatalf("direction %s", r.Direction)
	}
	if s := step(r, "log"); s.State != Warn || !strings.HasPrefix(s.Text, "2 lately") {
		t.Errorf("log: %+v", s)
	}
	if s := step(r, "conns"); len(s.Items) != 1 || !strings.Contains(s.Items[0], "SYN_SENT") {
		t.Errorf("conns: %+v", s)
	}
}

func TestQueryChecks(t *testing.T) {
	for _, q := range []Query{{Src: "x", Dst: "10.1.0.1"}, {Src: "10.1.0.1", Dst: "2001:db8::1"}, {Src: "10.1.0.1", Dst: "10.1.0.2", Port: 70000}} {
		if _, err := Run(context.Background(), Deps{}, q); err == nil {
			t.Errorf("%+v accepted", q)
		}
	}
}
