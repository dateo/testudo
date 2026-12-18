// Package fwrender turns the configuration model into one nftables ruleset
// for one node: zones as interface sets, aliases as address and port sets,
// ordered filter rules, the lock-out baseline, and NAT.
//
// Render is pure: the same state and options always give the same text,
// which is what the golden files pin down. Applying the text is the job of
// internal/fwstage.
package fwrender

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/dateo/testudo/internal/confstore"
	"github.com/dateo/testudo/internal/harender"
	"github.com/dateo/testudo/internal/intel"
	"github.com/dateo/testudo/internal/mesh"
	"github.com/dateo/testudo/internal/model"
	"github.com/dateo/testudo/internal/svcrender"
)

// Table is the nftables table this package owns, in the inet family so IPv4
// and IPv6 share every rule.
const Table = "testudo"

// Options are the node-local facts the model does not hold.
type Options struct {
	SiteID, NodeID string
	// ProtectedTCPPorts stay open on the input chain whatever the model
	// says (SSH, the web UI). They are the last line against a lock-out.
	// With Running set, the running policy already contains them.
	ProtectedTCPPorts []int
	// ClusterTCPPorts are those of ProtectedTCPPorts that are the
	// cluster's own (consensus and member API): open from every zone even
	// where the policy keeps management to its management zones.
	ClusterTCPPorts []int
	// Elements holds the current content of aliases that are filled at run
	// time (URL tables, GeoIP), by alias id. They are rendered into the sets
	// so that a full reload does not empty them.
	Elements map[string][]string
	// BackendDown names the backends ("host:port") of kernel-mode load
	// balancing that failed their health check; they get no new connections.
	BackendDown map[string]bool
	// Now is the moment the rules are rendered for: a temporary rule whose
	// end is past is left out (ADR O7). Zero is the present.
	Now time.Time
	// Present reports whether a device exists; the flowtable can only
	// name devices that do. Nil takes every device the model names.
	Present func(dev string) bool
}

// Running is the part of the ruleset that does not come from the model: the
// firewall manager's defaults, its baseline, and the rules owned by the
// operator's direct edits, WireGuard peers and access grants. When it is
// given, those rules are rendered ahead of the model's in the same chains,
// and the manager's defaults decide the chain policies.
type Running struct {
	// DropLegacyTables removes the tables the old firewall manager used to
	// own, in the same transaction that installs this one.
	DropLegacyTables bool
}

// Fragments is the model's contribution to the ruleset, rendered but not yet
// combined with anything else. It is what the apply stage keeps, so that the
// ruleset can be assembled again when the running side changes.
type Fragments struct {
	// HasPolicy says whether the model defines a firewall policy for this
	// node. Without one, and without a running side, there is nothing to do.
	HasPolicy bool             `json:"has_policy"`
	Policy    PolicyFragment   `json:"policy"`
	Sets      string           `json:"sets"`
	Chains    map[string]Chain `json:"chains"`
	Pre       []string         `json:"prerouting"`
	Post      []string         `json:"postrouting"`
	// IPS sends the forwarded traffic the filter accepted to Suricata.
	IPS []string `json:"ips,omitempty"`
	// Dynamic holds the elements of the sets of run-time aliases, by set
	// name. They are loaded after the table in the same transaction and
	// are not part of its generation, so a new version of a list can be
	// loaded into its set alone.
	Dynamic map[string][]string `json:"dynamic,omitempty"`
	// Flowtable is the fast path's definition, Offload the forward
	// chain's lines that put established flows on it.
	Flowtable string   `json:"flowtable,omitempty"`
	Offload   []string `json:"offload,omitempty"`
	// OffloadWanted: the policy wants the fast path, which names only the
	// devices present when the ruleset is built.
	OffloadWanted bool `json:"offload_wanted,omitempty"`
	// Raw are the lines of the chain before connection tracking: the
	// connection attempts the SYN proxy answers are not tracked.
	Raw []string `json:"raw,omitempty"`
}

// SynProxy reports whether a rule uses the SYN proxy; connection tracking
// must then refuse TCP connections it did not see begin.
func (f Fragments) SynProxy() bool { return len(f.Raw) > 0 }

// PolicyFragment is the model's firewall policy in rendered form.
type PolicyFragment struct {
	DefaultDeny bool     `json:"default_deny"`
	Baseline    []string `json:"baseline_input"` // input-chain baseline lines
	Stateful    []string `json:"stateful"`       // established / invalid lines
	LogPrefix   string   `json:"log_prefix"`     // empty: dropped packets are not logged
	// Timeouts holds the connection-tracking timeout objects and Tracking
	// the rules that attach them; both are empty for kernel defaults.
	Timeouts string   `json:"ct_timeouts"`
	Tracking []string `json:"ct_tracking"`
	SynFlood bool     `json:"syn_flood_guard"`
}

// Chain is the model's part of one filter chain.
type Chain struct {
	// Proxy are the SYN proxy's lines, ahead of the stateful ones that
	// drop what connection tracking finds invalid.
	Proxy    []string `json:"proxy,omitempty"`
	Guards   []string `json:"guards"`    // anti-spoofing, ahead of every rule
	Rules    []string `json:"rules"`     // the ordered filter rules
	Tail     []string `json:"tail"`      // always at the end (traffic inside a zone)
	TailOpen []string `json:"tail_open"` // zone defaults, used when the chain policy is accept
}

type renderer struct {
	st   *confstore.State
	opt  Options
	b    strings.Builder
	errs []string

	zones   map[string]*model.Zone
	aliases map[string]*model.Alias
	// Hosts, services and their groups, by ID (objects.go).
	hosts         map[string]*model.Host
	hostGroups    map[string]*model.HostGroup
	services      map[string]*model.Service
	serviceGroups map[string]*model.ServiceGroup
	zoneIfs       map[string][]string // zone id -> device names
	// paused maps users with a grant in force to a resource that pauses
	// standing access to that grant (ADR 0045); filled on first use.
	paused map[string]*model.AccessGrant
	// vips are an enabled HA pair's virtual addresses (CIDR): a
	// reflection leaves out those not on the forward's own interfaces.
	vips []string
	// locSets and idSets are the location and identity selections the
	// rules use, by key.
	locSets, idSets map[string]bool
	// gateSets are the gate sets the access rules use (ADR 0043).
	gateSets map[string]bool
	// kindSets are the network kinds the rules leave out (ADR 0032, E10).
	kindSets map[string]bool
	// ifDev and ifZone are each interface's and tunnel's device and zone,
	// by ID: what a rule's From and To interfaces narrow (ADR P2).
	ifDev, ifZone map[string]string

	// The SYN proxy's lines: by chain, and before connection tracking.
	proxy map[string][]string
	raw   []string
}

// effective returns the objects of one kind that apply to the node, with
// site and node overrides resolved, ordered by name.
func effective[T model.Entity](r *renderer, kind model.Kind) []T {
	var out []T
	for _, e := range r.st.List(kind) {
		if !model.AppliesTo(e, r.opt.SiteID, r.opt.NodeID) {
			continue
		}
		eff, _, err := model.Effective(e, r.opt.SiteID, r.opt.NodeID)
		if err != nil {
			r.errs = append(r.errs, fmt.Sprintf("%s %q: %v", kind, e.GetMeta().Name, err))
			continue
		}
		// An interface reference reads as the device it names here.
		r.st.ResolveDevices(eff, r.opt.SiteID, r.opt.NodeID)
		out = append(out, eff.(T))
	}
	return out
}

// ident builds an nftables identifier that is readable and cannot collide:
// the sanitised name plus the start of the object's UUID.
func ident(prefix string, m *model.Meta) string {
	var sb strings.Builder
	for _, c := range m.Name {
		switch {
		case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z', c >= '0' && c <= '9':
			sb.WriteRune(c)
		default:
			sb.WriteByte('_')
		}
	}
	name := sb.String()
	if len(name) > 40 {
		name = name[:40]
	}
	return prefix + "_" + name + "_" + strings.ReplaceAll(m.ID, "-", "")[:6]
}

func quote(s string) string {
	return `"` + strings.NewReplacer(`\`, ``, `"`, ``, "\n", " ").Replace(s) + `"`
}

func isV6(s string) bool {
	host := s
	if i := strings.IndexByte(s, '/'); i >= 0 {
		host = s[:i]
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.To4() == nil
}

// Render returns the complete ruleset for the node from the model alone. A
// model without a firewall policy for this node renders to a table that
// filters nothing and only has the kernel track connections (trackOnly).
func Render(st *confstore.State, opt Options) ([]byte, error) {
	f, err := Build(st, opt)
	if err != nil {
		return nil, err
	}
	return []byte(Assemble(f, nil)), nil
}

// Build renders the model's fragments for one node.
func Build(st *confstore.State, opt Options) (Fragments, error) {
	r := &renderer{st: st, opt: opt, zones: map[string]*model.Zone{}, aliases: map[string]*model.Alias{},
		zoneIfs: map[string][]string{}, ifDev: map[string]string{}, ifZone: map[string]string{}}
	f := Fragments{Chains: map[string]Chain{}}
	for _, z := range effective[*model.Zone](r, model.KindZone) {
		r.zones[z.ID] = z
	}
	for _, a := range effective[*model.Alias](r, model.KindAlias) {
		r.aliases[a.ID] = a
	}
	r.loadObjects()
	for _, i := range effective[*model.Interface](r, model.KindInterface) {
		if i.Enabled && i.Zone.ID != "" {
			r.zoneIfs[i.Zone.ID] = append(r.zoneIfs[i.Zone.ID], i.Device)
		}
		if i.Enabled {
			r.ifDev[i.ID], r.ifZone[i.ID] = i.Device, i.Zone.ID
		}
	}
	for _, t := range effective[*model.WGTunnel](r, model.KindWGTunnel) {
		if t.Enabled {
			r.zoneIfs[t.Zone.ID] = append(r.zoneIfs[t.Zone.ID], t.Device)
			r.ifDev[t.ID], r.ifZone[t.ID] = t.Device, t.Zone.ID
		}
	}
	// The fabric's tunnels are in the fabric's zone, so rules about traffic
	// between the sites are written against that zone.
	plan, perr := mesh.Build(r.st, opt.SiteID, opt.NodeID)
	if perr != nil {
		r.errs = append(r.errs, perr.Error())
	}
	if plan.Enabled {
		r.zoneIfs[plan.Fabric.Zone.ID] = append(r.zoneIfs[plan.Fabric.Zone.ID], plan.Devices()...)
	}
	// An HA pair needs VRRP on its interfaces and the partner's state sync.
	// A pair that does not render opens nothing; the HA stage reports why.
	ha, _ := harender.Render(r.st, harender.Options{SiteID: opt.SiteID, NodeID: opt.NodeID})
	if ha.Enabled {
		r.vips = ha.VirtualIPs
	}
	// The services answer on their interfaces whatever the policy says;
	// a service that does not render opens nothing.
	svc, _ := svcrender.Render(r.st, svcrender.Options{SiteID: opt.SiteID, NodeID: opt.NodeID})
	// The location and identity sets the rules will use are declared with
	// the others.
	for _, fr := range effective[*model.FilterRule](r, model.KindFilterRule) {
		for _, l := range []*model.Locations{fr.FromLocations, fr.ToLocations} {
			if fr.Enabled && !l.Empty() {
				r.locationSets(l)
			}
			if fr.Enabled && l != nil {
				for _, k := range l.ExcludeNetworkKinds {
					if r.kindSets == nil {
						r.kindSets = map[string]bool{}
					}
					r.kindSets[k] = true
				}
			}
		}
		if fr.Enabled && len(fr.FromIdentities) > 0 {
			r.identitySets(fr.FromIdentities)
		}
	}
	// So are the people of access used from zones (ADR 0041).
	for _, refs := range r.accessIdentities() {
		r.identitySets(refs)
	}
	// And the gate sets of policies with run-time steps (ADR 0043).
	for _, pol := range effective[*model.AccessPolicy](r, model.KindAccessPolicy) {
		if key := policyGate(pol); key != "" {
			r.gateSet(key)
		}
	}
	f.Dynamic = r.sets()
	f.Sets = r.take()

	if p := r.policy(); p != nil {
		f.HasPolicy = true
		f.Policy = r.policyFragment(p)
	}
	f.IPS = r.ips()
	if f.HasPolicy {
		f.Flowtable, f.Offload = r.offload()
		f.OffloadWanted = r.policy().FlowOffload
	}
	rules := effective[*model.FilterRule](r, model.KindFilterRule)
	sort.SliceStable(rules, func(i, j int) bool { return rules[i].Sequence < rules[j].Sequence })
	zoneIDs := sortedKeys(r.zones, func(id string) string { return r.zones[id].Name })
	var portalIn, portalFwd, portalPre []string
	for _, p := range r.portals() {
		in, fwd, pre := r.portal(p)
		portalIn, portalFwd, portalPre = append(portalIn, in...), append(portalFwd, fwd...), append(portalPre, pre...)
	}
	accessFwd, accessPre := r.access()
	for _, chain := range []string{model.ChainInput, model.ChainForward, model.ChainOutput} {
		var c Chain
		for _, fr := range rules {
			if fr.Enabled && fr.InChain(chain) && !Ended(fr, opt.Now) {
				r.rule(fr, chain)
			}
		}
		c.Rules = r.takeLines()
		c.Proxy = r.proxy[chain]
		if chain == "forward" {
			c.Rules = append(c.Rules, accessFwd...)
			c.Guards = append(c.Guards, r.virtualPoolDrop()...)
		}
		if chain == "input" && plan.Enabled && len(plan.Tunnels) > 0 {
			// What the fabric itself needs, ahead of the operator's rules
			// so that a default-deny policy cannot cut the sites apart:
			// the tunnels from anywhere (WireGuard answers only to the
			// keys it knows), BGP and BFD inside the tunnels only.
			ports := make([]string, 0, len(plan.Tunnels))
			for _, p := range plan.Ports() {
				ports = append(ports, fmt.Sprint(p))
			}
			devs := make([]string, 0, len(plan.Tunnels))
			for _, d := range plan.Devices() {
				devs = append(devs, quote(d))
			}
			disc := mesh.DiscoveryPorts(plan.Fabric.PortBase)
			c.Rules = append([]string{
				fmt.Sprintf("udp dport { %s } counter accept comment \"fabric: tunnels\"", strings.Join(ports, ", ")),
				fmt.Sprintf("iifname { %s } tcp dport 179 counter accept comment \"fabric: bgp\"", strings.Join(devs, ", ")),
				fmt.Sprintf("iifname { %s } udp dport { 3784, 3785, 4784 } counter accept comment \"fabric: bfd\"", strings.Join(devs, ", ")),
				// NAT probes from the other members' tunnel ports, from
				// wherever their NATs map them (ADR 0048, decision 2).
				fmt.Sprintf("udp dport { %d, %d } counter accept comment \"fabric: discovery\"", disc[1], disc[0]),
			}, c.Rules...)
		}
		if chain == "forward" && plan.Transit && len(plan.Tunnels) > 1 {
			// Transit (ADR 0048, decision 4): between two other sites,
			// from one tunnel to another, ahead of the operator's rules
			// like the fabric's own input. Each end's firewall has
			// already filtered the traffic.
			c.Rules = append(transitForward(plan), c.Rules...)
		}
		if chain == "input" && ha.Enabled {
			c.Rules = append(haInput(ha), c.Rules...)
		}
		if chain == "input" {
			c.Rules = append(r.routingInput(), c.Rules...)
			var shared []string
			if ha.Enabled {
				shared = ha.VirtualIPs
			}
			c.Rules = append(r.radiusInput(shared), c.Rules...)
		}
		switch chain {
		case "input":
			c.Rules = append(append([]string(nil), portalIn...), c.Rules...)
		case "forward":
			c.Guards = append(c.Guards, portalFwd...)
		}
		if chain == "forward" {
			c.Rules = append(r.bridgeForward(), c.Rules...)
		}
		if chain == "input" {
			c.Rules = append(serviceInput(svc.Open), c.Rules...)
			c.Rules = append(r.dhcpv6ClientInput(), c.Rules...)
			c.Rules = append(r.ipsecInput(), c.Rules...)
			c.Rules = append(r.wireguardInput(), c.Rules...)
		}
		if chain != "output" {
			for _, id := range zoneIDs {
				z := r.zones[id]
				set := ident("z", &z.Meta)
				if z.AntiSpoof {
					c.Guards = append(c.Guards, fmt.Sprintf("iifname @%s fib saddr . iif oif missing counter drop comment %s", set, quote("zone:"+z.ID+":anti-spoof")))
				}
				if chain == "forward" && z.IntraZone {
					c.Tail = append(c.Tail, fmt.Sprintf("iifname @%s oifname @%s counter accept comment %s", set, set, quote("zone:"+z.ID+":intra-zone")))
				}
				if z.DefaultAction != "accept" {
					c.TailOpen = append(c.TailOpen, fmt.Sprintf("iifname @%s counter %s comment %s", set, z.DefaultAction, quote("zone:"+z.ID+":default")))
				}
			}
		}
		f.Chains[chain] = c
	}
	nat := effective[*model.NATRule](r, model.KindNATRule)
	for i, n := range nat {
		nat[i] = r.st.FollowNAT(n) // a translation to a host follows it
	}
	sort.SliceStable(nat, func(i, j int) bool { return nat[i].Sequence < nat[j].Sequence })
	f.Pre, f.Post = r.nat(nat)
	f.Pre = append(portalPre, f.Pre...)
	f.Pre = append(f.Pre, r.balance()...)
	f.Pre = append(f.Pre, accessPre...)
	f.Raw = r.raw
	return f, r.err()
}

// routingInput is what the model's own routing needs ahead of the
// operator's rules, so that a default-deny policy cannot cut the node off
// from the neighbors and areas the model configures: BGP from each
// neighbor's address, and BFD where the neighbor asks for it; OSPF on each
// area's interfaces. Each rule carries the id of its object.
// radiusInput lets the RADIUS clients reach FreeRADIUS (network access,
// docs/decisions/0026-nac.md R6): from their addresses only, and on an HA
// pair only to its shared addresses, which only the active node holds, so
// only it answers. Access requests (1812) only from clients that may ask;
// accounting (1813 and a client's own port) from every one; RADIUS over TLS
// (2083) from those that use it.
func (r *renderer) radiusInput(shared []string) []string {
	var out []string
	var to4, to6 []string
	for _, v := range shared {
		a, _, _ := strings.Cut(v, "/")
		if isV6(a) {
			to6 = append(to6, a)
		} else {
			to4 = append(to4, a)
		}
	}
	for _, c := range effective[*model.RADIUSClient](r, model.KindRADIUSClient) {
		if !c.Enabled {
			continue
		}
		udp := []string{"1813"}
		if !c.AccountingOnly {
			udp = []string{"1812", "1813"}
		}
		if c.AccountingPort != 0 && c.AccountingPort != 1813 {
			udp = append(udp, fmt.Sprint(c.AccountingPort))
		}
		var v4, v6 []string
		for _, p := range c.Prefixes() {
			if p.Addr().Is6() {
				v6 = append(v6, p.String())
			} else {
				v4 = append(v4, p.String())
			}
		}
		for _, f := range []struct {
			fam      string
			from, to []string
		}{{"ip", v4, to4}, {"ip6", v6, to6}} {
			if len(f.from) == 0 || (len(shared) > 0 && len(f.to) == 0) {
				continue
			}
			match := fmt.Sprintf("%s saddr { %s }", f.fam, strings.Join(f.from, ", "))
			if len(f.to) > 0 {
				match += fmt.Sprintf(" %s daddr { %s }", f.fam, strings.Join(f.to, ", "))
			}
			out = append(out, fmt.Sprintf("%s udp dport { %s } counter accept comment \"radius_client:%s:radius\"", match, strings.Join(udp, ", "), c.ID))
			if c.RadSec {
				out = append(out, fmt.Sprintf("%s tcp dport 2083 counter accept comment \"radius_client:%s:radsec\"", match, c.ID))
			}
		}
	}
	return out
}

func (r *renderer) routingInput() []string {
	var out []string
	for _, n := range effective[*model.BGPNeighbor](r, model.KindBGPNeighbor) {
		if !n.Enabled || n.Address == "" {
			continue
		}
		fam := "ip"
		if isV6(n.Address) {
			fam = "ip6"
		}
		out = append(out, fmt.Sprintf("%s saddr %s tcp dport 179 counter accept comment \"bgp_neighbor:%s:session\"", fam, n.Address, n.ID))
		if n.BFD {
			out = append(out, fmt.Sprintf("%s saddr %s udp dport { 3784, 3785, 4784 } counter accept comment \"bgp_neighbor:%s:bfd\"", fam, n.Address, n.ID))
		}
	}
	for _, a := range effective[*model.OSPFArea](r, model.KindOSPFArea) {
		if !a.Enabled {
			continue
		}
		var devs []string
		for _, i := range a.Interfaces {
			if i.ID != "" {
				devs = append(devs, quote(i.ID))
			}
		}
		if len(devs) == 0 {
			continue
		}
		fam := "ipv4"
		if a.IPv6 {
			fam = "ipv6"
		}
		out = append(out, fmt.Sprintf("iifname { %s } meta nfproto %s meta l4proto 89 counter accept comment \"ospf_area:%s:protocol\"",
			strings.Join(devs, ", "), fam, a.ID))
	}
	return out
}

// haInput is what an HA pair member accepts ahead of the operator's rules,
// so that a default-deny policy cannot split the pair: VRRP adverts on the
// pair's interfaces and conntrackd's sync from the partner's sync address.
func haInput(ha harender.Result) []string {
	devs := make([]string, 0, len(ha.Interfaces))
	for _, d := range ha.Interfaces {
		devs = append(devs, quote(d))
	}
	fam := "ip"
	if isV6(ha.Peer) {
		fam = "ip6"
	}
	var out []string
	if len(devs) > 0 {
		out = append(out, fmt.Sprintf("iifname { %s } meta l4proto 112 counter accept comment \"ha_pair: vrrp\"", strings.Join(devs, ", ")))
	}
	return append(out, fmt.Sprintf("iifname %s %s saddr %s udp dport %d counter accept comment \"ha_pair: state sync\"",
		quote(ha.SyncInterface), fam, ha.Peer, harender.SyncPort))
}

// serviceInput lets clients reach the node's services on the interfaces
// each one serves, and from the extra networks the resolver and the NTP
// service name.
func serviceInput(o svcrender.Openings) []string {
	var out []string
	set := func(ifaces []string) string {
		q := make([]string, len(ifaces))
		for i, d := range ifaces {
			q[i] = quote(d)
		}
		return "{ " + strings.Join(q, ", ") + " }"
	}
	on := func(ifaces []string, match, what string) {
		if len(ifaces) > 0 {
			out = append(out, fmt.Sprintf("iifname %s %s counter accept comment \"service: %s\"", set(ifaces), match, what))
		}
	}
	from := func(nets []string, match, what string) {
		var v4, v6 []string
		for _, n := range nets {
			if isV6(n) {
				v6 = append(v6, n)
			} else {
				v4 = append(v4, n)
			}
		}
		for _, f := range []struct {
			fam  string
			list []string
		}{{"ip", v4}, {"ip6", v6}} {
			if len(f.list) > 0 {
				out = append(out, fmt.Sprintf("%s saddr { %s } %s counter accept comment \"service: %s\"", f.fam, strings.Join(f.list, ", "), match, what))
			}
		}
	}
	on(o.DHCP4, "udp dport 67", "dhcp")
	on(o.DHCP6, "udp dport 547", "dhcpv6")
	// SNMP on the agent's interfaces, from the monitoring networks only.
	if len(o.SNMP) > 0 {
		var v4, v6 []string
		for _, n := range o.SNMPFrom {
			if isV6(n) {
				v6 = append(v6, n)
			} else {
				v4 = append(v4, n)
			}
		}
		for _, f := range []struct {
			fam  string
			list []string
		}{{"ip", v4}, {"ip6", v6}} {
			if len(f.list) > 0 {
				out = append(out, fmt.Sprintf("iifname %s %s saddr { %s } udp dport 161 counter accept comment \"service: snmp\"",
					set(o.SNMP), f.fam, strings.Join(f.list, ", ")))
			}
		}
	}
	// The answers of the servers a relay passes requests to.
	var relay4, relay6 []string
	for _, srv := range o.RelayFrom {
		if isV6(srv) {
			relay6 = append(relay6, srv)
		} else {
			relay4 = append(relay4, srv)
		}
	}
	from(relay4, "udp dport 67", "dhcp relay")
	from(relay6, "udp dport 547", "dhcpv6 relay")
	// Neighbour discovery and router solicitations, without which the
	// advertised prefixes are useless.
	on(o.RA, "icmpv6 type { nd-router-solicit, nd-neighbor-solicit, nd-neighbor-advert }", "ipv6 neighbour discovery")
	on(o.DNS, "meta l4proto { tcp, udp } th dport 53", "dns")
	from(o.DNSFrom, "meta l4proto { tcp, udp } th dport 53", "dns")
	on(o.NTP, "udp dport 123", "ntp")
	from(o.NTPFrom, "udp dport 123", "ntp")
	if h := o.HA; h != nil && len(h.Ports) > 0 {
		fam := "ip"
		if isV6(h.Peer) {
			fam = "ip6"
		}
		ports := make([]string, len(h.Ports))
		for i, p := range h.Ports {
			ports[i] = fmt.Sprint(p)
		}
		out = append(out, fmt.Sprintf("iifname %s %s saddr %s tcp dport { %s } counter accept comment \"service: dhcp failover\"",
			quote(h.Interface), fam, h.Peer, strings.Join(ports, ", ")))
	}
	return out
}

// Policy returns the firewall policy in effect on the node, or nil.
func Policy(st *confstore.State, opt Options) *model.FirewallPolicy {
	return (&renderer{st: st, opt: opt}).policy()
}

func (r *renderer) take() string {
	out := r.b.String()
	r.b.Reset()
	return out
}

func (r *renderer) takeLines() []string {
	var out []string
	for _, l := range strings.Split(r.take(), "\n") {
		if l = strings.TrimSpace(l); l != "" {
			out = append(out, l)
		}
	}
	return out
}

// management is the input baseline's always-open TCP ports. SSH and the
// console are open from every zone, or only from the policy's management
// zones that have an interface on this node; when none has, from every
// zone again: a lock-out is the one mistake that cannot be fixed remotely.
// The cluster's own ports and the policy's always-open ports stay open
// from every zone.
func (r *renderer) management(p *model.FirewallPolicy) []string {
	var sets []string
	for _, z := range p.ManagementZones {
		if len(r.zoneIfs[z.ID]) > 0 {
			if m := r.zoneMatch("iifname", z); m != "" {
				sets = append(sets, m)
			}
		}
	}
	if len(sets) == 0 {
		if tcp := uniq(append(intList(r.opt.ProtectedTCPPorts), p.AllowTCPPorts...)); len(tcp) > 0 {
			return []string{fmt.Sprintf(`tcp dport { %s } counter accept comment "defaults:management"`, strings.Join(tcp, ", "))}
		}
		return nil
	}
	var mgmt, open []int
	for _, port := range r.opt.ProtectedTCPPorts {
		if slices.Contains(r.opt.ClusterTCPPorts, port) {
			open = append(open, port)
		} else {
			mgmt = append(mgmt, port)
		}
	}
	var out []string
	if tcp := uniq(intList(mgmt)); len(tcp) > 0 {
		for _, set := range sets {
			out = append(out, fmt.Sprintf(`%s tcp dport { %s } counter accept comment "defaults:management"`, set, strings.Join(tcp, ", ")))
		}
	}
	if tcp := uniq(append(intList(open), p.AllowTCPPorts...)); len(tcp) > 0 {
		out = append(out, fmt.Sprintf(`tcp dport { %s } counter accept comment "defaults:open-tcp"`, strings.Join(tcp, ", ")))
	}
	return out
}

func (r *renderer) policyFragment(p *model.FirewallPolicy) PolicyFragment {
	pf := PolicyFragment{DefaultDeny: p.DefaultDeny, SynFlood: p.SynFloodGuard}
	if p.AllowEstablished {
		pf.Stateful = append(pf.Stateful, `ct state established,related counter accept comment "defaults:established"`)
	}
	if p.DropInvalid {
		pf.Stateful = append(pf.Stateful, `ct state invalid counter drop comment "defaults:invalid"`)
	}
	if p.AllowLoopback {
		pf.Baseline = append(pf.Baseline, `iifname "lo" counter accept comment "defaults:loopback"`)
	}
	if p.AllowICMP {
		pf.Baseline = append(pf.Baseline, `meta l4proto { icmp, icmpv6 } counter accept comment "defaults:icmp"`)
	}
	pf.Baseline = append(pf.Baseline, r.management(p)...)
	if udp := uniq(append([]string(nil), p.AllowUDPPorts...)); len(udp) > 0 {
		pf.Baseline = append(pf.Baseline, fmt.Sprintf(`udp dport { %s } counter accept comment "defaults:open-udp"`, strings.Join(udp, ", ")))
	}
	// One timeout object per address family: an inet table needs the layer 3
	// protocol spelled out.
	timeout := func(name, proto, state, value string) {
		d, err := time.ParseDuration(value)
		if err != nil || d < time.Second {
			return
		}
		for _, fam := range [][2]string{{"ip", "ipv4"}, {"ip6", "ipv6"}} {
			obj := fmt.Sprintf("%s_%s", name, fam[1])
			pf.Timeouts += fmt.Sprintf("\tct timeout %s {\n\t\tprotocol %s\n\t\tl3proto %s\n\t\tpolicy = { %s : %d }\n\t}\n",
				obj, proto, fam[0], state, int(d.Seconds()))
			pf.Tracking = append(pf.Tracking, fmt.Sprintf(`meta nfproto %s meta l4proto %s ct timeout set %s comment "defaults:timeouts"`, fam[1], proto, quote(obj)))
		}
	}
	timeout("tcp_established", "tcp", "established", p.TCPEstablished)
	timeout("udp_stream", "udp", "replied", p.UDPTimeout)
	if p.LogDrops && p.DefaultDeny {
		pf.LogPrefix = p.LogPrefix
		if pf.LogPrefix == "" {
			pf.LogPrefix = "testudo drop"
		}
	}
	return pf
}

// Logged packets go to a netfilter log group, which the engine reads and
// exports, not to the kernel log. The prefix names the rule that logged.
const (
	LogGroup      = 7 // nflog.Group
	LogRulePrefix = "t:"
	LogDropPrefix = "t:drop:"
)

// localSessionLine accepts, before invalid packets are dropped, TCP that
// belongs to a connected socket of this node although connection tracking
// has no entry for it: a session older than tracking (no table before
// Testudo's first policy), or one whose entry conntrackd flushed. With
// nf_conntrack_tcp_loose off (the SYN proxy) such a session is never picked
// up again, and every packet of it is invalid. The node's TCP stack checks
// these packets itself; a stray packet to a listening socket (a wildcard
// one) is still dropped.
const localSessionLine = `ct state invalid meta l4proto tcp socket wildcard 0 counter accept comment "defaults:local-session"`

const synFloodLine = `tcp flags & (fin | syn | rst | ack) == syn limit rate over 200/second burst 400 packets counter drop comment "defaults:syn-flood"`

// Assemble combines the model's fragments with the running side into the
// text nft loads. With run == nil the model's own firewall policy decides
// defaults and baseline; with it, the running policy does.
func Assemble(f Fragments, run *Running) string {
	var b strings.Builder
	if run != nil && run.DropLegacyTables {
		b.WriteString("table inet testudo_filter\ndelete table inet testudo_filter\n")
		b.WriteString("table ip testudo_nat\ndelete table ip testudo_nat\n")
	}
	// Replace-the-table idiom: create (no-op if present), delete, define.
	// nft applies one file as a single transaction.
	fmt.Fprintf(&b, "table inet %s\ndelete table inet %s\n", Table, Table)
	body := assembleBody(f)
	sum := sha256.Sum256([]byte(body))
	if !f.HasPolicy {
		fmt.Fprintf(&b, "table inet %s {\n\tset %s {\n\t\ttype ifname\n\t}\n%s}\n", Table, GenerationSet(sum), body)
		return b.String()
	}
	// The generation set carries a hash of the content, which is how a later
	// check tells whether the kernel still holds exactly this ruleset.
	fmt.Fprintf(&b, "table inet %s {\n\tset %s {\n\t\ttype ifname\n\t}\n%s}\n", Table, GenerationSet(sum), body)
	b.WriteString(Elements(f, nil, false))
	return b.String()
}

// GenerationSet names the marker set for a body hash.
func GenerationSet(sum [32]byte) string { return "gen_" + hex.EncodeToString(sum[:])[:16] }

// Generation returns the marker set name Assemble would use.
func Generation(f Fragments) string {
	return GenerationSet(sha256.Sum256([]byte(assembleBody(f))))
}

// trackOnly is the table of a model without a firewall policy: it filters
// nothing, but its ct rule has the kernel track connections from the start.
// A policy that later turns nf_conntrack_tcp_loose off (the SYN proxy) then
// finds the sessions already open (an administrator's SSH) in the table;
// untracked, their next packet would be invalid and dropped.
const trackOnly = "\tchain input {\n\t\ttype filter hook input priority filter; policy accept;\n" +
	"\t\tct state established,related accept comment \"defaults:track\"\n\t}\n"

func assembleBody(f Fragments) string {
	if !f.HasPolicy {
		return trackOnly
	}
	var b strings.Builder
	b.WriteString(f.Sets)
	b.WriteString(f.Flowtable)
	b.WriteString(f.Policy.Timeouts)
	deny := f.Policy.DefaultDeny
	for _, chain := range []string{"input", "forward", "output"} {
		verdict := "accept"
		if deny && chain != "output" {
			verdict = "drop"
		}
		fmt.Fprintf(&b, "\tchain %s {\n\t\ttype filter hook %s priority filter; policy %s;\n", chain, chain, verdict)
		w := func(lines ...string) {
			for _, l := range lines {
				fmt.Fprintf(&b, "\t\t%s\n", l)
			}
		}
		c := f.Chains[chain]
		// Timeouts are attached before anything accepts the packet.
		w(f.Policy.Tracking...)
		// The SYN proxy before invalid packets are dropped: the last
		// packet of the handshake it answered is one.
		w(c.Proxy...)
		if chain == "forward" {
			// Before the established accept: a flow joins the fast path
			// on its next packet and skips the rules from then on.
			w(f.Offload...)
		}
		if chain != "output" {
			for _, l := range f.Policy.Stateful {
				if chain == "input" && strings.Contains(l, `"defaults:invalid"`) {
					w(localSessionLine)
				}
				w(l)
			}
			if chain == "input" {
				// Loopback first, then the guards, then the rest of the
				// baseline, so anti-spoofing sees traffic before ICMP and
				// the open ports accept it.
				var rest []string
				for _, l := range f.Policy.Baseline {
					if strings.HasPrefix(l, `iifname "lo"`) {
						w(l)
					} else {
						rest = append(rest, l)
					}
				}
				w(c.Guards...)
				if f.Policy.SynFlood {
					w(synFloodLine)
				}
				w(rest...)
				c.Guards = nil
			}
			w(c.Guards...)
		}
		if chain == "forward" {
			// Connections a destination NAT rule accepted are forwarded.
			w(`ct status dnat counter accept comment "defaults:dnat"`)
		}
		w(c.Rules...)
		if chain != "output" {
			w(c.Tail...)
			if !deny {
				w(c.TailOpen...)
			}
			if f.Policy.LogPrefix != "" {
				w(fmt.Sprintf(`limit rate 10/second log prefix %s group %d comment "defaults:log-drops"`, quote(LogDropPrefix+chain), LogGroup))
			}
		}
		b.WriteString("\t}\n")
	}
	if len(f.IPS) > 0 {
		// A later chain on the same hook: what the filter dropped never
		// gets here, what it accepted is queued.
		b.WriteString("\tchain ips {\n\t\ttype filter hook forward priority filter + 10; policy accept;\n")
		for _, l := range f.IPS {
			fmt.Fprintf(&b, "\t\t%s\n", l)
		}
		b.WriteString("\t}\n")
	}
	if len(f.Raw) > 0 {
		b.WriteString("\tchain untracked {\n\t\ttype filter hook prerouting priority raw; policy accept;\n")
		for _, l := range f.Raw {
			fmt.Fprintf(&b, "\t\t%s\n", l)
		}
		b.WriteString("\t}\n")
	}
	b.WriteString("\tchain prerouting {\n\t\ttype nat hook prerouting priority dstnat; policy accept;\n")
	for _, l := range f.Pre {
		fmt.Fprintf(&b, "\t\t%s\n", l)
	}
	b.WriteString("\t}\n\tchain postrouting {\n\t\ttype nat hook postrouting priority srcnat; policy accept;\n")
	for _, l := range f.Post {
		fmt.Fprintf(&b, "\t\t%s\n", l)
	}
	b.WriteString("\t}\n")
	return b.String()
}

func (r *renderer) err() error {
	if len(r.errs) == 0 {
		return nil
	}
	return fmt.Errorf("fwrender: %s", strings.Join(r.errs, "; "))
}

// policy picks the most specific firewall policy: node, then site, then
// global. The store guarantees at most one per scope.
func (r *renderer) policy() *model.FirewallPolicy {
	var best *model.FirewallPolicy
	rank := map[string]int{"global": 1, "site": 2, "node": 3}
	for _, p := range effective[*model.FirewallPolicy](r, model.KindFirewallPolicy) {
		if best == nil || rank[p.Scope.Level()] > rank[best.Scope.Level()] {
			best = p
		}
	}
	return best
}

func sortedKeys[V any](m map[string]V, name func(string) string) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool { return name(keys[i]) < name(keys[j]) })
	return keys
}

// aliasContent flattens an alias and its nested aliases.
func (r *renderer) aliasContent(a *model.Alias, seen map[string]bool) (v4, v6, ports []string) {
	if a == nil || seen[a.ID] {
		return
	}
	seen[a.ID] = true
	for _, e := range a.Entries {
		switch {
		case a.Type == "port":
			ports = append(ports, e)
		case a.Type == "intel":
			if _, err := intel.ParseSelector(e); err != nil {
				r.errs = append(r.errs, fmt.Sprintf("alias %q: %v", a.Name, err))
			}
		case a.Type == "host" || a.Type == "network":
			if isV6(e) {
				v6 = append(v6, e)
			} else if net.ParseIP(strings.SplitN(e, "/", 2)[0]) != nil {
				v4 = append(v4, e)
			} else {
				r.errs = append(r.errs, fmt.Sprintf("alias %q: %q is not an address or network", a.Name, e))
			}
		}
	}
	for _, m := range a.Members {
		a4, a6, p := r.aliasContent(r.aliases[m.ID], seen)
		v4, v6, ports = append(v4, a4...), append(v6, a6...), append(ports, p...)
	}
	return
}

// dynamic reports whether an alias is filled at run time (URL table, GeoIP,
// the addresses of users, intelligence) and therefore has to stay a named
// set that rules reference.
func dynamic(a *model.Alias) bool {
	return a.Type == "url_table" || a.Type == "geoip" || a.Type == "identity" || a.Type == "intel" || a.Type == "fqdn"
}

func uniq(in []string) []string {
	sort.Strings(in)
	out := in[:0]
	for i, s := range in {
		if i == 0 || s != in[i-1] {
			out = append(out, s)
		}
	}
	return out
}

func (r *renderer) set(name, typ string, interval bool, elems []string, quoteElems bool) {
	fmt.Fprintf(&r.b, "\tset %s {\n\t\ttype %s\n", name, typ)
	if interval {
		r.b.WriteString("\t\tflags interval\n\t\tauto-merge\n")
	}
	if elems = uniq(elems); len(elems) > 0 {
		if quoteElems {
			for i := range elems {
				elems[i] = quote(elems[i])
			}
		}
		fmt.Fprintf(&r.b, "\t\telements = { %s }\n", strings.Join(elems, ", "))
	}
	r.b.WriteString("\t}\n")
}

// sets declares the named sets. Static content goes into the declaration;
// the content of run-time aliases is returned by set name.
func (r *renderer) sets() map[string][]string {
	dyn := map[string][]string{}
	for _, id := range sortedKeys(r.zones, func(id string) string { return r.zones[id].Name }) {
		r.set(ident("z", &r.zones[id].Meta), "ifname", false, append([]string(nil), r.zoneIfs[id]...), true)
	}
	for _, id := range sortedKeys(r.aliases, func(id string) string { return r.aliases[id].Name }) {
		a := r.aliases[id]
		v4, v6, ports := r.aliasContent(a, map[string]bool{})
		if a.Type == "port" {
			r.set(ident("p", &a.Meta), "inet_service", true, ports, false)
			continue
		}
		for _, e := range r.opt.Elements[a.ID] {
			if isV6(e) {
				v6 = append(v6, e)
			} else {
				v4 = append(v4, e)
			}
		}
		if dynamic(a) {
			n4, n6 := ident("a4", &a.Meta), ident("a6", &a.Meta)
			r.set(n4, "ipv4_addr", true, nil, false)
			r.set(n6, "ipv6_addr", true, nil, false)
			dyn[n4], dyn[n6] = uniq(v4), uniq(v6)
			continue
		}
		r.set(ident("a4", &a.Meta), "ipv4_addr", true, v4, false)
		r.set(ident("a6", &a.Meta), "ipv6_addr", true, v6, false)
	}
	// The devices signed in at each captive portal, by its ID.
	for _, p := range r.portals() {
		var v4, v6 []string
		for _, e := range r.opt.Elements[p.ID] {
			if isV6(e) {
				v6 = append(v6, e)
			} else {
				v4 = append(v4, e)
			}
		}
		n4, n6 := ident("pt4", &p.Meta), ident("pt6", &p.Meta)
		r.set(n4, "ipv4_addr", true, nil, false)
		r.set(n6, "ipv6_addr", true, nil, false)
		dyn[n4], dyn[n6] = uniq(v4), uniq(v6)
	}
	r.hostSetsDecl(dyn)
	r.accessMapsDecl(dyn)
	r.lookupSetsDecl(dyn)
	// The location sets the rules use (rendered before the sets, so they
	// are known here), filled at run time from the country and AS data.
	for _, key := range sortedKeys(r.locSets, func(k string) string { return k }) {
		n4, n6 := locNames(key)
		r.set(n4, "ipv4_addr", true, nil, false)
		r.set(n6, "ipv6_addr", true, nil, false)
		var v4, v6 []string
		for _, e := range r.opt.Elements[key] {
			if isV6(e) {
				v6 = append(v6, e)
			} else {
				v4 = append(v4, e)
			}
		}
		dyn[n4], dyn[n6] = uniq(v4), uniq(v6)
	}
	for _, kind := range sortedKeys(r.kindSets, func(k string) string { return k }) {
		n4, n6 := netKindNames(kind)
		r.set(n4, "ipv4_addr", true, nil, false)
		r.set(n6, "ipv6_addr", true, nil, false)
		var v4, v6 []string
		for _, e := range r.opt.Elements[NetworkKindKey(kind)] {
			if isV6(e) {
				v6 = append(v6, e)
			} else {
				v4 = append(v4, e)
			}
		}
		dyn[n4], dyn[n6] = uniq(v4), uniq(v6)
	}
	for _, key := range sortedKeys(r.gateSets, func(k string) string { return k }) {
		n4, n6 := gateNames(key)
		r.set(n4, "ipv4_addr", true, nil, false)
		r.set(n6, "ipv6_addr", true, nil, false)
		var v4, v6 []string
		for _, e := range r.opt.Elements[key] {
			if isV6(e) {
				v6 = append(v6, e)
			} else {
				v4 = append(v4, e)
			}
		}
		dyn[n4], dyn[n6] = uniq(v4), uniq(v6)
	}
	for _, key := range sortedKeys(r.idSets, func(k string) string { return k }) {
		n4, n6 := idNames(key)
		r.set(n4, "ipv4_addr", true, nil, false)
		r.set(n6, "ipv6_addr", true, nil, false)
		var v4, v6 []string
		for _, e := range r.opt.Elements[key] {
			if isV6(e) {
				v6 = append(v6, e)
			} else {
				v4 = append(v4, e)
			}
		}
		dyn[n4], dyn[n6] = uniq(v4), uniq(v6)
	}
	return dyn
}

// policyGate is the key of a policy's gate set when it has a run-time
// step, a device or a time step (ADR 0043), or "".
func policyGate(pol *model.AccessPolicy) string {
	if pol.DeviceStep() == nil && pol.TimeStep() == nil {
		return ""
	}
	return GateKey(pol.ID)
}

// grantGate is the gate set a grant's policy asks for, or "", and whether
// only phones count: a break-glass grant has no policy and asks for none.
func (r *renderer) grantGate(g *model.AccessGrant) (string, bool) {
	for _, pol := range effective[*model.AccessPolicy](r, model.KindAccessPolicy) {
		if pol.ID == g.Policy.ID {
			return policyGate(pol), pol.DeviceStep() != nil
		}
	}
	return "", false
}

// GateKey is the key Options.Elements fills a policy's gate set by (ADR
// 0043): the sources its run-time steps let through now.
func GateKey(policyID string) string { return "gate:" + policyID }

// GateAnyone are the elements of a gate set that lets every source of the
// rule through (a time step's open window).
var GateAnyone = []string{"0.0.0.0/0", "::/0"}

func gateNames(key string) (n4, n6 string) {
	sum := sha256.Sum256([]byte(key))
	h := hex.EncodeToString(sum[:])[:12]
	return "gs4_" + h, "gs6_" + h
}

// gateSet names the sets of a gate key and notes it for sets().
func (r *renderer) gateSet(key string) (n4, n6 string) {
	if r.gateSets == nil {
		r.gateSets = map[string]bool{}
	}
	r.gateSets[key] = true
	return gateNames(key)
}

// identitySets names the sets of one identity selection.
func (r *renderer) identitySets(refs []model.ObjRef) (n4, n6 string) {
	key := identityKey(refs)
	if r.idSets == nil {
		r.idSets = map[string]bool{}
	}
	r.idSets[key] = true
	return idNames(key)
}

// locationSets names the sets of one location selection and notes the
// selection for sets(): one pair per distinct selection, whatever rules
// share it.
func (r *renderer) locationSets(l *model.Locations) (n4, n6 string) {
	key := LocationKey(r.selection(l))
	if r.locSets == nil {
		r.locSets = map[string]bool{}
	}
	r.locSets[key] = true
	return locNames(key)
}

// selection resolves a location's regions into their countries.
func (r *renderer) selection(l *model.Locations) Selection {
	sel := Selection{ASNs: append([]string(nil), l.ASNs...)}
	for _, c := range l.Countries {
		sel.Countries = append(sel.Countries, strings.ToUpper(c))
	}
	for _, ref := range l.Regions {
		found := false
		for _, g := range effective[*model.GeoRegion](r, model.KindGeoRegion) {
			if g.ID == ref.ID {
				for _, c := range g.Countries {
					sel.Countries = append(sel.Countries, strings.ToUpper(c))
				}
				found = true
			}
		}
		if !found {
			r.errs = append(r.errs, fmt.Sprintf("region %s is not there", ref.ID))
		}
	}
	sel.Countries, sel.ASNs = uniq(sel.Countries), uniq(sel.ASNs)
	return sel
}

// portals are the enabled captive portals of the node.
func (r *renderer) portals() []*model.CaptivePortal {
	var out []*model.CaptivePortal
	for _, p := range effective[*model.CaptivePortal](r, model.KindCaptivePortal) {
		if p.Enabled {
			out = append(out, p)
		}
	}
	return out
}

// PortalPort is where a portal catches plain web requests when it names
// no port.
const PortalPort = model.PortalHTTPPort

// portal renders what holds the devices of a captive portal's zones until
// they sign in: the input chain lets them reach DHCP, DNS and the portal;
// in the forward chain, after established connections, they reach the
// walled garden and nothing else; their web requests go to the portal.
func (r *renderer) portal(p *model.CaptivePortal) (input, forward, pre []string) {
	// The page and every sign-in are on HTTPS; plain HTTP only sends the
	// browser there (docs/decisions/0038-portal-sign-in.md).
	port, tlsPort := p.HTTPPort(), p.HTTPSPort()
	for _, m := range p.Methods {
		switch {
		case m == "sso" && len(p.Garden) == 0:
			r.errs = append(r.errs, fmt.Sprintf("captive portal %q: single sign-on needs the identity provider in the walled garden (an alias of its host name), or guests cannot reach it before they sign in", p.Name))
		case m == "terms" && strings.TrimSpace(p.Terms) == "":
			r.errs = append(r.errs, fmt.Sprintf("captive portal %q: sign-in by the terms needs the terms", p.Name))
		case m == "register" && (p.SMTPServer == "" || p.SMTPFrom == ""):
			r.errs = append(r.errs, fmt.Sprintf("captive portal %q: registration needs a mail server and a sender", p.Name))
		}
	}
	n4, n6 := ident("pt4", &p.Meta), ident("pt6", &p.Meta)
	tag := quote("captive_portal:" + p.ID)
	g4, g6, _ := r.addrTerms("daddr", model.ObjIDs(p.Garden), nil)
	for _, z := range p.Zones {
		zm := r.zoneMatch("iifname", z)
		if zm == "" {
			continue
		}
		input = append(input,
			fmt.Sprintf("%s tcp dport { 53, %d, %d } counter accept comment %s", zm, port, tlsPort, tag),
			fmt.Sprintf("%s udp dport { 53, 67, 547 } counter accept comment %s", zm, tag))
		for _, g := range append(append([]string(nil), g4...), g6...) {
			forward = append(forward, fmt.Sprintf("%s %s counter accept comment %s", zm, g, quote("captive_portal:"+p.ID+":garden")))
		}
		forward = append(forward,
			fmt.Sprintf("%s ip saddr != @%s counter reject with icmpx admin-prohibited comment %s", zm, n4, tag),
			fmt.Sprintf("%s ip6 saddr != @%s counter reject with icmpx admin-prohibited comment %s", zm, n6, tag))
		pre = append(pre,
			fmt.Sprintf("%s ip saddr != @%s tcp dport 80 counter redirect to :%d comment %s", zm, n4, port, tag),
			fmt.Sprintf("%s ip6 saddr != @%s tcp dport 80 counter redirect to :%d comment %s", zm, n6, port, tag))
	}
	return input, forward, pre
}

// Elements is the transaction's part that fills the sets of run-time
// aliases, for the sets in names (every set when names is nil). With flush
// each set is emptied first, which is how a new version of a list replaces
// the old one.
func Elements(f Fragments, names []string, flush bool) string {
	if names == nil {
		for n := range f.Dynamic {
			names = append(names, n)
		}
	}
	sort.Strings(names)
	var b strings.Builder
	for _, n := range names {
		if flush {
			what := "set"
			if isMap(n) {
				what = "map"
			}
			fmt.Fprintf(&b, "flush %s inet %s %s\n", what, Table, n)
		}
		if elems := f.Dynamic[n]; len(elems) > 0 {
			fmt.Fprintf(&b, "add element inet %s %s { %s }\n", Table, n, strings.Join(elems, ", "))
		}
	}
	return b.String()
}

// addrTerms returns, per address family, the alternative match expressions
// for one side of a rule. Static aliases and literal networks merge into one
// anonymous set; each dynamic alias stays a reference to its named set. A
// nil slice for a family means the rule cannot match that family.
func (r *renderer) addrTerms(dir string, refs []string, nets []string) (t4, t6 []string, constrained bool) {
	var s4, s6 []string
	for _, n := range nets {
		if isV6(n) {
			s6 = append(s6, n)
		} else {
			s4 = append(s4, n)
		}
	}
	for _, id := range refs {
		// An alias, a host or a host group; one not in effect on this node
		// adds nothing.
		a4, a6, named := r.addrOf(id, map[string]bool{})
		s4, s6 = append(s4, a4...), append(s6, a6...)
		for _, n := range named {
			t4 = append(t4, fmt.Sprintf("ip %s @%s", dir, n[0]))
			t6 = append(t6, fmt.Sprintf("ip6 %s @%s", dir, n[1]))
		}
	}
	constrained = len(refs) > 0 || len(nets) > 0
	if s4 = uniq(s4); len(s4) > 0 {
		t4 = append(t4, fmt.Sprintf("ip %s { %s }", dir, strings.Join(s4, ", ")))
	}
	if s6 = uniq(s6); len(s6) > 0 {
		t6 = append(t6, fmt.Sprintf("ip6 %s { %s }", dir, strings.Join(s6, ", ")))
	}
	return t4, t6, constrained
}

// negTerms are the conditions of a side's "not" entries, per family:
// "ip saddr != { … }" for addresses and networks, "ip saddr != @set" for a
// set of a large list.
func (r *renderer) negTerms(dir string, refs []string, nets []string) (n4, n6 []string) {
	var s4, s6 []string
	for _, n := range nets {
		if isV6(n) {
			s6 = append(s6, n)
		} else {
			s4 = append(s4, n)
		}
	}
	for _, id := range refs {
		a4, a6, named := r.addrOf(id, map[string]bool{})
		s4, s6 = append(s4, a4...), append(s6, a6...)
		for _, n := range named {
			n4 = append(n4, fmt.Sprintf("ip %s != @%s", dir, n[0]))
			n6 = append(n6, fmt.Sprintf("ip6 %s != @%s", dir, n[1]))
		}
	}
	if s4 = uniq(s4); len(s4) > 0 {
		n4 = append(n4, fmt.Sprintf("ip %s != { %s }", dir, strings.Join(s4, ", ")))
	}
	if s6 = uniq(s6); len(s6) > 0 {
		n6 = append(n6, fmt.Sprintf("ip6 %s != { %s }", dir, strings.Join(s6, ", ")))
	}
	return n4, n6
}

func (r *renderer) zoneMatch(dir string, z model.Ref[model.Zone]) string {
	if zone := r.zones[z.ID]; zone != nil {
		return fmt.Sprintf("%s @%s", dir, ident("z", &zone.Meta))
	}
	return ""
}

// sideMatch is one side's interface match (ADR P2): one zone is its named
// set as before; several zones, or zones narrowed by interfaces, are the
// devices they leave (an interface narrows only the zone it is in; the
// side's other zones stay whole); interfaces alone are their devices.
func (r *renderer) sideMatch(dir string, zones []model.Ref[model.Zone], ifs []model.ObjRef) string {
	if len(ifs) == 0 && len(zones) <= 1 {
		if len(zones) == 0 {
			return ""
		}
		return r.zoneMatch(dir, zones[0])
	}
	narrowed := map[string][]string{} // zone id -> the listed devices in it
	var loose []string                // listed devices whose zone is not on the side
	inSide := map[string]bool{}
	for _, z := range zones {
		inSide[z.ID] = true
	}
	for _, ref := range ifs {
		dev, ok := r.ifDev[ref.ID]
		if !ok {
			continue // disabled, or not on this node
		}
		if z := r.ifZone[ref.ID]; inSide[z] {
			narrowed[z] = append(narrowed[z], dev)
		} else {
			loose = append(loose, dev)
		}
	}
	devs := loose
	for _, z := range zones {
		if n, ok := narrowed[z.ID]; ok {
			devs = append(devs, n...)
		} else {
			devs = append(devs, r.zoneIfs[z.ID]...)
		}
	}
	devs = uniq(devs)
	switch {
	case len(devs) == 0 && len(zones) > 0:
		// No interface here: the first zone's (empty) set, which matches
		// nothing, as one zone without interfaces always did.
		return r.zoneMatch(dir, zones[0])
	case len(devs) == 0:
		// Interfaces that are not on this node: nothing arrives on them.
		return dir + ` "-"`
	case len(devs) == 1:
		return fmt.Sprintf("%s %s", dir, quote(devs[0]))
	}
	q := make([]string, len(devs))
	for i, d := range devs {
		q[i] = quote(d)
	}
	return fmt.Sprintf("%s { %s }", dir, strings.Join(q, ", "))
}

func protoMatch(proto string, hasPorts bool) string {
	switch proto {
	case "tcp", "udp", "icmp":
		return "meta l4proto " + proto
	case "icmpv6":
		return "meta l4proto icmpv6"
	}
	if hasPorts {
		return "meta l4proto { tcp, udp }"
	}
	return ""
}

// rule writes one filter rule. A rule that constrains addresses is written
// once per address family and per combination of source and destination
// terms, because one nftables rule matches one family.
func (r *renderer) rule(fr *model.FilterRule, chain string) {
	// in: what the kernel knows when a packet arrives; out: after routing.
	var in, out []string
	fromZones, toZones := fr.ZonesIn(chain)
	if chain != model.ChainOutput {
		if m := r.sideMatch("iifname", fromZones, fr.FromInterfaces); m != "" {
			in = append(in, m)
		}
	}
	if chain != model.ChainInput {
		if m := r.sideMatch("oifname", toZones, fr.ToInterfaces); m != "" {
			out = append(out, m)
		}
	}
	if fr.Tunnel.ID != "" {
		for _, t := range effective[*model.WGTunnel](r, model.KindWGTunnel) {
			if t.ID == fr.Tunnel.ID {
				in = append(in, "iifname "+quote(t.Device))
			}
		}
	}
	head := append(append([]string(nil), in...), out...)
	ports := fr.PortList()
	for _, pa := range fr.ServiceRefs() {
		if a := r.aliases[pa.ID]; a != nil {
			_, _, p := r.aliasContent(a, map[string]bool{})
			ports = append(ports, p...)
		}
	}
	ports = uniq(ports)

	// The protocol alternatives: the rule's own protocol and ports, and
	// one per protocol of its services (objects.go).
	alts := r.serviceAlts(fr.ServiceRefs(), fr.Protocol)
	if len(alts) == 0 || len(ports) > 0 {
		var own []string
		if p := protoMatch(fr.Protocol, len(ports) > 0); p != "" {
			own = append(own, p)
		}
		if len(ports) > 0 {
			own = append(own, "th dport { "+strings.Join(ports, ", ")+" }")
		}
		alts = append([]alt{{match: strings.Join(own, " ")}}, alts...)
	}
	var tail []string
	if len(fr.States) > 0 {
		tail = append(tail, "ct state { "+strings.Join(fr.States, ", ")+" }")
	}
	if fr.RateLimit != "" {
		tail = append(tail, "limit rate "+fr.RateLimit)
	}
	if fr.Mark != 0 {
		tail = append(tail, fmt.Sprintf("meta mark set 0x%x", fr.Mark))
	}
	if fr.Log {
		tail = append(tail, fmt.Sprintf("log prefix %s group %d", quote(LogRulePrefix+fr.ID), LogGroup))
	}
	tail = append(tail, "counter", r.verdict(fr, chain), "comment "+quote(fr.ID))

	srcRefs, srcNets := fr.SourceParts()
	dstRefs, dstNets := fr.DestinationParts()
	s4, s6, sc := r.addrTerms("saddr", model.ObjIDs(srcRefs), srcNets)
	d4, d6, dc := r.addrTerms("daddr", model.ObjIDs(dstRefs), dstNets)
	// "Not" entries are conditions every line of their family carries.
	var neg [2][]string
	for _, side := range []struct {
		dir   string
		parts func() ([]model.ObjRef, []string)
	}{{"saddr", fr.SourceNegated}, {"daddr", fr.DestinationNegated}} {
		refs, nets := side.parts()
		n4, n6 := r.negTerms(side.dir, model.ObjIDs(refs), nets)
		neg[0], neg[1] = append(neg[0], n4...), append(neg[1], n6...)
	}
	// Locations (ADR P3) are conditions of every line of their family too:
	// the address is in (or not in) the selection's set. An address
	// without a known country is in no set.
	for _, side := range []struct {
		dir string
		loc *model.Locations
	}{{"saddr", fr.FromLocations}, {"daddr", fr.ToLocations}} {
		// Network kinds left out (ADR 0032, E10), whatever the mode: one
		// shared set per kind.
		if side.loc != nil {
			for _, k := range uniq(append([]string(nil), side.loc.ExcludeNetworkKinds...)) {
				if r.kindSets == nil {
					r.kindSets = map[string]bool{}
				}
				r.kindSets[k] = true
				n4, n6 := netKindNames(k)
				neg[0] = append(neg[0], fmt.Sprintf("ip %s != @%s", side.dir, n4))
				neg[1] = append(neg[1], fmt.Sprintf("ip6 %s != @%s", side.dir, n6))
			}
		}
		if side.loc.Empty() {
			continue
		}
		n4, n6 := r.locationSets(side.loc)
		op := ""
		if side.loc.Exclude() {
			op = "!= "
		}
		neg[0] = append(neg[0], fmt.Sprintf("ip %s %s@%s", side.dir, op, n4))
		neg[1] = append(neg[1], fmt.Sprintf("ip6 %s %s@%s", side.dir, op, n6))
	}
	// Identities (ADR I3): the source address is bound to one of them now.
	// An empty set (nobody signed in) matches nothing.
	if len(fr.FromIdentities) > 0 && chain != model.ChainOutput {
		n4, n6 := r.identitySets(fr.FromIdentities)
		neg[0] = append(neg[0], "ip saddr @"+n4)
		neg[1] = append(neg[1], "ip6 saddr @"+n6)
	}
	if fr.SynProxy {
		if len(fr.FromIdentities) > 0 {
			r.errs = append(r.errs, fmt.Sprintf("filter rule %q: the SYN proxy does not take users and groups", fr.Name))
			return
		}
		if !fr.FromLocations.Empty() || !fr.ToLocations.Empty() {
			r.errs = append(r.errs, fmt.Sprintf("filter rule %q: the SYN proxy does not take locations", fr.Name))
			return
		}
		if fr.Negates() {
			r.errs = append(r.errs, fmt.Sprintf("filter rule %q: the SYN proxy does not take \"not\" entries", fr.Name))
			return
		}
		r.synProxy(fr, chain, in, head, ports, [2][]string{s4, s6}, sc, [2][]string{d4, d6}, dc)
	}
	for _, a := range alts {
		r.ruleLines(head, a, tail, [2][]string{s4, s6}, sc, [2][]string{d4, d6}, dc, neg)
	}
}

// ruleLines writes one protocol alternative of a rule: a line per family
// and per source and destination term. A service bound to hosts adds its
// hosts as destinations.
func (r *renderer) ruleLines(head []string, a alt, tail []string, src [2][]string, sc bool, dst [2][]string, dc bool, neg [2][]string) {
	emit := func(addr ...string) {
		parts := append(append([]string(nil), head...), addr...)
		if a.match != "" {
			parts = append(parts, a.match)
		}
		fmt.Fprintf(&r.b, "\t\t%s\n", strings.Join(append(parts, tail...), " "))
	}
	var b4, b6 []string
	if a.bound {
		b4, b6 = boundTerms(a)
	}
	negates := len(neg[0])+len(neg[1]) > 0
	if !sc && !dc && !a.bound && !negates {
		emit()
		return
	}
	for fam, bound := range [2][]string{b4, b6} {
		srcs, dsts := src[fam], dst[fam]
		if (sc && len(srcs) == 0) || (dc && len(dsts) == 0) || (a.bound && len(bound) == 0) {
			continue // no address of this family on a constrained side
		}
		if !sc {
			srcs = []string{""}
		}
		if !dc {
			dsts = []string{""}
		}
		if !a.bound {
			bound = []string{""}
		}
		for _, s := range srcs {
			for _, d := range dsts {
				for _, bt := range bound {
					var addr []string
					for _, t := range []string{s, d, bt} {
						if t != "" {
							addr = append(addr, t)
						}
					}
					addr = append(addr, neg[fam]...)
					// With a "not" entry somewhere, a line without an
					// address term of its own is pinned to its family:
					// otherwise it would match the other family too and
					// let past what the other family's line excludes.
					if negates && len(addr) == 0 {
						addr = append(addr, [2]string{"meta nfproto ipv4", "meta nfproto ipv6"}[fam])
					}
					emit(addr...)
				}
			}
		}
	}
}

// The SYN proxy's TCP options toward clients: the segment size per
// family (an Ethernet MTU), the window scale and timestamps.
var proxyMSS = [2]int{1460, 1440}

// synProxy writes a SYN proxy rule's lines: in the raw chain, the
// connection attempts it answers are not tracked; ahead of the stateful
// lines, those attempts and the handshakes' last packets (invalid to
// connection tracking) go to the proxy, which connects to the server for
// the clients that complete the handshake. The raw chain runs before
// routing, so the rule names its destinations by address.
func (r *renderer) synProxy(fr *model.FilterRule, chain string, in, head, ports []string, src [2][]string, sc bool, dst [2][]string, dc bool) {
	switch {
	case fr.Action != "accept" || fr.Protocol != "tcp" || len(ports) == 0 || chain == "output":
		r.errs = append(r.errs, fmt.Sprintf("filter rule %q: the SYN proxy is for accept rules over tcp with destination ports, in or forward", fr.Name))
		return
	case !dc:
		r.errs = append(r.errs, fmt.Sprintf("filter rule %q: the SYN proxy needs destination addresses", fr.Name))
		return
	}
	if r.proxy == nil {
		r.proxy = map[string][]string{}
	}
	match := "tcp dport { " + strings.Join(ports, ", ") + " }"
	comment := "comment " + quote("synproxy:"+fr.ID)
	for fam := range 2 {
		srcs, dsts := src[fam], dst[fam]
		if (sc && len(srcs) == 0) || len(dsts) == 0 {
			continue
		}
		if !sc {
			srcs = []string{""}
		}
		for _, s := range srcs {
			for _, d := range dsts {
				addr := strings.TrimSpace(s + " " + d)
				r.raw = append(r.raw, strings.Join(append(append([]string(nil), in...), addr, match,
					"tcp flags & (fin | syn | rst | ack) == syn", "notrack", comment), " "))
				r.proxy[chain] = append(r.proxy[chain], strings.Join(append(append([]string(nil), head...), addr, match,
					"ct state { invalid, untracked }", "counter",
					fmt.Sprintf("synproxy mss %d wscale 7 timestamp sack-perm", proxyMSS[fam]), comment), " "))
			}
		}
	}
}

func intList(ports []int) []string {
	out := make([]string, len(ports))
	for i, p := range ports {
		out[i] = strconv.Itoa(p)
	}
	return out
}

// natAddr renders "ip to X" or "ip6 to X" with an optional port.
func natTarget(addr, port string) string {
	fam := "ip"
	if isV6(addr) {
		fam = "ip6"
		if port != "" {
			addr = "[" + addr + "]"
		}
	}
	if port != "" {
		addr += ":" + port
	}
	return fam + " to " + addr
}

func famAddr(dir, addr string) string {
	if addr == "" {
		return ""
	}
	if isV6(addr) {
		return "ip6 " + dir + " " + addr
	}
	return "ip " + dir + " " + addr
}

// devMatch matches the device a NAT rule names, besides its zone (the
// device of its interface reference).
func devMatch(dir, device string) string {
	if device == "" {
		return ""
	}
	return dir + " " + quote(device)
}

func (r *renderer) nat(rules []*model.NATRule) (pre, post []string) {
	add := func(list *[]string, n *model.NATRule, parts ...string) {
		var keep []string
		for _, p := range parts {
			if p != "" {
				keep = append(keep, p)
			}
		}
		*list = append(*list, strings.Join(append(keep, "comment "+quote(n.ID)), " "))
	}
	for _, n := range rules {
		if !n.Enabled {
			continue
		}
		proto := protoMatch(n.Protocol, n.Port != "")
		dport := ""
		if n.Port != "" {
			dport = "th dport " + n.Port
		}
		// A translation is written for the family of its target; source
		// networks of the other family cannot match it.
		var srcs []string
		for _, s := range n.SourceNets {
			if n.TranslateTo == "" || isV6(s) == isV6(n.TranslateTo) {
				srcs = append(srcs, s)
			}
		}
		src := ""
		if len(n.SourceNets) > 0 {
			if len(srcs) == 0 {
				continue
			}
			fam := "ip"
			if isV6(srcs[0]) {
				fam = "ip6"
			}
			src = fmt.Sprintf("%s saddr { %s }", fam, strings.Join(uniq(srcs), ", "))
		}
		switch n.Type {
		case "dnat":
			target := "dnat " + natTarget(n.TranslateTo, n.TranslatePort)
			add(&pre, n, r.zoneMatch("iifname", n.Zone), devMatch("iifname", n.Interface.ID), src, famAddr("daddr", n.Destination), proto, dport, "counter", target)
			if inside := r.reflectionInside(n); n.Reflection && inside != "" {
				// Clients behind the firewall reach the forward through its
				// outside address; the reply has to come back through us.
				if n.Destination != "" {
					add(&pre, n, inside, famAddr("daddr", n.Destination), proto, dport, "counter", target)
				} else {
					// No literal address (ADR 0035, DD4): the outside
					// address is whatever this node has now, so the match
					// is "an address of this node", which follows a new
					// address without a reload. The node's own inside
					// addresses are left out: a connection to the firewall
					// itself on that port stays the firewall's.
					add(&pre, n, inside, "fib daddr type local", r.ownInsideAddrs(n), proto, dport, "counter", target)
				}
				tport := n.TranslatePort
				if tport == "" {
					tport = n.Port
				}
				tp := ""
				if tport != "" {
					tp = "th dport " + tport
				}
				add(&post, n, inside, "ct status dnat", famAddr("daddr", n.TranslateTo), proto, tp, "counter masquerade")
			}
		case "snat":
			add(&post, n, r.zoneMatch("oifname", n.Zone), devMatch("oifname", n.Interface.ID), src, famAddr("daddr", n.Destination), proto, dport, "counter",
				"snat "+natTarget(n.TranslateTo, n.TranslatePort))
		case "masquerade":
			add(&post, n, r.zoneMatch("oifname", n.Zone), devMatch("oifname", n.Interface.ID), src, famAddr("daddr", n.Destination), proto, dport, "counter masquerade")
		case "one_to_one":
			if n.Destination == "" {
				r.errs = append(r.errs, fmt.Sprintf("nat_rule %q: one-to-one needs the outside address in destination", n.Name))
				continue
			}
			add(&pre, n, devMatch("iifname", n.Interface.ID), famAddr("daddr", n.Destination), "counter", "dnat "+natTarget(n.TranslateTo, ""))
			add(&post, n, r.zoneMatch("oifname", n.Zone), devMatch("oifname", n.Interface.ID), famAddr("saddr", n.TranslateTo), "counter", "snat "+natTarget(n.Destination, ""))
		}
	}
	return pre, post
}

// reflectionInside is the match of packets from inside for a forward's
// reflection: not from its zone, or not from its interface when it names
// no zone; empty when it names neither.
func (r *renderer) reflectionInside(n *model.NATRule) string {
	if z := r.zones[n.Zone.ID]; z != nil {
		return "iifname != @" + ident("z", &z.Meta)
	}
	if n.Interface.ID != "" {
		return "iifname != " + quote(n.Interface.ID)
	}
	return ""
}

// ownInsideAddrs excludes, for a reflection without a literal destination,
// the addresses this node's interfaces outside the forward's zone and
// interface are configured with, and an HA pair's virtual addresses that
// are not on the forward's own interfaces, in the family of the
// translation. An inside interface that takes its address by DHCP is not
// known here.
func (r *renderer) ownInsideAddrs(n *model.NATRule) string {
	v6 := isV6(n.TranslateTo)
	var out []string
	var own []*net.IPNet // the networks of the forward's own interfaces
	for _, i := range effective[*model.Interface](r, model.KindInterface) {
		if !i.Enabled {
			continue
		}
		mine := (n.Zone.ID != "" && i.Zone.ID == n.Zone.ID) || i.Device == n.Interface.ID
		for _, a := range i.Addresses {
			ip, nw, err := net.ParseCIDR(a)
			if err != nil {
				continue
			}
			if mine {
				own = append(own, nw)
				continue
			}
			if (ip.To4() == nil) == v6 {
				out = append(out, ip.String())
			}
		}
	}
	for _, v := range r.vips {
		ip, _, err := net.ParseCIDR(v)
		if err != nil {
			if ip = net.ParseIP(v); ip == nil {
				continue
			}
		}
		if (ip.To4() == nil) != v6 {
			continue
		}
		onLine := false
		for _, nw := range own {
			onLine = onLine || nw.Contains(ip)
		}
		if !onLine {
			out = append(out, ip.String())
		}
	}
	if len(out) == 0 {
		return ""
	}
	sort.Strings(out)
	fam := "ip"
	if v6 {
		fam = "ip6"
	}
	return fmt.Sprintf("%s daddr != { %s }", fam, strings.Join(uniq(out), ", "))
}

// KernelBackends lists, per pool id, the backends of services balanced in
// the packet filter on this node, for the health monitor.
func KernelBackends(st *confstore.State, opt Options) map[string]*model.LBBackendPool {
	r := &renderer{st: st, opt: opt}
	pools := map[string]*model.LBBackendPool{}
	for _, p := range effective[*model.LBBackendPool](r, model.KindLBBackendPool) {
		pools[p.ID] = p
	}
	out := map[string]*model.LBBackendPool{}
	for _, s := range effective[*model.LBService](r, model.KindLBService) {
		if p := pools[s.DefaultPool.ID]; s.Enabled && s.Mode == "kernel" && p != nil {
			out[p.ID] = p
		}
	}
	return out
}

// balance renders the services that are balanced in the packet filter: one
// destination NAT rule per service and address family that spreads new
// connections over the pool's backends by weight. A sticky pool hashes the
// client address instead of counting, so a client keeps its backend as long
// as the set of backends does not change. Draining and unhealthy backends
// are left out; connections they already have continue, because an
// established connection keeps its translation.
//
// Replies have to come back through this node: the client's address is
// preserved, so the backends need a route to it via the firewall.
func (r *renderer) balance() []string {
	pools := map[string]*model.LBBackendPool{}
	for _, p := range effective[*model.LBBackendPool](r, model.KindLBBackendPool) {
		pools[p.ID] = p
	}
	var out []string
	for _, s := range effective[*model.LBService](r, model.KindLBService) {
		if !s.Enabled || s.Mode != "kernel" {
			continue
		}
		fail := func(format string, a ...any) {
			r.errs = append(r.errs, fmt.Sprintf("lb_service %q: ", s.Name)+fmt.Sprintf(format, a...))
		}
		if s.Protocol != "tcp" && s.Protocol != "udp" {
			fail("kernel mode balances tcp and udp; %s needs the proxy", s.Protocol)
			continue
		}
		p := pools[s.DefaultPool.ID]
		if p == nil {
			fail("kernel mode needs a fallback pool that is in effect on this node")
			continue
		}
		if p.Algorithm != "weighted_round_robin" {
			fail("pool %q: %s is not available; use weighted round robin", p.Name, strings.ReplaceAll(p.Algorithm, "_", " "))
			continue
		}
		if p.ProxyProtocol != "" {
			fail("pool %q: the PROXY protocol needs the proxy; kernel mode preserves the client address by itself", p.Name)
			continue
		}
		type target struct {
			addr, port string
			weight     int
		}
		byFam := map[bool][]target{}
		for _, b := range p.Backends {
			host, port, err := net.SplitHostPort(b.Address)
			if err != nil || net.ParseIP(host) == nil {
				fail("pool %q: kernel mode needs backends by IP address, %q is not one", p.Name, b.Address)
				continue
			}
			if b.Drain || r.opt.BackendDown[b.Address] {
				continue
			}
			w := b.Weight
			if w == 0 {
				w = 1
			}
			byFam[isV6(host)] = append(byFam[isV6(host)], target{host, port, w})
		}
		for _, v6 := range []bool{false, true} {
			targets := byFam[v6]
			if len(targets) == 0 || (s.Address != "" && isV6(s.Address) != v6) {
				continue
			}
			fam := "ip"
			if v6 {
				fam = "ip6"
			}
			total, slots := 0, make([]string, 0, len(targets))
			for _, t := range targets {
				key := strconv.Itoa(total)
				if t.weight > 1 {
					key += "-" + strconv.Itoa(total+t.weight-1)
				}
				slots = append(slots, fmt.Sprintf("%s : %s . %s", key, t.addr, t.port))
				total += t.weight
			}
			pick := fmt.Sprintf("numgen inc mod %d", total)
			if p.Sticky {
				pick = fmt.Sprintf("jhash %s saddr mod %d", fam, total)
			}
			match := "meta nfproto ipv4"
			if v6 {
				match = "meta nfproto ipv6"
			}
			if s.Address != "" {
				match = famAddr("daddr", s.Address)
			}
			parts := []string{r.zoneMatch("iifname", s.Zone), match, fmt.Sprintf("%s dport %d", s.Protocol, s.Port), "counter",
				fmt.Sprintf("dnat %s addr . port to %s map { %s }", fam, pick, strings.Join(slots, ", ")), "comment " + quote(s.ID)}
			if parts[0] == "" {
				parts = parts[1:]
			}
			out = append(out, strings.Join(parts, " "))
		}
	}
	return out
}

// access renders the standing access policies: a peer bound to a user may
// reach a resource when a policy names that user, one of the user's or the
// peer's groups, or everyone. The source is the peer's own tunnel address,
// so the permission follows the identity, not a network.
//
// A policy gives standing access to the people for whom its workflow
// leaves nothing to ask for (ADR 0043): no applying second factor or
// approval step, and no failed step. A guard on a step can make that
// depend on how a person signs in. Access for the others is given for a
// limited time by the access manager when a request is approved.
func (r *renderer) access() (out, pre []string) {
	resources := map[string]*model.AccessResource{}
	for _, res := range effective[*model.AccessResource](r, model.KindAccessResource) {
		resources[res.ID] = res
	}
	userGroups := map[string]map[string]bool{}
	userSource := map[string]string{}
	for _, u := range effective[*model.User](r, model.KindUser) {
		if u.Disabled {
			continue
		}
		userSource[u.ID] = u.Source
		userGroups[u.ID] = map[string]bool{}
		for _, g := range u.Groups {
			userGroups[u.ID][g.ID] = true
		}
	}
	devices := map[string]string{}
	for _, t := range effective[*model.WGTunnel](r, model.KindWGTunnel) {
		if t.Enabled {
			devices[t.ID] = t.Device
		}
	}
	peers := effective[*model.WGPeer](r, model.KindWGPeer)
	policies := effective[*model.AccessPolicy](r, model.KindAccessPolicy)
	sort.SliceStable(policies, func(i, j int) bool { return policies[i].Name < policies[j].Name })

	// emit lets the peers allowed reach the resource: one rule per tunnel
	// device and family, matching the peers' own tunnel addresses; for a
	// resource reached by a virtual address, the translation of that
	// address to the target (prerouting), for those peers only.
	//
	// Access used from zones (ADR 0041) matches instead the devices
	// Testudo ties to the people now (their identity set, which holds
	// their WireGuard peers too), arriving from those zones.
	//
	// gate names the gate set of a policy with run-time steps (ADR 0043):
	// a rule also needs the source in it. The engine fills it with what
	// those steps let through now: the phones whose posture meets the
	// device step, or anyone while the time step's window is open, and
	// nobody outside it. With phonesOnly (a device step) only the peers of
	// paired phones count.
	emit := func(res *model.AccessResource, allowed func(p *model.WGPeer, groups map[string]bool) bool, comment string, from []model.Ref[model.Zone], ids []model.ObjRef, gate string, phonesOnly bool) {
		// https resources are reached through the proxy
		// (docs/decisions/0036-access-by-name.md, DA4): nothing here.
		if res.EffectiveReach() == model.ReachProxy {
			return
		}
		// device -> family -> source addresses
		src := map[string]map[bool][]string{}
		var zoneHead string
		var idSet [2]string
		if len(from) > 0 {
			zoneHead = r.sideMatch("iifname", from, nil)
			idSet[0], idSet[1] = r.identitySets(ids)
		}
		for _, p := range peers {
			if zoneHead != "" {
				break
			}
			dev := devices[p.Tunnel.ID]
			member, known := userGroups[p.User.ID]
			if !p.Enabled || dev == "" || !known {
				continue // no identity, no access: an unbound peer matches nothing
			}
			if !allowed(p, member) || (phonesOnly && p.Device.ID == "") {
				continue
			}
			for _, a := range p.AllowedIPs {
				ip, n, err := net.ParseCIDR(a)
				if err != nil {
					continue
				}
				if ones, bits := n.Mask.Size(); ones != bits {
					continue // only the peer's own addresses identify it
				}
				if src[dev] == nil {
					src[dev] = map[bool][]string{}
				}
				src[dev][isV6(a)] = append(src[dev][isV6(a)], ip.String())
			}
		}
		var match []string
		if res.Protocol != "any" {
			match = append(match, "meta l4proto "+res.Protocol)
		} else if res.Ports != "" {
			match = append(match, "meta l4proto { tcp, udp }")
		}
		if res.Ports != "" {
			match = append(match, "th dport { "+res.Ports+" }")
		}
		for _, f := range []struct {
			v6  bool
			fam string
		}{{false, "ip"}, {true, "ip6"}} {
			var dst, verdict []string
			var into *[]string
			if res.EffectiveReach() == model.ReachVirtual {
				// Translated only for the peers allowed: the forward chain
				// accepts what was translated (ct status dnat).
				vip, to := r.virtualTarget(res, f.v6)
				if vip == "" || to == "" {
					continue
				}
				dst, verdict, into = []string{f.fam + " daddr " + vip}, []string{"counter", "dnat " + f.fam + " to " + to}, &pre
			} else {
				dst, verdict, into = r.directTargets(res, f.v6), []string{"counter accept"}, &out
			}
			var heads [][]string
			if zoneHead != "" {
				set := idSet[0]
				if f.v6 {
					set = idSet[1]
				}
				heads = append(heads, []string{zoneHead, fmt.Sprintf("%s saddr @%s", f.fam, set)})
			}
			for _, dev := range sortedKeys(src, func(s string) string { return s }) {
				if addrs := uniq(src[dev][f.v6]); len(addrs) > 0 {
					heads = append(heads, []string{"iifname " + quote(dev), fmt.Sprintf("%s saddr { %s }", f.fam, strings.Join(addrs, ", "))})
				}
			}
			if gate != "" {
				g4, g6 := r.gateSet(gate)
				set := g4
				if f.v6 {
					set = g6
				}
				for i := range heads {
					heads[i] = append(heads[i], fmt.Sprintf("%s saddr @%s", f.fam, set))
				}
			}
			for _, h := range heads {
				for _, d := range dst {
					head := append(append([]string(nil), h...), d)
					*into = append(*into, strings.Join(append(append(append(head, match...), verdict...), "comment "+quote(comment)), " "))
				}
			}
		}
	}
	for _, pol := range policies {
		res := resources[pol.Resource.ID]
		ids, sources := r.standingPeople(pol)
		if res == nil || len(ids) == 0 {
			continue
		}
		users, grps, everyone := pol.Who()
		named := map[string]bool{}
		for _, u := range users {
			named[u.ID] = true
		}
		groups := map[string]bool{}
		for _, g := range grps {
			groups[g.ID] = true
		}
		emit(res, func(p *model.WGPeer, member map[string]bool) bool {
			if !sources[userSource[p.User.ID]] || r.standingPaused()[p.User.ID] != nil {
				return false
			}
			allowed := everyone || named[p.User.ID]
			for g := range member {
				allowed = allowed || groups[g]
			}
			for _, g := range p.Groups {
				allowed = allowed || groups[g.ID]
			}
			return allowed
		}, pol.ID, pol.FromZones(), ids, policyGate(pol), pol.DeviceStep() != nil)
	}
	// Grants: what a request was given, for one user, until it ends. The
	// grant is removed when it ends; until then it is a rule like any other.
	// A user's grants combine (ADR 0045); a grant that waits for another
	// under a policy's "one at a time" does not render until it comes
	// into force.
	grants := effective[*model.AccessGrant](r, model.KindAccessGrant)
	sort.SliceStable(grants, func(i, j int) bool { return grants[i].ID < grants[j].ID })
	inForce := model.GrantsInForce(grants, effective[*model.AccessPolicy](r, model.KindAccessPolicy))
	for _, g := range grants {
		res := resources[g.Resource.ID]
		if res == nil || !inForce[g.ID] {
			continue
		}
		from := r.grantZones(g)
		gate, phonesOnly := r.grantGate(g)
		emit(res, func(p *model.WGPeer, _ map[string]bool) bool { return p.User.ID == g.User.ID }, g.ID, from, []model.ObjRef{{ID: g.User.ID}}, gate, phonesOnly)
	}
	return out, pre
}

// policyIdentities are the people of a policy as an identity selection:
// its users, its groups, or anyone signed in.
func policyIdentities(pol *model.AccessPolicy) []model.ObjRef {
	users, groups, everyone := pol.Who()
	if everyone {
		return []model.ObjRef{{ID: model.AnySignedIn}}
	}
	var out []model.ObjRef
	for _, u := range users {
		out = append(out, model.ObjRef{ID: u.ID})
	}
	for _, g := range groups {
		out = append(out, model.ObjRef{ID: g.ID})
	}
	return out
}

// standingPaused are the users whose grant in force opens a resource that
// pauses standing access (ADR 0045): they have no standing access while
// it lasts.
func (r *renderer) standingPaused() map[string]*model.AccessGrant {
	if r.paused == nil {
		resources := map[string]*model.AccessResource{}
		for _, res := range effective[*model.AccessResource](r, model.KindAccessResource) {
			resources[res.ID] = res
		}
		r.paused = model.StandingPausedBy(effective[*model.AccessGrant](r, model.KindAccessGrant),
			effective[*model.AccessPolicy](r, model.KindAccessPolicy),
			func(id string) *model.AccessResource { return resources[id] })
	}
	return r.paused
}

// standingPeople are the people a policy gives standing access to, as an
// identity selection, and the identity sources it gives it for (ADR 0043).
// When every source gets it and nobody's standing access is paused, the
// selection is the policy's people as they are named; otherwise it is the
// users of the model the policy names who sign in through one of those
// sources and whose standing access is not paused. No sources, no people.
func (r *renderer) standingPeople(pol *model.AccessPolicy) ([]model.ObjRef, map[string]bool) {
	sources := map[string]bool{}
	for _, src := range model.IdentitySources {
		if pol.Evaluate(model.AccessFacts{Source: src}).Standing() {
			sources[src] = true
		}
	}
	paused := r.standingPaused()
	switch {
	case len(sources) == 0:
		return nil, sources
	case len(sources) == len(model.IdentitySources) && len(paused) == 0:
		return policyIdentities(pol), sources
	}
	users, groups, everyone := pol.Who()
	named := map[string]bool{}
	for _, u := range users {
		named[u.ID] = true
	}
	for _, g := range groups {
		named[g.ID] = true
	}
	var out []model.ObjRef
	for _, u := range effective[*model.User](r, model.KindUser) {
		ok := everyone || named[u.ID]
		for _, g := range u.Groups {
			ok = ok || named[g.ID]
		}
		if ok && !u.Disabled && sources[u.Source] && paused[u.ID] == nil {
			out = append(out, model.ObjRef{ID: u.ID})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, sources
}

// grantZones are the zones a grant is used from: its policy's; none (the
// user's WireGuard peers) for a break-glass grant or a policy gone.
func (r *renderer) grantZones(g *model.AccessGrant) []model.Ref[model.Zone] {
	if g.Policy.ID == "" {
		return nil
	}
	for _, pol := range effective[*model.AccessPolicy](r, model.KindAccessPolicy) {
		if pol.ID == g.Policy.ID {
			return pol.FromZones()
		}
	}
	return nil
}

// accessIdentities are the identity selections of access used from zones
// (ADR 0041): each standing policy's people and each grant's user, for
// the grants in force.
func (r *renderer) accessIdentities() [][]model.ObjRef {
	var out [][]model.ObjRef
	for _, pol := range effective[*model.AccessPolicy](r, model.KindAccessPolicy) {
		if len(pol.FromZones()) > 0 {
			if refs, _ := r.standingPeople(pol); len(refs) > 0 {
				out = append(out, refs)
			}
		}
	}
	grants := effective[*model.AccessGrant](r, model.KindAccessGrant)
	inForce := model.GrantsInForce(grants, effective[*model.AccessPolicy](r, model.KindAccessPolicy))
	for _, g := range grants {
		if inForce[g.ID] && len(r.grantZones(g)) > 0 {
			out = append(out, []model.ObjRef{{ID: g.User.ID}})
		}
	}
	return out
}

// bridgeForward keeps IPv6 working between the hosts of a bridge whose
// ports the filter sees (ADR 0041): their neighbour and router discovery
// passes; everything else between them meets the zone and the rules.
func (r *renderer) bridgeForward() []string {
	var out []string
	bridges := effective[*model.Bridge](r, model.KindBridge)
	sort.Slice(bridges, func(i, j int) bool { return bridges[i].Device < bridges[j].Device })
	for _, b := range bridges {
		if b.Enabled && b.FilterPorts {
			dev := quote(b.Device)
			out = append(out, fmt.Sprintf("iifname %s oifname %s icmpv6 type { nd-router-solicit, nd-router-advert, nd-neighbor-solicit, nd-neighbor-advert } counter accept comment %s",
				dev, dev, quote("bridge:"+b.ID+":neighbour-discovery")))
		}
	}
	return out
}

// dhcpv6ClientInput lets the answers of a provider's DHCPv6 server in on
// the upstream interfaces of the node's DHCPv6 clients: they come from the
// server's link-local address to the client's, which connection tracking
// cannot match to the multicast request.
func (r *renderer) dhcpv6ClientInput() []string {
	var devs []string
	for _, c := range effective[*model.DHCPv6Client](r, model.KindDHCPv6Client) {
		if c.Enabled {
			devs = append(devs, quote(c.Interface.ID))
		}
	}
	if len(devs) == 0 {
		return nil
	}
	sort.Strings(devs)
	return []string{fmt.Sprintf("iifname { %s } ip6 saddr fe80::/10 udp sport 547 udp dport 546 counter accept comment \"dhcpv6_client\"",
		strings.Join(devs, ", "))}
}

// ipsecInput lets IKE (UDP 500 and 4500, NAT traversal) and ESP in from
// the peers of the node's IPsec tunnels; from anyone for a tunnel that only
// answers, or names its peer by host name. What comes out of a tunnel
// arrives on its device and meets the zone that device is in.
func (r *renderer) ipsecInput() []string {
	var out []string
	for _, t := range effective[*model.IPsecTunnel](r, model.KindIPsecTunnel) {
		if !t.Enabled {
			continue
		}
		from := ""
		if ip := net.ParseIP(t.RemoteAddress); ip != nil {
			fam := "ip"
			if ip.To4() == nil {
				fam = "ip6"
			}
			from = fam + " saddr " + ip.String() + " "
		}
		out = append(out,
			fmt.Sprintf("%sudp dport { 500, 4500 } counter accept comment %s", from, quote("ipsec_tunnel:"+t.ID+":ike")),
			fmt.Sprintf("%smeta l4proto esp counter accept comment %s", from, quote("ipsec_tunnel:"+t.ID+":esp")))
	}
	return out
}

// wireguardInput lets the handshakes and data of the node's WireGuard
// tunnels in on their listen ports, from anywhere: a tunnel answers only
// to the keys it knows, and road warriors come from addresses nobody
// knows in advance. What comes out of a tunnel arrives on its device and
// meets the zone that device is in.
func (r *renderer) wireguardInput() []string {
	var out []string
	for _, t := range effective[*model.WGTunnel](r, model.KindWGTunnel) {
		if t.Enabled && t.ListenPort > 0 {
			out = append(out, fmt.Sprintf("udp dport %d counter accept comment %s", t.ListenPort, quote("wg_tunnel:"+t.ID)))
		}
	}
	return out
}

// verdict is a rule's action as the kernel's verdict. inspect (ADR P2)
// hands the forwarded connection to the IPS when it runs inline here, and
// accepts it otherwise (the rule says so in Diagnose and the rule table).
func (r *renderer) verdict(fr *model.FilterRule, chain string) string {
	if fr.Action != "inspect" {
		return fr.Action
	}
	if pol := r.ipsPolicy(); pol != nil && chain == model.ChainForward {
		return ipsQueue(pol)
	}
	return "accept"
}

// ipsPolicy is the enabled inline IPS policy of this node, if any.
func (r *renderer) ipsPolicy() *model.IPSPolicy {
	var pol *model.IPSPolicy
	for _, p := range effective[*model.IPSPolicy](r, model.KindIPSPolicy) {
		if p.Enabled && p.Mode == "ips" {
			pol = p
		}
	}
	return pol
}

// ipsQueue is the verdict that queues to the IPS.
func ipsQueue(pol *model.IPSPolicy) string {
	flags := []string{}
	if !pol.FailClosed {
		flags = append(flags, "bypass")
	}
	to := fmt.Sprint(pol.Queue)
	if pol.Threads > 1 {
		flags = append(flags, "fanout")
		to = fmt.Sprintf("%d-%d", pol.Queue, pol.Queue+pol.Threads-1)
	}
	if len(flags) > 0 {
		return "queue flags " + strings.Join(flags, ",") + " to " + to
	}
	return "queue to " + to
}

// ips queues the forwarded traffic of the IPS policy's zones to
// Suricata, when it runs inline on this node.
func (r *renderer) ips() []string {
	pol := r.ipsPolicy()
	if pol == nil {
		return nil
	}
	verdict := ipsQueue(pol)
	var out []string
	for _, z := range pol.Zones {
		zone := r.zones[z.ID]
		if zone == nil {
			r.errs = append(r.errs, fmt.Sprintf("ips policy %q: zone %s is not there", pol.Name, z.ID))
			continue
		}
		set := ident("z", &zone.Meta)
		tag := quote("ips_policy:" + pol.ID)
		out = append(out, fmt.Sprintf("iifname @%s %s comment %s", set, verdict, tag), fmt.Sprintf("oifname @%s %s comment %s", set, verdict, tag))
	}
	return out
}

// offload puts the established TCP and UDP flows between the node's
// forwarding devices on a flowtable. The devices of the IPS's zones are
// left out: their traffic has to reach the queue.
func (r *renderer) offload() (string, []string) {
	p := r.policy()
	if p == nil || !p.FlowOffload {
		return "", nil
	}
	inspected := map[string]bool{}
	for _, pol := range effective[*model.IPSPolicy](r, model.KindIPSPolicy) {
		if pol.Enabled {
			for _, z := range pol.Zones {
				for _, dev := range r.zoneIfs[z.ID] {
					inspected[dev] = true
				}
			}
		}
	}
	var devs []string
	for _, list := range r.zoneIfs {
		for _, d := range list {
			if !inspected[d] && (r.opt.Present == nil || r.opt.Present(d)) {
				devs = append(devs, d)
			}
		}
	}
	devs = uniq(devs)
	if len(devs) < 2 {
		return "", nil // nothing to forward between
	}
	quoted := make([]string, len(devs))
	for i, d := range devs {
		quoted[i] = quote(d)
	}
	ft := fmt.Sprintf("\tflowtable %s {\n\t\thook ingress priority filter\n\t\tdevices = { %s }\n", Flowtable, strings.Join(quoted, ", "))
	if p.HardwareOffload {
		ft += "\t\tflags offload\n"
	}
	// The flowtable counts: an offloaded connection's conntrack counters
	// keep growing instead of freezing at the moment of offload (ADR flow
	// counters C2).
	ft += "\t\tcounter\n\t}\n"
	return ft, []string{fmt.Sprintf(`meta l4proto { tcp, udp } ct state established flow add @%s comment "defaults:offload"`, Flowtable)}
}

// Flowtable is the name of the fast path.
const Flowtable = "fastpath"

// AliasNetworks resolves aliases to their networks the way rules see them:
// entries, nested aliases and the run-time content in elements.
// AliasNetworks is the content of address references (aliases, hosts,
// host groups) as networks, with the run-time content of the dynamic ones
// (their elements in opt) and ranges as prefixes: what the early-drop
// filter loads.
func AliasNetworks(st *confstore.State, opt Options, ids []string) ([]string, error) {
	r := &renderer{st: st, opt: opt, aliases: map[string]*model.Alias{}}
	for _, a := range effective[*model.Alias](r, model.KindAlias) {
		r.aliases[a.ID] = a
	}
	r.loadObjects()
	static, runtime, err := r.AddressContent(ids)
	out := static
	for _, id := range runtime {
		out = append(out, opt.Elements[id]...)
	}
	if err != nil {
		r.errs = append(r.errs, err.Error())
	}
	return uniq(out), r.err()
}

// Ended says a temporary rule's end has passed at now (zero: the present).
func Ended(fr *model.FilterRule, now time.Time) bool {
	if fr.EndsAt == nil {
		return false
	}
	if now.IsZero() {
		now = time.Now()
	}
	return !fr.EndsAt.After(now)
}

// transitForward lets the fabric carry traffic between two other sites
// through this node: in at one tunnel, out at another, between networks
// the fabric announces.
func transitForward(plan mesh.Plan) []string {
	devs := make([]string, 0, len(plan.Tunnels))
	for _, d := range plan.Devices() {
		devs = append(devs, quote(d))
	}
	nets := map[bool][]string{}
	seen := map[string]bool{}
	slots := make([]int, 0, len(plan.Accept))
	for s := range plan.Accept {
		slots = append(slots, s)
	}
	sort.Ints(slots)
	for _, s := range slots {
		for _, n := range plan.Accept[s] {
			if !seen[n] {
				seen[n] = true
				v6 := strings.Contains(n, ":")
				nets[v6] = append(nets[v6], n)
			}
		}
	}
	var out []string
	for _, fam := range []struct {
		v6  bool
		cmd string
	}{{false, "ip"}, {true, "ip6"}} {
		if len(nets[fam.v6]) == 0 {
			continue
		}
		set := strings.Join(nets[fam.v6], ", ")
		out = append(out, fmt.Sprintf("iifname { %s } oifname { %s } %s saddr { %s } %s daddr { %s } counter accept comment \"fabric: transit\"",
			strings.Join(devs, ", "), strings.Join(devs, ", "), fam.cmd, set, fam.cmd, set))
	}
	return out
}
