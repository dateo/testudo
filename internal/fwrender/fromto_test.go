package fwrender

import (
	"context"
	"regexp"
	"strings"
	"testing"

	"github.com/noahzmr/testudo/internal/model"
)

// Rules of the From/To model (ADR P2-P4 in docs/development/design-system/policy).

var fw = model.Ref[model.Zone]{ID: model.ThisFirewall}

func zs(refs ...model.Ref[model.Zone]) []model.Ref[model.Zone] { return refs }

// chainLines are the rendered lines of one chain that carry a rule's id.
func chainLines(t *testing.T, text, chain, ruleID string) []string {
	t.Helper()
	start := strings.Index(text, "chain "+chain+" {")
	if start < 0 {
		t.Fatalf("no chain %s", chain)
	}
	end := strings.Index(text[start:], "\n\t}")
	var out []string
	for _, l := range strings.Split(text[start:start+end], "\n") {
		if strings.Contains(l, `"`+ruleID+`"`) {
			out = append(out, strings.TrimSpace(l))
		}
	}
	return out
}

// policyBase is base with a policy, which a table needs.
func policyBase(t *testing.T) *fixture {
	f := base(t)
	f.add(&model.FirewallPolicy{Meta: meta(40, "default"), DefaultDeny: true, AllowEstablished: true, DropInvalid: true})
	return f
}

func render(t *testing.T, f *fixture) string {
	t.Helper()
	b, err := Render(f.store.Current(), opts())
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestChainsFromZones(t *testing.T) {
	f := policyBase(t)
	f.add(
		&model.FilterRule{Meta: meta(400, "to-fw"), Enabled: true, Action: "accept", FromZones: zs(zone(lan)), ToZones: zs(fw), Protocol: "tcp", Services: model.LiteralMatches("22")},
		&model.FilterRule{Meta: meta(401, "from-fw"), Enabled: true, Action: "accept", FromZones: zs(fw), ToZones: zs(zone(wan)), Protocol: "udp", Services: model.LiteralMatches("123")},
		&model.FilterRule{Meta: meta(402, "to-fw-and-dmz"), Enabled: true, Action: "accept", FromZones: zs(zone(lan)), ToZones: zs(fw, zone(vpn)), Protocol: "tcp", Services: model.LiteralMatches("443")},
		&model.FilterRule{Meta: meta(403, "any-any"), Enabled: true, Action: "drop", Protocol: "icmp"},
		&model.FilterRule{Meta: meta(404, "any-to-fw"), Enabled: true, Action: "drop", ToZones: zs(fw), Protocol: "any"},
	)
	text := render(t, f)
	for _, c := range []struct {
		rule            int
		input, fwd, out int
		want            []string
	}{
		{400, 1, 0, 0, []string{`iifname @z_lan`, `th dport { 22 }`}},
		{401, 0, 0, 1, []string{`oifname @z_wan`}},
		{402, 1, 1, 0, []string{`iifname @z_lan`, `oifname @z_vpn`}},
		{403, 0, 1, 0, nil},
		{404, 1, 0, 0, nil},
	} {
		in, fd, out := chainLines(t, text, "input", id(c.rule)), chainLines(t, text, "forward", id(c.rule)), chainLines(t, text, "output", id(c.rule))
		if len(in) != c.input || len(fd) != c.fwd || len(out) != c.out {
			t.Errorf("rule %d: input %v forward %v output %v", c.rule, in, fd, out)
		}
		all := strings.Join(append(append(in, fd...), out...), "\n")
		for _, w := range c.want {
			if !strings.Contains(all, w) {
				t.Errorf("rule %d: no %q in\n%s", c.rule, w, all)
			}
		}
	}
	// The input part of a rule to This firewall and a zone carries no
	// output interface: the kernel has none there.
	if in := chainLines(t, text, "input", id(402)); strings.Contains(strings.Join(in, ""), "oifname") {
		t.Errorf("oifname in input: %v", in)
	}
}

func TestInterfacesNarrowTheirZone(t *testing.T) {
	f := policyBase(t)
	lan1 := model.ObjRef{ID: id(21)} // lan1 is in lan
	wan0 := model.ObjRef{ID: id(22)} // wan0 is in wan
	f.add(
		// One zone narrowed to one of its two interfaces.
		&model.FilterRule{Meta: meta(410, "lan1-only"), Enabled: true, Action: "accept", FromZones: zs(zone(lan)), FromInterfaces: []model.ObjRef{lan1}, ToZones: zs(zone(wan)), Protocol: "any"},
		// Two zones, one narrowed: lan stays whole, wan is wan0 only.
		&model.FilterRule{Meta: meta(411, "lan-and-wan0"), Enabled: true, Action: "accept", FromZones: zs(zone(lan), zone(wan)), FromInterfaces: []model.ObjRef{wan0}, ToZones: zs(zone(vpn)), Protocol: "any"},
		// Interfaces without zones.
		&model.FilterRule{Meta: meta(412, "just-wan0"), Enabled: true, Action: "drop", FromInterfaces: []model.ObjRef{wan0}, Protocol: "any"},
		// Two whole zones.
		&model.FilterRule{Meta: meta(413, "two-zones"), Enabled: true, Action: "accept", FromZones: zs(zone(lan), zone(vpn)), ToZones: zs(zone(wan)), Protocol: "any"},
	)
	text := render(t, f)
	for rule, want := range map[int]string{
		410: `iifname "lan1" oifname @z_wan`,
		411: `iifname { "lan0", "lan1", "wan0" } oifname @z_vpn`,
		412: `iifname "wan0"`,
		413: `iifname { "lan0", "lan1", "wg0" } oifname @z_wan`,
	} {
		got := chainLines(t, text, "forward", id(rule))
		if len(got) != 1 || !strings.HasPrefix(got[0], want) {
			t.Errorf("rule %d: %v, want %q…", rule, got, want)
		}
	}
	// An interface outside the side's zones is refused by the store.
	_, err := f.store.Create(context.Background(), "test", &model.FilterRule{Meta: meta(414, "wrong-zone"), Enabled: true, Action: "accept",
		FromZones: zs(zone(lan)), FromInterfaces: []model.ObjRef{wan0}, Protocol: "any"})
	if err == nil || !strings.Contains(err.Error(), "in none of the zones") {
		t.Errorf("an interface of another zone: %v", err)
	}
}

func TestLocations(t *testing.T) {
	f := policyBase(t)
	f.add(&model.GeoRegion{Meta: meta(420, "dach"), Countries: []string{"DE", "AT", "CH"}})
	f.add(
		&model.FilterRule{Meta: meta(421, "web-from-de-at"), Enabled: true, Action: "accept", FromZones: zs(zone(wan)), ToZones: zs(zone(lan)), Protocol: "tcp",
			FromLocations: &model.Locations{Mode: "include", Countries: []string{"de", "AT"}}, Services: model.LiteralMatches("443")},
		&model.FilterRule{Meta: meta(422, "not-dach"), Enabled: true, Action: "drop", FromZones: zs(zone(wan)), ToZones: zs(fw), Protocol: "any",
			FromLocations: &model.Locations{Mode: "exclude", Regions: []model.Ref[model.GeoRegion]{{ID: id(420)}}}},
		&model.FilterRule{Meta: meta(423, "to-an-as"), Enabled: true, Action: "reject", FromZones: zs(zone(lan)), ToZones: zs(zone(wan)), Protocol: "any",
			ToLocations: &model.Locations{Mode: "include", ASNs: []string{"AS14061"}}},
		// The same selection as 421, in another order: the same sets.
		&model.FilterRule{Meta: meta(424, "same-countries"), Enabled: true, Action: "accept", FromZones: zs(zone(wan)), ToZones: zs(fw), Protocol: "tcp",
			FromLocations: &model.Locations{Mode: "include", Countries: []string{"AT", "DE"}}, Services: model.LiteralMatches("22")},
	)
	opt := opts()
	opt.Elements = map[string][]string{
		"loc:AT,DE|":    {"192.0.2.0/24", "2001:db8:de::/48"},
		"loc:AT,CH,DE|": {"198.51.100.0/24"},
		"loc:|AS14061":  {"203.0.113.0/24"},
	}
	b, err := Render(f.store.Current(), opt)
	if err != nil {
		t.Fatal(err)
	}
	text := string(b)
	n4, n6 := locNames("loc:AT,DE|")
	r4, _ := locNames("loc:AT,CH,DE|")
	a4, a6 := locNames("loc:|AS14061")
	for _, c := range []struct {
		chain string
		rule  int
		want  []string
	}{
		// Include: each family's line asks for its set.
		{"forward", 421, []string{"ip saddr @" + n4, "ip6 saddr @" + n6}},
		// Exclude: "not in the set"; an address without a known country
		// is in no set, so it is excluded from nothing and matches.
		{"input", 422, []string{"ip saddr != @" + r4}},
		{"forward", 423, []string{"ip daddr @" + a4, "ip6 daddr @" + a6}},
		{"input", 424, []string{"ip saddr @" + n4}},
	} {
		got := strings.Join(chainLines(t, text, c.chain, id(c.rule)), "\n")
		for _, w := range c.want {
			if !strings.Contains(got, w+" ") {
				t.Errorf("rule %d: no %q in\n%s", c.rule, w, got)
			}
		}
	}
	// One pair of sets per selection, filled from Elements.
	if n := len(regexp.MustCompile(`set loc4_`).FindAllString(text, -1)); n != 3 {
		t.Errorf("%d IPv4 location sets, want 3", n)
	}
	f2, err := Build(f.store.Current(), opt)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(f2.Dynamic[n4], " "); got != "192.0.2.0/24" {
		t.Errorf("%s = %q", n4, got)
	}
	if got := strings.Join(f2.Dynamic[n6], " "); got != "2001:db8:de::/48" {
		t.Errorf("%s = %q", n6, got)
	}
	// New data changes the sets' content and nothing else: the stage then
	// flushes and fills them without loading the rules (contentOnly).
	opt.Elements["loc:AT,DE|"] = []string{"192.0.2.0/24", "192.0.2.128/25", "2001:db8:de::/48"}
	f3, err := Build(f.store.Current(), opt)
	if err != nil {
		t.Fatal(err)
	}
	if Assemble(f2, nil) == Assemble(f3, nil) {
		t.Fatal("the content did not change")
	}
	f3.Dynamic, f2.Dynamic = nil, nil
	if Assemble(f2, nil) != Assemble(f3, nil) {
		t.Error("new location data changed more than the sets' content")
	}
	if el := Elements(f3Dyn(t, f, opt), []string{n4}, true); !strings.HasPrefix(el, "flush set inet "+Table+" "+n4+"\nadd element") {
		t.Errorf("refresh: %q", el)
	}
	// The engine's view of the selections matches the renderer's.
	sel := LocationSelections(f.store.Current(), id(site), id(node))
	if len(sel) != 3 || len(sel["loc:AT,CH,DE|"].Countries) != 3 {
		t.Errorf("selections: %+v", sel)
	}
}

func f3Dyn(t *testing.T, f *fixture, opt Options) Fragments {
	t.Helper()
	fr, err := Build(f.store.Current(), opt)
	if err != nil {
		t.Fatal(err)
	}
	return fr
}

// TestIdentitySets (ADR I3, I4): a rule's users and groups are one set per
// selection, a condition of each family's line; nobody signed in is an
// empty set (the rule matches nothing); new bindings change only the
// set's content.
func TestIdentitySets(t *testing.T) {
	f := policyBase(t)
	f.add(&model.Group{Meta: meta(600, "finance")})
	f.add(&model.FilterRule{Meta: meta(601, "finance-db"), Enabled: true, Action: "accept", FromZones: zs(zone(vpn)), ToZones: zs(zone(lan)),
		FromIdentities: []model.ObjRef{{ID: id(600)}}, Protocol: "tcp", Services: model.LiteralMatches("1433")})
	opt := opts()
	key := "id:" + id(600)
	n4, n6 := idNames(key)
	b, err := Render(f.store.Current(), opt)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Join(chainLines(t, string(b), "forward", id(601)), "\n")
	if !strings.Contains(lines, "ip saddr @"+n4+" ") || !strings.Contains(lines, "ip6 saddr @"+n6+" ") {
		t.Errorf("the rule's lines:\n%s", lines)
	}
	f1, _ := Build(f.store.Current(), opt)
	if len(f1.Dynamic[n4]) != 0 {
		t.Errorf("nobody signed in, yet %v", f1.Dynamic[n4])
	}
	opt.Elements = map[string][]string{key: {"10.8.0.14", "fd00::14"}}
	f2, _ := Build(f.store.Current(), opt)
	if strings.Join(f2.Dynamic[n4], ",") != "10.8.0.14" || strings.Join(f2.Dynamic[n6], ",") != "fd00::14" {
		t.Errorf("the set: %v %v", f2.Dynamic[n4], f2.Dynamic[n6])
	}
	f1.Dynamic, f2.Dynamic = nil, nil
	if Assemble(f1, nil) != Assemble(f2, nil) {
		t.Error("a new binding changed more than the set's content")
	}
}

// A location that leaves out hosting networks (ADR 0032, E10): the rule
// matches outside one shared set per kind, whatever its countries' mode,
// and the set holds the kind's ranges.
func TestExcludeNetworkKinds(t *testing.T) {
	f := policyBase(t)
	f.add(
		&model.FilterRule{Meta: meta(431, "ssh-from-de-people"), Enabled: true, Action: "accept", FromZones: zs(zone(wan)), ToZones: zs(fw), Protocol: "tcp",
			FromLocations: &model.Locations{Mode: "include", Countries: []string{"DE"}, ExcludeNetworkKinds: []string{"hosting", "cloud"}}, Services: model.LiteralMatches("22")},
		&model.FilterRule{Meta: meta(432, "web-not-hosting"), Enabled: true, Action: "accept", FromZones: zs(zone(wan)), ToZones: zs(fw), Protocol: "tcp",
			FromLocations: &model.Locations{ExcludeNetworkKinds: []string{"hosting"}}, Services: model.LiteralMatches("443")},
	)
	opt := opts()
	opt.Elements = map[string][]string{"loc:DE|": {"192.0.2.0/24"}, NetworkKindKey("hosting"): {"198.51.100.0/24", "2001:db8:5::/48"}, NetworkKindKey("cloud"): {"203.0.113.0/24"}}
	b, err := Render(f.store.Current(), opt)
	if err != nil {
		t.Fatal(err)
	}
	text := string(b)
	for _, want := range []string{"ip saddr != @nk4_hosting", "ip saddr != @nk4_cloud", "ip6 saddr != @nk6_hosting",
		"set nk4_hosting", "198.51.100.0/24", "2001:db8:5::/48", "203.0.113.0/24"} {
		if !strings.Contains(text, want) {
			t.Errorf("no %q in\n%s", want, text)
		}
	}
	if strings.Count(text, "set nk4_hosting {") != 1 {
		t.Errorf("the hosting set is declared more than once")
	}
	if got := NetworkKindsUsed(f.store.Current(), "", ""); len(got) != 2 || got[0] != "cloud" || got[1] != "hosting" {
		t.Errorf("kinds used: %v", got)
	}
}
