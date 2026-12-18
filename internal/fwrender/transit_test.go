package fwrender

import (
	"strings"
	"testing"

	"github.com/dateo/testudo/internal/mesh"
)

// Transit (ADR 0048): from one fabric tunnel to another, between the
// networks the fabric carries, one rule per address family.
func TestTransitForward(t *testing.T) {
	plan := mesh.Plan{Enabled: true, Transit: true,
		Tunnels: []mesh.Tunnel{{Device: "tm03c0s0"}, {Device: "tm02c0s0"}, {Device: "tm02c0s1"}},
		Accept: map[int][]string{
			0: {"10.2.0.0/24", "10.255.255.2/32", "2001:db8:2::/48"},
			1: {"172.16.2.0/24", "10.2.0.0/24"},
		}}
	got := transitForward(plan)
	want := []string{
		`iifname { "tm02c0s0", "tm02c0s1", "tm03c0s0" } oifname { "tm02c0s0", "tm02c0s1", "tm03c0s0" } ip saddr { 10.2.0.0/24, 10.255.255.2/32, 172.16.2.0/24 } ip daddr { 10.2.0.0/24, 10.255.255.2/32, 172.16.2.0/24 } counter accept comment "fabric: transit"`,
		`iifname { "tm02c0s0", "tm02c0s1", "tm03c0s0" } oifname { "tm02c0s0", "tm02c0s1", "tm03c0s0" } ip6 saddr { 2001:db8:2::/48 } ip6 daddr { 2001:db8:2::/48 } counter accept comment "fabric: transit"`,
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("got\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}
