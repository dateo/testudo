package eval

import (
	"context"
	"net/netip"
	"testing"

	"github.com/noahzmr/testudo/internal/diagnose"
	"github.com/noahzmr/testudo/internal/policylookup"
)

// TestFixtures: every fixture builds, and its fault shows in the console's
// own lookup and diagnosis.
func TestFixtures(t *testing.T) {
	a := netip.MustParseAddr
	for name, c := range map[string]struct {
		src, dst string
		port     int
		verdict  string
		rule     string
	}{
		"office":            {"10.1.0.25", "10.2.0.10", 443, "accept", "lan-to-web"},
		"office-shadowed":   {"10.1.0.25", "10.2.0.10", 443, "drop", "block-dmz"},
		"office-disabled":   {"10.1.0.25", "10.2.0.10", 443, "drop", ""},
		"office-wrong-port": {"10.1.0.25", "10.2.0.10", 443, "drop", ""},
		"office-no-db-rule": {"10.2.0.10", "10.2.0.20", 5432, "drop", ""},
	} {
		r, done, err := build(name)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		st := r.State()
		site, node := r.Where(st)
		res, err := policylookup.Lookup(st, policylookup.Query{Src: a(c.src), Dst: a(c.dst), Proto: "tcp", Port: c.port, SiteID: site, NodeID: node})
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		got := ""
		if res.Rule != nil {
			got = res.Rule.Name
		}
		if res.Verdict != c.verdict || got != c.rule {
			t.Errorf("%s lookup: %s %q, want %s %q (%+v)", name, res.Verdict, got, c.verdict, c.rule, res)
		}
		rep, err := r.Diagnose(context.Background(), diagnose.Query{Src: c.src, Dst: c.dst, Proto: "tcp", Port: c.port})
		if err != nil {
			t.Fatalf("%s diagnose: %v", name, err)
		}
		want := map[string]string{"accept": "pass", "drop": "block"}[c.verdict]
		if rep.Verdict != want {
			t.Errorf("%s diagnose: %s at %q, want %s", name, rep.Verdict, rep.Where, want)
		}
		done()
	}
	for name := range worlds {
		_, done, err := build(name)
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		done()
	}
}
