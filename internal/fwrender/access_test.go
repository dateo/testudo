package fwrender

import (
	"strings"
	"testing"
	"time"

	"github.com/dateo/testudo/internal/model"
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
		&model.AccessPolicy{Meta: meta(95, "svc-for-alice"), Resource: model.Ref[model.AccessResource]{ID: id(90)}, Steps: []model.AccessStep{{Type: model.StepWho, Users: []model.Ref[model.User]{{ID: id(71)}}}, {Type: model.StepGrant, MaxDuration: "8h"}}},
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

// TestAccessStepGuards (ADR 0043): a second factor only for local sign-ins
// makes the policy standing for the OIDC user and a request for the local
// one, on the VPN and from zones alike; the zones' identity selection
// names only the people it is standing for.
func TestAccessStepGuards(t *testing.T) {
	f := base(t)
	tun := model.Ref[model.WGTunnel]{ID: id(24)}
	steps := func(more ...model.AccessStep) []model.AccessStep {
		s := []model.AccessStep{{Type: model.StepWho, Everyone: true}}
		s = append(s, more...)
		return append(s, model.AccessStep{Type: model.StepSecondFactor, When: &model.StepGuard{SignedInThrough: []string{"local"}}},
			model.AccessStep{Type: model.StepGrant, MaxDuration: "8h"})
	}
	f.add(
		&model.FirewallPolicy{Meta: meta(40, "default"), DefaultDeny: true, AllowEstablished: true},
		&model.User{Meta: meta(71, "olga"), Username: "olga", Source: "oidc"},
		&model.User{Meta: meta(72, "lars"), Username: "lars", Source: "local"},
		&model.WGPeer{Meta: meta(80, "olga-laptop"), Enabled: true, Tunnel: tun, PublicKey: strings.Repeat("A", 42) + "A=",
			AllowedIPs: []string{"10.8.0.2/32"}, User: model.Ref[model.User]{ID: id(71)}},
		&model.WGPeer{Meta: meta(81, "lars-laptop"), Enabled: true, Tunnel: tun, PublicKey: strings.Repeat("B", 42) + "B=",
			AllowedIPs: []string{"10.8.0.3/32"}, User: model.Ref[model.User]{ID: id(72)}},
		&model.AccessResource{Meta: meta(90, "db"), Type: "network", Target: "10.50.0.10", Protocol: "tcp", Ports: "5432"},
		&model.AccessResource{Meta: meta(91, "wiki"), Type: "network", Target: "10.50.0.11", Protocol: "tcp", Ports: "443"},
		&model.AccessPolicy{Meta: meta(95, "db-vpn"), Resource: model.Ref[model.AccessResource]{ID: id(90)}, Steps: steps()},
		&model.AccessPolicy{Meta: meta(96, "wiki-lan"), Resource: model.Ref[model.AccessResource]{ID: id(91)},
			Steps: steps(model.AccessStep{Type: model.StepFrom, Zones: []model.Ref[model.Zone]{zone(lan)}})},
	)
	out := f.render(opts())
	if want := `iifname "wg0" ip saddr { 10.8.0.2 } ip daddr 10.50.0.10 meta l4proto tcp th dport { 5432 } counter accept comment "` + id(95) + `"`; !strings.Contains(out, want) {
		t.Errorf("the OIDC user's peer has no standing access:\n%s", out)
	}
	if strings.Contains(out, "10.8.0.3") {
		t.Errorf("the local user's peer got standing access without a second factor:\n%s", out)
	}
	sels := IdentitySelections(f.store.Current(), id(site), id(node))
	s, ok := sels[identityKey([]model.ObjRef{{ID: id(71)}})]
	if !ok || len(s.Users) != 1 || s.Users[0] != id(71) || s.Anyone {
		t.Errorf("the zones' selection is not the OIDC user alone: %+v in %v", s, sels)
	}
}

// TestExclusiveResource (ADR 0043): while a grant to an exclusive
// resource is in force, its user's devices lose their standing access, on
// the VPN and from zones; other people keep theirs; a combinable resource
// leaves standing access as it is.
func TestExclusiveResource(t *testing.T) {
	for _, combinable := range []bool{false, true} {
		f := base(t)
		tun := model.Ref[model.WGTunnel]{ID: id(24)}
		ends := time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC)
		everyone := func(more ...model.AccessStep) []model.AccessStep {
			return append(append([]model.AccessStep{{Type: model.StepWho, Everyone: true}}, more...), model.AccessStep{Type: model.StepGrant, MaxDuration: "8h"})
		}
		f.add(
			&model.FirewallPolicy{Meta: meta(40, "default"), DefaultDeny: true, AllowEstablished: true},
			&model.User{Meta: meta(71, "alice"), Username: "alice", Source: "local"},
			&model.User{Meta: meta(72, "bob"), Username: "bob", Source: "local"},
			&model.WGPeer{Meta: meta(80, "alice-laptop"), Enabled: true, Tunnel: tun, PublicKey: strings.Repeat("A", 42) + "A=",
				AllowedIPs: []string{"10.8.0.2/32"}, User: model.Ref[model.User]{ID: id(71)}},
			&model.WGPeer{Meta: meta(81, "bob-laptop"), Enabled: true, Tunnel: tun, PublicKey: strings.Repeat("B", 42) + "B=",
				AllowedIPs: []string{"10.8.0.3/32"}, User: model.Ref[model.User]{ID: id(72)}},
			&model.AccessResource{Meta: meta(90, "db"), Type: "network", Target: "10.50.0.10", Protocol: "tcp", Ports: "5432", Combinable: combinable},
			&model.AccessResource{Meta: meta(91, "wiki"), Type: "network", Target: "10.50.0.11", Protocol: "tcp", Ports: "443"},
			&model.AccessPolicy{Meta: meta(95, "db-on-request"), Resource: model.Ref[model.AccessResource]{ID: id(90)}, Steps: everyone(model.AccessStep{Type: model.StepApproval})},
			&model.AccessPolicy{Meta: meta(96, "wiki-vpn"), Resource: model.Ref[model.AccessResource]{ID: id(91)}, Steps: everyone()},
			&model.AccessPolicy{Meta: meta(97, "wiki-lan"), Resource: model.Ref[model.AccessResource]{ID: id(91)},
				Steps: everyone(model.AccessStep{Type: model.StepFrom, Zones: []model.Ref[model.Zone]{zone(lan)}})},
			&model.AccessGrant{Meta: meta(99, "db-alice"), Resource: model.Ref[model.AccessResource]{ID: id(90)}, User: model.Ref[model.User]{ID: id(71)},
				Policy: model.Ref[model.AccessPolicy]{ID: id(95)}, Ends: &ends, ApprovedBy: "dave"},
		)
		out := f.render(opts())
		wiki := func(src string) string {
			return `iifname "wg0" ip saddr { ` + src + ` } ip daddr 10.50.0.11 meta l4proto tcp th dport { 443 } counter accept comment "` + id(96) + `"`
		}
		if want := wiki("10.8.0.2, 10.8.0.3"); combinable && !strings.Contains(out, want) {
			t.Errorf("combinable: standing access changed, want %s\n%s", want, out)
		}
		if want := wiki("10.8.0.3"); !combinable && !strings.Contains(out, want) {
			t.Errorf("exclusive: want bob alone on the wiki: %s\n%s", want, out)
		}
		if !strings.Contains(out, `ip saddr { 10.8.0.2 } ip daddr 10.50.0.10`) {
			t.Errorf("combinable=%v: the grant itself does not render:\n%s", combinable, out)
		}
		sels := IdentitySelections(f.store.Current(), id(site), id(node))
		_, bobAlone := sels[identityKey([]model.ObjRef{{ID: id(72)}})]
		if !combinable && !bobAlone {
			t.Errorf("exclusive: the zones' selection is not bob alone: %v", sels)
		}
		if _, anyone := sels[identityKey([]model.ObjRef{{ID: model.AnySignedIn}})]; combinable && !anyone {
			t.Errorf("combinable: the zones' selection is not everyone: %v", sels)
		}
	}
}
