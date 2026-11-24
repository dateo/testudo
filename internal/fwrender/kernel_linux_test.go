//go:build linux

package fwrender

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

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
