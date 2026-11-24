package policylookup

import (
	"context"
	"fmt"
	"net/netip"
	"testing"

	"github.com/noahzmr/testudo/internal/confstore"
	"github.com/noahzmr/testudo/internal/model"
)

// TestAliasMigrationKeepsEveryVerdict: moving aliases of addresses and
// ports into hosts, services and their groups changes no answer of the
// policy lookup, for connections in and out of every alias.
func TestAliasMigrationKeepsEveryVerdict(t *testing.T) {
	st, err := confstore.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	m := func(n int, name string) model.Meta {
		return model.Meta{ID: id(n), Name: name, Scope: model.ScopeGlobal}
	}
	ar := func(ns ...int) []model.ObjRef {
		var out []model.ObjRef
		for _, n := range ns {
			out = append(out, model.ObjRef{ID: id(n)})
		}
		return out
	}
	for _, e := range []model.Entity{
		&model.FirewallPolicy{Meta: m(1, "default"), DefaultDeny: true},
		&model.Alias{Meta: m(10, "nas"), Type: "host", Entries: []string{"10.0.0.10"}},
		&model.Alias{Meta: m(11, "web"), Type: "host", Entries: []string{"10.0.0.20", "2001:db8::20"}},
		&model.Alias{Meta: m(12, "lab"), Type: "network", Entries: []string{"10.5.0.0/16"}},
		&model.Alias{Meta: m(13, "servers"), Type: "host", Entries: []string{"10.0.0.30"}, Members: []model.Ref[model.Alias]{{ID: id(10)}, {ID: id(11)}}},
		&model.Alias{Meta: m(14, "web-ports"), Type: "port", Entries: []string{"80", "443", "8000-8100"}},
		&model.Alias{Meta: m(15, "dns"), Type: "port", Entries: []string{"53"}},
		&model.Alias{Meta: m(16, "bad"), Type: "url_table", URL: "https://lists.example/bad.txt"},
		&model.FilterRule{Meta: m(20, "drop-bad"), Enabled: true, Sequence: 5, Action: "drop", Direction: "forward", Protocol: "any", Source: model.RefMatches(model.ObjIDs(ar(16))...)},
		&model.FilterRule{Meta: m(21, "lab-web"), Enabled: true, Sequence: 10, Action: "accept", Direction: "forward", Protocol: "tcp",
			Source: model.RefMatches(model.ObjIDs(ar(12))...), Destination: model.RefMatches(model.ObjIDs(ar(13))...), Services: model.RefMatches(model.ObjIDs(ar(14))...)},
		&model.FilterRule{Meta: m(22, "dns-udp"), Enabled: true, Sequence: 20, Action: "accept", Direction: "forward", Protocol: "udp",
			Destination: model.RefMatches(model.ObjIDs(ar(10))...), Services: model.RefMatches(model.ObjIDs(ar(15))...)},
		&model.FilterRule{Meta: m(23, "to-web"), Enabled: true, Sequence: 30, Action: "reject", Direction: "forward", Protocol: "any", Destination: model.RefMatches(model.ObjIDs(ar(11))...)},
	} {
		if _, err := st.Create(context.Background(), "t", e); err != nil {
			t.Fatalf("%s: %v", e.GetMeta().Name, err)
		}
	}
	a := netip.MustParseAddr
	var probes []Query
	for _, src := range []string{"10.5.1.1", "10.9.0.1"} {
		for _, dst := range []string{"10.0.0.10", "10.0.0.20", "2001:db8::20", "10.0.0.30", "10.0.0.99"} {
			for _, proto := range []string{"tcp", "udp", "icmp"} {
				for _, port := range []int{0, 53, 80, 443, 8050, 22} {
					s := src
					if a(dst).Is6() {
						s = "2001:db8:5::1"
					}
					probes = append(probes, Query{Src: a(s), Dst: a(dst), Proto: proto, Port: port})
				}
			}
		}
	}
	answer := func() []string {
		var out []string
		for _, q := range probes {
			r, err := Lookup(st.Current(), q)
			if err != nil {
				t.Fatal(err)
			}
			rule := ""
			if r.Rule != nil {
				rule = r.Rule.Name
			}
			out = append(out, q.Dst.String()+" "+q.Proto+" "+r.Verdict+" "+rule+" "+fmt.Sprint(len(r.Maybe)))
		}
		return out
	}
	before := answer()
	n, err := st.MigrateAddressAliases(context.Background())
	if err != nil || n != 6 {
		t.Fatalf("migration: %d, %v", n, err)
	}
	after := answer()
	for i := range before {
		if before[i] != after[i] {
			t.Errorf("%v: before %q, after %q", probes[i], before[i], after[i])
		}
	}
	cur := st.Current()
	if _, ok := cur.Get(model.KindHost, id(10)); !ok {
		t.Error("nas is a host with its ID")
	}
	if g, ok := cur.Get(model.KindHostGroup, id(13)); !ok || len(g.(*model.HostGroup).Members) != 3 {
		t.Errorf("servers is a group of nas, web and its own entry: %+v", g)
	}
	if v, ok := cur.Get(model.KindService, id(14)); !ok || v.(*model.Service).Protocol != "tcp+udp" {
		t.Errorf("web-ports is a service: %+v", v)
	}
	if _, ok := cur.Get(model.KindAlias, id(16)); !ok {
		t.Error("the URL table stays an alias")
	}
	if n, _ := st.MigrateAddressAliases(context.Background()); n != 0 {
		t.Error("a second run moved something")
	}
}
