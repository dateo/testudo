package model

import (
	"net/netip"
	"slices"
	"strings"
	"testing"
)

func fields(errs []FieldError) string {
	var out []string
	for _, e := range errs {
		out = append(out, e.Field+":"+e.Rule)
	}
	return strings.Join(out, ",")
}

// TestAccessResourceRules: a target or a target host, names that are
// fully qualified and not wildcards yet, https by name through the proxy
// (ADR 0036, DA1).
func TestAccessResourceRules(t *testing.T) {
	for _, c := range []struct {
		name string
		r    AccessResource
		want string
		re   string
	}{
		{"direct", AccessResource{Type: "network", Target: "10.0.0.0/24", Protocol: "any"}, "", ReachDirect},
		{"named", AccessResource{Type: "ssh", Target: "10.0.0.5", Names: []string{"db1.corp.example"}, Protocol: "tcp"}, "", ReachVirtual},
		{"named direct", AccessResource{Type: "ssh", Target: "10.0.0.5", Names: []string{"db1.corp.example"}, Reach: ReachDirect, Protocol: "tcp"}, "", ReachDirect},
		{"no target", AccessResource{Type: "network", Protocol: "any"}, "target:required", ReachDirect},
		{"both targets", AccessResource{Type: "network", Target: "10.0.0.5", TargetHost: Ref[Host]{ID: "h"}, Protocol: "any"}, "target_host:one_of", ReachDirect},
		{"names", AccessResource{Type: "network", TargetHost: Ref[Host]{ID: "h"}, Names: []string{"*.corp.example", "db", "a.example", "A.example."}, Protocol: "any"},
			"names[0]:wildcard,names[1]:fqdn,names[3]:unique", ReachVirtual},
		{"lookups", AccessResource{Type: "network", Names: []string{"*.svc.corp.example", "app.saas.example"}, FollowLookups: true, Protocol: "tcp", Ports: "443"}, "", ReachDirect},
		{"lookups with a target", AccessResource{Type: "ssh", Target: "10.0.0.1", Reach: ReachVirtual, FollowLookups: true, Protocol: "tcp"},
			"target:unused,names:required,follow_lookups:type,reach:follow_lookups", ReachDirect},
		{"host direct", AccessResource{Type: "network", TargetHost: Ref[Host]{ID: "h"}, Protocol: "any"}, "reach:target_host", ReachDirect},
		{"host virtual", AccessResource{Type: "network", TargetHost: Ref[Host]{ID: "h"}, Reach: ReachVirtual, Protocol: "any"}, "", ReachVirtual},
		{"virtual network", AccessResource{Type: "network", Target: "10.0.0.0/24", Reach: ReachVirtual, Protocol: "any"}, "reach:virtual", ReachVirtual},
		{"https", AccessResource{Type: "https", Target: "10.0.0.8", Names: []string{"wiki.corp.example"}, Protocol: "tcp", Ports: "8080",
			Listeners: []Ref[LBService]{{ID: "l"}}, Certificate: Ref[Certificate]{ID: "c"}}, "", ReachProxy},
		{"https without", AccessResource{Type: "https", Target: "10.0.0.8", Reach: ReachDirect, Protocol: "udp", Ports: "8000-8100"},
			"names:required,reach:unused,protocol:https,listeners:required,certificate:required,ports:https", ReachProxy},
		{"listeners on ssh", AccessResource{Type: "ssh", Target: "10.0.0.8", Protocol: "tcp", Listeners: []Ref[LBService]{{ID: "l"}}}, "listeners:unused", ReachDirect},
		{"host key", AccessResource{Type: "ssh", Target: "10.0.0.8", Protocol: "tcp", HostKey: "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIB root@db1\n"}, "", ReachDirect},
		{"bad host key", AccessResource{Type: "ssh", Target: "10.0.0.8", Protocol: "tcp", HostKey: "-----BEGIN OPENSSH PRIVATE KEY-----"}, "host_key:format", ReachDirect},
		{"host key on network", AccessResource{Type: "network", Target: "10.0.0.8", Protocol: "any", HostKey: "ssh-ed25519 AAAA"}, "host_key:unused", ReachDirect},
	} {
		if got := fields(c.r.Rules()); got != c.want {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
		if got := c.r.EffectiveReach(); got != c.re {
			t.Errorf("%s: reach %q, want %q", c.name, got, c.re)
		}
	}
}

func TestAccessSettingsRules(t *testing.T) {
	for pools, want := range map[[2]string]string{
		{"100.70.0.0/16", "fd12:3456:789a::/64"}: "",
		{"", ""}:                                 "",
		{"fd00::/64", "100.70.0.0/16"}:           "virtual_pool_v4:ipv4,virtual_pool_v6:ipv6",
		{"10.0.0.0/31", "2001:db8::/64"}:         "virtual_pool_v4:size,virtual_pool_v6:ula",
		{"127.0.0.0/8", "fd00::/40"}:             "virtual_pool_v4:usable,virtual_pool_v6:size",
	} {
		s := AccessSettings{VirtualPoolV4: pools[0], VirtualPoolV6: pools[1]}
		if got := fields(s.Rules()); got != want {
			t.Errorf("%v: %q, want %q", pools, got, want)
		}
	}
	var none *AccessSettings
	if v4, v6 := none.Pools(); v4.String() != DefaultVirtualPoolV4 || v6.IsValid() {
		t.Errorf("no settings: %s %s", v4, v6)
	}
	if p := netip.MustParsePrefix(NewULA64()); p.Bits() != 64 || !netip.MustParsePrefix("fd00::/8").Contains(p.Addr()) {
		t.Errorf("ULA %s", p)
	}
}

func TestNextFree(t *testing.T) {
	pool := netip.MustParsePrefix("100.70.0.0/30")
	used := map[netip.Addr]bool{}
	var got []string
	for {
		a, ok := NextFree(pool, used)
		if !ok {
			break
		}
		used[a] = true
		got = append(got, a.String())
	}
	// Not the network address, not the broadcast address.
	if !slices.Equal(got, []string{"100.70.0.1", "100.70.0.2"}) {
		t.Fatalf("%v", got)
	}
	if a, ok := NextFree(netip.MustParsePrefix("fd00::/126"), nil); !ok || a.String() != "fd00::1" {
		t.Fatalf("v6 %v %v", a, ok)
	}
}

func TestMatchesName(t *testing.T) {
	r := AccessResource{Names: []string{"*.svc.corp.example", "App.saas.example"}}
	for name, want := range map[string]bool{
		"a.svc.corp.example": true, "x.y.svc.corp.example": true, "svc.corp.example": false,
		"app.saas.example.": true, "www.app.saas.example": false, "other.example": false,
	} {
		if got := r.MatchesName(name); got != want {
			t.Errorf("%s: %v", name, got)
		}
	}
}

// TestBackendTLSRules: an authority and a name go with HTTPS to the
// backends; an authority with checking; not on a pool for TCP (issue #12).
func TestBackendTLSRules(t *testing.T) {
	for _, c := range []struct {
		p    LBBackendPool
		want string
	}{
		{LBBackendPool{BackendTLS: "verify", BackendCA: Ref[CertificateAuthority]{ID: "ca"}, BackendServerName: "app.internal"}, ""},
		{LBBackendPool{BackendTLS: "skip_verify"}, ""},
		{LBBackendPool{BackendServerName: "app.internal"}, "backend_tls:required"},
		{LBBackendPool{BackendTLS: "skip_verify", BackendCA: Ref[CertificateAuthority]{ID: "ca"}}, "backend_ca:unused"},
		{LBBackendPool{BackendTLS: "verify", ProxyProtocol: "v2"}, "backend_tls:tcp"},
	} {
		if got := fields(c.p.Rules()); got != c.want {
			t.Errorf("%+v: %q, want %q", c.p, got, c.want)
		}
	}
	r := AccessResource{Type: "ssh", Target: "10.0.0.1", Protocol: "tcp", BackendTLS: "verify"}
	if got := fields(r.Rules()); got != "backend_tls:unused" {
		t.Errorf("ssh resource with backend TLS: %q", got)
	}
}
