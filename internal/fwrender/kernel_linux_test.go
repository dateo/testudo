//go:build linux

package fwrender

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/noahzmr/testudo/internal/model"
	"github.com/noahzmr/testudo/internal/testnet"
)

// TestGoldenRulesetLoadsIntoAKernel gives the ruleset behind the golden file
// to nft: a renderer whose output the kernel refuses is worth nothing,
// however stable its text is.
func TestGoldenRulesetLoadsIntoAKernel(t *testing.T) {
	if testnet.Isolate(t) {
		return
	}
	if _, err := exec.LookPath("nft"); err != nil {
		t.Skip("nft is not installed")
	}
	path := filepath.Join(t.TempDir(), "site.nft")
	if err := os.WriteFile(path, []byte(full(t).render(opts())), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"-c", "-f", path}, {"-f", path}, {"-f", path}} { // twice: reload replaces
		if out, err := exec.Command("nft", args...).CombinedOutput(); err != nil {
			t.Fatalf("nft %s: %v\n%s", strings.Join(args, " "), err, out)
		}
	}
	out, _ := exec.Command("nft", "list", "table", "inet", "testudo").CombinedOutput()
	for _, want := range []string{"dnat ip to 192.0.2.10:8443", "dnat ip6 to [2001:db8::10]:8443", "snat ip to 203.0.113.6",
		"masquerade", "fib saddr . iif oif missing", "ct timeout set", "@a4_blocklist"} {
		if !strings.Contains(string(out), want) {
			t.Errorf("the loaded table lacks %q", want)
		}
	}
	if t.Failed() {
		t.Logf("%s", out)
	}
}

// TestNegatedRulesLoadIntoAKernel: rules with "not" entries (conditions
// with !=, lines pinned to their family) load, and the kernel keeps them.
func TestNegatedRulesLoadIntoAKernel(t *testing.T) {
	if testnet.Isolate(t) {
		return
	}
	if _, err := exec.LookPath("nft"); err != nil {
		t.Skip("nft is not installed")
	}
	path := filepath.Join(t.TempDir(), "negated.nft")
	if err := os.WriteFile(path, []byte(negationFixture(t)), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"-c", "-f", path}, {"-f", path}} {
		if out, err := exec.Command("nft", args...).CombinedOutput(); err != nil {
			t.Fatalf("nft %s: %v\n%s", strings.Join(args, " "), err, out)
		}
	}
	out, _ := exec.Command("nft", "list", "table", "inet", "testudo").CombinedOutput()
	for _, want := range []string{"ip saddr != 10.9.0.0/16", "meta nfproto ipv6", "ip daddr != 192.0.2.10"} {
		if !strings.Contains(string(out), want) {
			t.Errorf("the loaded table lacks %q", want)
		}
	}
	if t.Failed() {
		t.Logf("%s", out)
	}
}

// TestObjectsLoadIntoAKernel: rules over hosts (ranges, a DNS-named host's
// set), host groups and services load.
func TestObjectsLoadIntoAKernel(t *testing.T) {
	if testnet.Isolate(t) {
		return
	}
	if _, err := exec.LookPath("nft"); err != nil {
		t.Skip("nft is not installed")
	}
	frags, err := objectsFixture(t)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "objects.nft")
	if err := os.WriteFile(path, []byte(Assemble(frags, nil)), 0o600); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command("nft", "-f", path).CombinedOutput(); err != nil {
		t.Fatalf("nft -f: %v\n%s", err, out)
	}
	out, _ := exec.Command("nft", "list", "set", "inet", "testudo", "h4_mirror_000000").CombinedOutput()
	if !strings.Contains(string(out), "198.51.100.7") {
		t.Errorf("the name's set:\n%s", out)
	}
}

// TestFromToLoadsIntoAKernel: the From/To model's forms (ADR P2-P5 in
// docs/development/design-system/policy) load into a kernel: This firewall on either side,
// interfaces narrowing a zone, several zones, a location set filled from
// the country data, an exclusion; and new country data refreshes the set
// without touching the rules.
func TestFromToLoadsIntoAKernel(t *testing.T) {
	if testnet.Isolate(t) {
		return
	}
	if _, err := exec.LookPath("nft"); err != nil {
		t.Skip("nft is not installed")
	}
	f := policyBase(t)
	f.add(
		&model.FilterRule{Meta: meta(500, "ssh-from-lan1"), Enabled: true, Action: "accept", FromZones: zs(zone(lan)), FromInterfaces: []model.ObjRef{{ID: id(21)}},
			ToZones: zs(fw), Protocol: "tcp", Services: model.LiteralMatches("22")},
		&model.FilterRule{Meta: meta(501, "updates"), Enabled: true, Action: "accept", FromZones: zs(fw), ToZones: zs(zone(wan)), Protocol: "tcp", Services: model.LiteralMatches("443")},
		&model.FilterRule{Meta: meta(502, "lan-vpn-out"), Enabled: true, Action: "accept", FromZones: zs(zone(lan), zone(vpn)), ToZones: zs(zone(wan)), Protocol: "any"},
		&model.FilterRule{Meta: meta(503, "web-from-de"), Enabled: true, Action: "accept", FromZones: zs(zone(wan)), ToZones: zs(zone(lan)), Protocol: "tcp",
			FromLocations: &model.Locations{Mode: "include", Countries: []string{"DE"}}, Services: model.LiteralMatches("443")},
		&model.FilterRule{Meta: meta(504, "not-de-to-fw"), Enabled: true, Action: "drop", FromZones: zs(zone(wan)), ToZones: zs(fw), Protocol: "any",
			FromLocations: &model.Locations{Mode: "exclude", Countries: []string{"DE"}}},
	)
	f.add(&model.Group{Meta: meta(505, "finance")})
	f.add(&model.FilterRule{Meta: meta(506, "finance-db"), Enabled: true, Action: "accept", FromZones: zs(zone(vpn)), ToZones: zs(zone(lan)),
		FromIdentities: []model.ObjRef{{ID: id(505)}}, Protocol: "tcp", Services: model.LiteralMatches("1433")})
	opt := opts()
	opt.Elements = map[string][]string{"loc:DE|": {"192.0.2.0/24", "2001:db8:de::/48"}, "id:" + id(505): {"10.8.0.14"}}
	frags, err := Build(f.store.Current(), opt)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "fromto.nft")
	if err := os.WriteFile(path, []byte(Assemble(frags, nil)), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"-c", "-f", path}, {"-f", path}} {
		if out, err := exec.Command("nft", args...).CombinedOutput(); err != nil {
			t.Fatalf("nft %s: %v\n%s", strings.Join(args, " "), err, out)
		}
	}
	n4, _ := locNames("loc:DE|")
	list := func(args ...string) string {
		out, _ := exec.Command("nft", append([]string{"list"}, args...)...).CombinedOutput()
		return string(out)
	}
	if s := list("set", "inet", Table, n4); !strings.Contains(s, "192.0.2.0/24") {
		t.Errorf("the location set:\n%s", s)
	}
	before := list("chain", "inet", Table, "forward")
	// Several zones are one set of their devices (the kernel lists it in
	// its own order).
	for _, want := range []string{`"lan0"`, `"lan1"`, `"wg0"`, "ip saddr @" + n4} {
		if !strings.Contains(before, want) {
			t.Errorf("forward lacks %q:\n%s", want, before)
		}
	}
	i4, _ := idNames("id:" + id(505))
	if s := list("set", "inet", Table, i4); !strings.Contains(s, "10.8.0.14") {
		t.Errorf("the identity set:\n%s", s)
	}
	if !strings.Contains(before, "ip saddr @"+i4) {
		t.Errorf("forward lacks the identity match:\n%s", before)
	}
	if in := list("chain", "inet", Table, "input"); !strings.Contains(in, `iifname "lan1"`) || !strings.Contains(in, "ip saddr != @"+n4) {
		t.Errorf("input:\n%s", in)
	}
	// New data: the set's content is replaced, the rules stay as they are.
	opt.Elements["loc:DE|"] = []string{"198.51.100.0/24"}
	frags2, err := Build(f.store.Current(), opt)
	if err != nil {
		t.Fatal(err)
	}
	refresh := filepath.Join(t.TempDir(), "refresh.nft")
	if err := os.WriteFile(refresh, []byte(Elements(frags2, []string{n4}, true)), 0o600); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command("nft", "-f", refresh).CombinedOutput(); err != nil {
		t.Fatalf("refresh: %v\n%s", err, out)
	}
	if s := list("set", "inet", Table, n4); !strings.Contains(s, "198.51.100.0/24") || strings.Contains(s, "192.0.2.0/24") {
		t.Errorf("after the refresh:\n%s", s)
	}
	if after := list("chain", "inet", Table, "forward"); after != before {
		t.Errorf("the refresh changed the rules:\n%s\nwas\n%s", after, before)
	}
}
