package fwrender

import (
	"strings"
	"testing"

	"github.com/noahzmr/testudo/internal/model"
)

// TestFollowLookups: a resource that follows lookups (docs/decisions/
// 0036-access-by-name.md, DA5) opens the pairs of a peer and an address
// that peer's own lookup answered: the rule of a policy matches its
// peers and the pair set, filled at run time.
func TestFollowLookups(t *testing.T) {
	f := base(t)
	tun := model.Ref[model.WGTunnel]{ID: id(24)}
	f.add(
		&model.FirewallPolicy{Meta: meta(40, "default"), DefaultDeny: true, AllowEstablished: true},
		&model.User{Meta: meta(71, "alice"), Username: "alice", Source: "host"},
		&model.WGPeer{Meta: meta(80, "alice-laptop"), Enabled: true, Tunnel: tun, PublicKey: strings.Repeat("A", 42) + "A=",
			AllowedIPs: []string{"10.8.0.2/32", "fd08::2/128"}, User: model.Ref[model.User]{ID: id(71)}},
		&model.AccessResource{Meta: meta(90, "svc"), Type: "network", Names: []string{"*.svc.corp.example"}, FollowLookups: true, Protocol: "tcp", Ports: "443"},
		&model.AccessPolicy{Meta: meta(95, "svc-for-alice"), Resource: model.Ref[model.AccessResource]{ID: id(90)},
			Users: []model.Ref[model.User]{{ID: id(71)}}, MaxDuration: "8h"},
	)
	o := opts()
	o.Elements = map[string][]string{LookupKey(id(90)): {"10.8.0.2 . 198.51.100.7", "fd08::2 . 2001:db8::7"}}
	out := f.render(o)
	for _, want := range []string{
		"set lk4_svc_000000 {\n\t\ttype ipv4_addr . ipv4_addr\n\t}",
		`iifname "wg0" ip saddr { 10.8.0.2 } ip saddr . ip daddr @lk4_svc_000000 meta l4proto tcp th dport { 443 } counter accept comment "` + id(95) + `"`,
		`iifname "wg0" ip6 saddr { fd08::2 } ip6 saddr . ip6 daddr @lk6_svc_000000 meta l4proto tcp th dport { 443 } counter accept comment "` + id(95) + `"`,
		"add element inet testudo lk4_svc_000000 { 10.8.0.2 . 198.51.100.7 }",
		"add element inet testudo lk6_svc_000000 { fd08::2 . 2001:db8::7 }",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %s\n%s", want, out)
		}
	}
}
