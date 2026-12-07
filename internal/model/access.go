package model

import (
	"crypto/rand"
	"fmt"
	"net/netip"
	"regexp"
	"strconv"
	"strings"
)

// Access by name (docs/decisions/0036-access-by-name.md): resources have
// DNS names and, reached by a virtual address, an address of their own
// from the pools of the access settings.

const KindAccessSettings Kind = "access_settings"

func init() {
	register("access-settings", "Access settings", "access/settings", globalOny, func() Entity { return &AccessSettings{} })
}

// The pools a model without access settings, or with empty pools, uses.
// 100.64.0.0/10 is left alone on purpose: providers that use CGNAT and
// Tailscale both take addresses from it.
const DefaultVirtualPoolV4 = "100.70.0.0/16"

// Reach of a resource, as EffectiveReach reports it.
const (
	ReachVirtual = "virtual"
	ReachDirect  = "direct"
	// ReachProxy: an https resource, reached through the proxy by name.
	ReachProxy = "proxy"
)

// AccessSettings are how access works everywhere: the pools the virtual
// addresses of resources come from. There is at most one, global.
type AccessSettings struct {
	_    KindDesc `kind:"name=access_settings,label=Access settings,group=access,perm=access.access_settings,ai=read+propose,risk=high" doc:"AccessSettings are how privileged access works everywhere: the pools the virtual addresses of resources come from. There is at most one, global; it is made with the defaults when the first resource needs a virtual address."`
	Meta `yaml:",inline"`
	// VirtualPoolV4 is the IPv4 network virtual addresses come from.
	VirtualPoolV4 string `json:"virtual_pool_v4,omitempty" yaml:"virtual_pool_v4,omitempty" validate:"omitempty,cidr" ui:"label=Virtual pool (IPv4),order=10,help=The network the IPv4 virtual addresses of resources come from; empty is 100.70.0.0/16; it must not overlap a network of this installation" doc:"The IPv4 network the virtual addresses of resources come from; empty is 100.70.0.0/16. It must not overlap an interface, a tunnel's addresses, a site's networks or a resource's target; clients need it in their tunnel's routes. Changing it gives every resource outside the new pool a new address." sensitive:"none" perm:"field=general" audit:"diff" ai:"read" format:"cidr"`
	// VirtualPoolV6 is the IPv6 network virtual addresses come from.
	VirtualPoolV6 string `json:"virtual_pool_v6,omitempty" yaml:"virtual_pool_v6,omitempty" validate:"omitempty,cidr" ui:"label=Virtual pool (IPv6),order=20,help=A unique local network (fd00::/8) the IPv6 virtual addresses come from; one is generated when the settings are made" doc:"A unique local IPv6 network (in fc00::/7, /48 to /120) the virtual addresses of resources come from. One /64 with a random global ID (RFC 4193) is generated when the settings are made; empty gives resources no IPv6 virtual address." sensitive:"none" perm:"field=general" audit:"diff" ai:"read" format:"cidr"`
}

func (AccessSettings) Kind() Kind { return KindAccessSettings }

// NewULA64 returns a unique local /64 with a random global ID (RFC 4193,
// section 3.2) and subnet 0.
func NewULA64() string {
	var b [16]byte
	b[0] = 0xfd
	if _, err := rand.Read(b[1:6]); err != nil {
		panic(err) // crypto/rand does not fail on supported systems
	}
	return netip.PrefixFrom(netip.AddrFrom16(b), 64).String()
}

// Pools returns the settings' pools; s may be nil (the defaults, IPv4
// only). An unparsable pool is left out: validation refuses it.
func (s *AccessSettings) Pools() (v4, v6 netip.Prefix) {
	p4 := DefaultVirtualPoolV4
	if s != nil && s.VirtualPoolV4 != "" {
		p4 = s.VirtualPoolV4
	}
	v4, _ = netip.ParsePrefix(p4)
	if s != nil && s.VirtualPoolV6 != "" {
		v6, _ = netip.ParsePrefix(s.VirtualPoolV6)
	}
	return v4.Masked(), v6.Masked()
}

// Rules: an IPv4 pool of /8 to /30, an IPv6 pool of unique local
// addresses, /48 to /120.
func (s *AccessSettings) Rules() []FieldError {
	var out []FieldError
	if s.VirtualPoolV4 != "" {
		p, err := netip.ParsePrefix(s.VirtualPoolV4)
		switch {
		case err != nil:
		case !p.Addr().Is4():
			out = append(out, FieldError{Field: "virtual_pool_v4", Rule: "ipv4", Message: "expected an IPv4 network"})
		case p.Bits() < 8 || p.Bits() > 30:
			out = append(out, FieldError{Field: "virtual_pool_v4", Rule: "size", Message: "expected a network from /8 to /30"})
		case p.Addr().IsLoopback() || p.Addr().IsMulticast() || p.Addr().IsLinkLocalUnicast() || !p.Addr().IsGlobalUnicast():
			out = append(out, FieldError{Field: "virtual_pool_v4", Rule: "usable", Message: "loopback, link-local and multicast networks cannot be pools"})
		}
	}
	if s.VirtualPoolV6 != "" {
		p, err := netip.ParsePrefix(s.VirtualPoolV6)
		switch {
		case err != nil:
		case !p.Addr().Is6() || p.Addr().Is4In6():
			out = append(out, FieldError{Field: "virtual_pool_v6", Rule: "ipv6", Message: "expected an IPv6 network"})
		case !netip.MustParsePrefix("fc00::/7").Contains(p.Addr()):
			out = append(out, FieldError{Field: "virtual_pool_v6", Rule: "ula", Message: "expected a unique local network (fd00::/8)"})
		case p.Bits() < 48 || p.Bits() > 120:
			out = append(out, FieldError{Field: "virtual_pool_v6", Rule: "size", Message: "expected a network from /48 to /120"})
		}
	}
	return out
}

// EffectiveReach is how users reach the resource: through the proxy
// (https), by a virtual address, or at the target itself.
func (r *AccessResource) EffectiveReach() string {
	switch {
	case r.Type == "https":
		return ReachProxy
	case r.FollowLookups:
		return ReachDirect
	case r.Reach != "":
		return r.Reach
	case len(r.Targets) > 0:
		return ReachDirect
	case len(r.Names) > 0:
		return ReachVirtual
	default:
		return ReachDirect
	}
}

// TargetRefs and TargetNets are the objects and the typed addresses and
// networks of the resource's more targets.
func (r *AccessResource) TargetRefs() []string { refs, _ := SplitMatches(r.Targets); return refs }
func (r *AccessResource) TargetNets() []string { _, nets := SplitMatches(r.Targets); return nets }

// Rules of a policy beyond its tags: those of its workflow (ADR 0043).
func (p *AccessPolicy) Rules() []FieldError { return p.workflowRules() }

// Rules of a resource beyond its tags.
func (r *AccessResource) Rules() []FieldError {
	var out []FieldError
	add := func(field, rule, msg string) { out = append(out, FieldError{Field: field, Rule: rule, Message: msg}) }
	switch {
	case r.FollowLookups:
		if r.Target != "" || r.TargetHost.ID != "" {
			add("target", "unused", "a resource that follows lookups has no target: what its names resolve to is opened")
		}
		if len(r.Names) == 0 {
			add("names", "required", "a resource that follows lookups needs the names whose answers it opens")
		}
		if r.Type != "network" {
			add("follow_lookups", "type", "only a network resource follows lookups")
		}
		if r.Reach == ReachVirtual {
			add("reach", "follow_lookups", "a resource that follows lookups is reached directly")
		}
	case r.Target == "" && r.TargetHost.ID == "" && len(r.Targets) == 0:
		add("target", "required", "name the target: an address or network, a host, or more targets")
	case r.Target != "" && r.TargetHost.ID != "":
		add("target_host", "one_of", "name either a target address or a target host, not both")
	}
	if len(r.Targets) > 0 {
		out = append(out, checkMatches("targets", r.Targets, false)...)
		for i, m := range r.Targets {
			if m.Negate {
				add(fmt.Sprintf("targets[%d].negate", i), "negate", "a target cannot be negated; name what the resource opens")
			}
		}
		switch {
		case r.Type != "network":
			add("targets", "type", "only a network resource has more targets; a brokered session or a web application has one")
		case r.FollowLookups:
			add("targets", "follow_lookups", "a resource that follows lookups has no targets")
		case r.EffectiveReach() == ReachVirtual:
			add("reach", "targets", "a resource with more targets is reached directly: a virtual address stands for one target")
		case len(r.Names) > 0:
			add("names", "targets", "a resource with more targets has no DNS names: a name answers one address")
		}
	}
	seen := map[string]bool{}
	for i, n := range r.Names {
		field := fmt.Sprintf("names[%d]", i)
		key := strings.ToLower(strings.TrimSuffix(n, "."))
		switch {
		case strings.HasPrefix(n, "*.") && !r.FollowLookups:
			// Only lookups can tell what a wildcard stands for (DA5).
			add(field, "wildcard", "a wildcard name needs follow lookups")
		case !strings.Contains(key, "."):
			add(field, "fqdn", "expected a fully qualified name such as db1.corp.example")
		case seen[key]:
			add(field, "unique", n+" is named twice")
		}
		seen[key] = true
	}
	if r.Type == "https" {
		if len(r.Names) == 0 {
			add("names", "required", "an https resource is reached by its names; name at least one")
		}
		if r.Reach != "" {
			add("reach", "unused", "an https resource is reached through the proxy, not by an address")
		}
		if r.Protocol != "tcp" {
			add("protocol", "https", "an https resource is a tcp backend")
		}
		if len(r.Listeners) == 0 {
			add("listeners", "required", "an https resource is offered on at least one proxy service")
		}
		if r.Certificate.ID == "" {
			add("certificate", "required", "an https resource needs a certificate for its names")
		}
		if _, err := strconv.Atoi(r.Ports); err != nil {
			add("ports", "https", "an https resource names the one port its backend answers on, such as 8080")
		}
	} else if len(r.Listeners) > 0 || r.Certificate.ID != "" {
		add("listeners", "unused", "proxy services and a certificate are for https resources")
	}
	if r.Type != "https" && (r.BackendTLS != "" || r.BackendCA.ID != "" || r.BackendServerName != "") {
		add("backend_tls", "unused", "HTTPS to the backend is for https resources")
	} else {
		out = append(out, BackendTLSRules(r.BackendTLS, r.BackendCA.ID, r.BackendServerName)...)
	}
	if r.HostKey != "" {
		switch {
		case r.Type != "ssh":
			add("host_key", "unused", "a host key is for ssh resources")
		case !hostKeyRe.MatchString(strings.TrimSpace(r.HostKey)):
			add("host_key", "format", "expected a public host key such as ssh-ed25519 AAAA… (the content of a ssh_host_*_key.pub file)")
		}
	}
	if r.TargetHost.ID != "" && r.Target == "" && r.EffectiveReach() == ReachDirect {
		// Grants are cut off, counted and recorded at one address; a host's
		// addresses (and the ones its names follow) are reached through a
		// virtual address that stands for them.
		add("reach", "target_host", "a target host is reached by a virtual address; give the resource a name or set reach to virtual")
	}
	if r.EffectiveReach() == ReachVirtual && r.Target != "" {
		if p, err := netip.ParsePrefix(r.Target); err == nil && !p.IsSingleIP() {
			add("reach", "virtual", "a virtual address stands for one target address; a network is reached directly")
		}
	}
	return out
}

// NextFree returns the lowest address of pool that is not in used,
// leaving out the pool's first address and, for IPv4, its last (the
// network and broadcast addresses of a subnet). It reports false when the
// pool is full.
func NextFree(pool netip.Prefix, used map[netip.Addr]bool) (netip.Addr, bool) {
	if !pool.IsValid() {
		return netip.Addr{}, false
	}
	last := lastAddr(pool)
	for a := pool.Addr().Next(); a.IsValid() && pool.Contains(a); a = a.Next() {
		if a == last && a.Is4() {
			break
		}
		if !used[a] {
			return a, true
		}
	}
	return netip.Addr{}, false
}

func lastAddr(p netip.Prefix) netip.Addr {
	b := p.Masked().Addr().AsSlice()
	for i := p.Bits(); i < len(b)*8; i++ {
		b[i/8] |= 0x80 >> (i % 8)
	}
	a, _ := netip.AddrFromSlice(b)
	return a
}

// MatchesName reports whether a name is one of the resource's names, or
// below a wildcard of them (one label or more).
func (r *AccessResource) MatchesName(name string) bool {
	name = strings.ToLower(strings.TrimSuffix(name, "."))
	for _, n := range r.Names {
		n = strings.ToLower(strings.TrimSuffix(n, "."))
		if rest, ok := strings.CutPrefix(n, "*."); ok {
			if strings.HasSuffix(name, "."+rest) {
				return true
			}
		} else if n == name {
			return true
		}
	}
	return false
}

// hostKeyRe is a public host key line: its type, its base64 key and an
// optional comment.
var hostKeyRe = regexp.MustCompile(`^(ssh-ed25519|ecdsa-sha2-nistp(256|384|521)|ssh-rsa|sk-ssh-ed25519@openssh\.com) [A-Za-z0-9+/]+={0,2}( [^\n]*)?$`)

// BackendTLSRules: an authority and a name go with HTTPS to the backend,
// and an authority with checking it.
func BackendTLSRules(mode, ca, name string) []FieldError {
	var out []FieldError
	switch {
	case mode == "" && (ca != "" || name != ""):
		out = append(out, FieldError{Field: "backend_tls", Rule: "required", Message: "a backend authority or name needs HTTPS to the backend"})
	case mode == "skip_verify" && ca != "":
		out = append(out, FieldError{Field: "backend_ca", Rule: "unused", Message: "without the check, no authority is asked; choose verify"})
	}
	return out
}

// Rules of a backend pool beyond its tags.
func (p *LBBackendPool) Rules() []FieldError {
	out := BackendTLSRules(p.BackendTLS, p.BackendCA.ID, p.BackendServerName)
	if p.BackendTLS != "" && p.ProxyProtocol != "" {
		out = append(out, FieldError{Field: "backend_tls", Rule: "tcp", Message: "HTTPS to the backends is for HTTP services; a TCP service passes TLS through"})
	}
	return out
}

// GrantsInForce says which grants are in force: privileged access never
// combines networks. Every resource counts as a network of its own (a
// host, a load balancer's destination, an ssh, rdp or https target), so a
// user holds one grant at a time: of their grants the newest (made last)
// is in force, and the others wait, cut off, until it ends and is
// removed. Standing access from a policy is not a grant and is not
// affected, unless the grant in force opens an exclusive resource
// (ExclusiveHolders). The answer maps a grant's ID to whether it is in force.
func GrantsInForce(grants []*AccessGrant) map[string]bool {
	newest := map[string]*AccessGrant{}
	for _, g := range grants {
		if cur := newest[g.User.ID]; cur == nil || madeAfter(g, cur) {
			newest[g.User.ID] = g
		}
	}
	out := make(map[string]bool, len(grants))
	for _, g := range grants {
		out[g.ID] = newest[g.User.ID] == g
	}
	return out
}

// madeAfter orders grants by when they were made; the ID breaks a tie so
// every member decides alike.
func madeAfter(a, b *AccessGrant) bool {
	if !a.CreatedAt.Equal(b.CreatedAt) {
		return a.CreatedAt.After(b.CreatedAt)
	}
	return a.ID > b.ID
}

// ExclusiveHolders map each user whose grant in force opens an exclusive
// resource (one that is not combinable) to that resource (ADR 0043): while
// it lasts, the user's devices reach nothing else through Testudo, no
// standing access either. resource finds a resource by id; nil when gone.
func ExclusiveHolders(grants []*AccessGrant, resource func(id string) *AccessResource) map[string]string {
	out := map[string]string{}
	inForce := GrantsInForce(grants)
	for _, g := range grants {
		if !inForce[g.ID] {
			continue
		}
		if r := resource(g.Resource.ID); r != nil && !r.Combinable {
			out[g.User.ID] = r.ID
		}
	}
	return out
}
