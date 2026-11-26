package confapi

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"slices"
	"strconv"
	"strings"

	"github.com/noahzmr/testudo/internal/confstore"
	"github.com/noahzmr/testudo/internal/model"
)

// What a host brings with it (step 3.6 of docs/integration/
// adr-journeys.md, ADR I4): POST /api/v1/hosts/related takes a host as the
// form has it and answers the objects that would publish and serve it,
// each with its consequence in one line, the defaults it took from where,
// and its conflicts with their fixes. It changes nothing: the form puts
// the ones ticked into its change set with the host, and the review lists
// them before one apply.

// Write is one object a proposal or a fix writes into the change set.
type Write struct {
	Plural string `json:"plural"`
	Method string `json:"method"` // POST or PUT
	ID     string `json:"id"`
	// Version is the If-Match of a PUT.
	Version int64           `json:"version,omitempty"`
	Object  json.RawMessage `json:"object"`
}

// Fix is another way to resolve a conflict: another write, or none.
type Fix struct {
	Label string `json:"label"`
	Write *Write `json:"write,omitempty"`
}

// Conflict is what stands in the way, with what can be done.
type Conflict struct {
	Message string `json:"message"`
	Fixes   []Fix  `json:"fixes,omitempty"`
}

// Proposal is one related object.
type Proposal struct {
	Key         string     `json:"key"` // dns_a, dns_aaaa, ptr, dhcp, service:<id>, group:<id>, nac
	Title       string     `json:"title"`
	Consequence string     `json:"consequence"`
	Default     string     `json:"default,omitempty"` // where the defaults came from
	Checked     bool       `json:"checked"`
	Write       *Write     `json:"write,omitempty"`
	Conflicts   []Conflict `json:"conflicts,omitempty"`
	// Allowed is false when the caller may not write the object's kind;
	// Needs says what would allow it.
	Allowed bool   `json:"allowed"`
	Needs   string `json:"needs,omitempty"`
}

// relatedHost is the host as the form has it.
type relatedHost struct {
	ID        string   `json:"id"`
	Name      string   `json:"name"`
	Addresses []string `json:"addresses"`
	FQDNs     []string `json:"fqdns"`
	MAC       string   `json:"mac"`
}

func (s *Server) hostRelated(w http.ResponseWriter, r *http.Request) {
	info, _ := model.Lookup(string(model.KindHost))
	if !who(r).mayKindAnywhere(info, "read") {
		fail(w, http.StatusForbidden, "forbidden", "needs "+info.Desc.Perm+":view")
		return
	}
	body, err := readBody(w, r, 1<<16)
	var h relatedHost
	if err == nil {
		err = json.Unmarshal(body, &h)
	}
	if err != nil || h.ID == "" || h.Name == "" {
		fail(w, http.StatusBadRequest, "bad_request", "the body is the host: id, name, addresses, fqdns, mac")
		return
	}
	var leases []leaseSeen
	if s.DHCPLeases != nil {
		leases = leasesOf(r.Context(), s.DHCPLeases)
	}
	var ports []uint16
	if s.DevicePorts != nil {
		for _, a := range h.Addresses {
			ports = append(ports, s.DevicePorts(a, h.MAC)...)
		}
	}
	props := proposeRelated(s.Store.Current(), h, leases, ports)
	for i := range props {
		p := &props[i]
		if p.Write == nil {
			p.Allowed = true
			continue
		}
		k, _ := model.Lookup(p.Write.Plural)
		verb := map[string]string{"POST": "create", "PUT": "update"}[p.Write.Method]
		p.Allowed = who(r).mayKindAnywhere(k, "write")
		if !p.Allowed {
			p.Needs = k.Desc.Perm + ":" + verb
			p.Checked = false
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"proposals": props})
}

// leaseSeen is a lease as far as conflicts care.
type leaseSeen struct {
	Address   string `json:"address"`
	HWAddress string `json:"hw_address"`
	Active    bool   `json:"active"`
}

func leasesOf(ctx context.Context, f func(context.Context) (any, error)) []leaseSeen {
	v, err := f(ctx)
	if err != nil {
		return nil
	}
	b, _ := json.Marshal(v)
	var out []leaseSeen
	_ = json.Unmarshal(b, &out)
	return out
}

func mustJSON(v any) json.RawMessage {
	b, _ := json.Marshal(v)
	return b
}

// proposeRelated is the work of hostRelated, on a state.
func proposeRelated(st *confstore.State, h relatedHost, leases []leaseSeen, openPorts []uint16) []Proposal {
	var out []Proposal
	var v4, v6 []netip.Addr
	for _, a := range h.Addresses {
		if ip, err := netip.ParseAddr(a); err == nil {
			if ip.Unmap().Is4() {
				v4 = append(v4, ip.Unmap())
			} else {
				v6 = append(v6, ip)
			}
		}
	}
	ref := model.Ref[model.Host]{ID: h.ID}

	// The scope an address is in gives the domain and the reservation.
	var scope *model.DHCPScope
	var scopeNet *net.IPNet
	for _, e := range st.List(model.KindDHCPScope) {
		sc := e.(*model.DHCPScope)
		_, n, err := net.ParseCIDR(sc.Subnet)
		if err != nil {
			continue
		}
		for _, a := range append(slices.Clone(v4), v6...) {
			if n.Contains(net.IP(a.AsSlice())) && scope == nil {
				scope, scopeNet = sc, n
			}
		}
	}
	domain, from := localDomain(st, scope)
	fqdn := ""
	for _, f := range h.FQDNs {
		if strings.HasSuffix(strings.ToLower(f), "."+domain) {
			fqdn = strings.ToLower(f)
		}
	}
	if fqdn == "" && model.ValidHostname(strings.ToLower(h.Name)) {
		fqdn = strings.ToLower(h.Name) + "." + domain
	}

	// A and AAAA records of the host, with their reverse entries.
	records := map[string]*model.DNSRecord{} // existing, by "name|type"
	for _, e := range st.List(model.KindDNSRecord) {
		rc := e.(*model.DNSRecord)
		records[strings.ToLower(strings.TrimSuffix(rc.Host, "."))+"|"+rc.Type] = rc
	}
	for _, f := range []struct {
		key, typ string
		addrs    []netip.Addr
	}{{"dns_a", "A", v4}, {"dns_aaaa", "AAAA", v6}} {
		if len(f.addrs) == 0 || fqdn == "" {
			continue
		}
		rec := model.DNSRecord{Meta: model.Meta{ID: confstore.NewID(), Name: slug(h.Name + "-" + strings.ToLower(f.typ))}, Host: fqdn, Type: f.typ, Target: ref}
		p := Proposal{Key: f.key, Title: fmt.Sprintf("DNS %s record %s", f.typ, fqdn), Checked: true,
			Consequence: fmt.Sprintf("%s resolves to %s, and follows the host when its addresses change.", fqdn, joinAddrs(f.addrs)),
			Default:     "the domain " + domain + " " + from,
			Write:       &Write{Plural: "dns-records", Method: "POST", ID: rec.ID, Object: mustJSON(rec)}}
		if old, ok := records[fqdn+"|"+f.typ]; ok && old.Target.ID != h.ID {
			reuse := *old
			reuse.Target, reuse.Value = ref, ""
			p.Conflicts = append(p.Conflicts, Conflict{
				Message: fmt.Sprintf("%s already has an %s record (%q, %s).", fqdn, f.typ, old.Name, recordWhat(st, old)),
				Fixes: []Fix{
					{Label: "Use it for this host: it follows the host from now on", Write: &Write{Plural: "dns-records", Method: "PUT", ID: old.ID, Version: old.Version, Object: mustJSON(reuse)}},
					{Label: "Leave it, and publish no " + f.typ + " record"},
				}})
			p.Write = p.Conflicts[0].Fixes[0].Write
		}
		out = append(out, p)
	}
	// The reverse entries are part of an address record; unticking them
	// sets no_ptr on the records.
	if len(v4)+len(v6) > 0 && fqdn != "" {
		var zones []string
		for _, a := range append(slices.Clone(v4), v6...) {
			zones = append(zones, reverseZone(a))
		}
		out = append(out, Proposal{Key: "ptr", Title: "Reverse entries (PTR)", Checked: true,
			Consequence: fmt.Sprintf("Looking up %s answers %s.", joinAddrs(append(slices.Clone(v4), v6...)), fqdn),
			Default:     "the reverse zone " + strings.Join(slices.Compact(zones), ", ") + " from the subnet"})
	}

	// A DHCP reservation in the scope of the host's address.
	if scope != nil && h.MAC != "" {
		inScope := ""
		for _, a := range append(slices.Clone(v4), v6...) {
			if scopeNet.Contains(net.IP(a.AsSlice())) {
				inScope = a.String()
				break
			}
		}
		upd := *scope
		upd.Reservations = append(slices.Clone(scope.Reservations), model.DHCPReservation{HostRef: ref})
		p := Proposal{Key: "dhcp", Title: "DHCP reservation in " + scope.Name, Checked: true,
			Consequence: fmt.Sprintf("%s always gets %s from the DHCP server, under the host's name.", strings.ToUpper(h.MAC), inScope),
			Default:     "the scope " + scope.Name + " (" + scope.Subnet + ") holds " + inScope,
			Write:       &Write{Plural: "dhcp-scopes", Method: "PUT", ID: scope.ID, Version: scope.Version, Object: mustJSON(upd)}}
		ip := net.ParseIP(inScope)
		for _, pool := range scope.Pools {
			if inPool(pool, ip) {
				p.Conflicts = append(p.Conflicts, Conflict{Message: fmt.Sprintf("%s is in the pool %s: the server could also hand it to another client before the reservation applies.", inScope, pool),
					Fixes: []Fix{{Label: "Reserve it anyway"}, {Label: "Choose an address outside the pool in the host's form"}}})
			}
		}
		for _, x := range scope.Reservations {
			f, _ := st.FollowReservation(x, scopeNet)
			switch {
			case x.HostRef.ID == h.ID:
				p.Checked, p.Write = false, nil
				p.Consequence = "The host's reservation is there already."
			case strings.EqualFold(f.MAC, h.MAC):
				p.Conflicts = append(p.Conflicts, Conflict{Message: fmt.Sprintf("%s has a reservation already, for %s.", strings.ToUpper(h.MAC), f.Address)})
			case f.Address == inScope:
				p.Conflicts = append(p.Conflicts, Conflict{Message: fmt.Sprintf("%s is reserved already, for %s.", inScope, strings.ToUpper(f.MAC))})
			}
		}
		for _, l := range leases {
			if l.Active && l.Address == inScope && !strings.EqualFold(l.HWAddress, h.MAC) {
				p.Conflicts = append(p.Conflicts, Conflict{Message: fmt.Sprintf("%s is leased now to %s, another device.", inScope, strings.ToUpper(l.HWAddress))})
			}
		}
		out = append(out, p)
	}

	// Services on the host's open ports, from what discovery found.
	for _, e := range st.List(model.KindService) {
		svc := e.(*model.Service)
		port, ok := servesPort(svc, openPorts)
		if !ok || slices.ContainsFunc(svc.Hosts, func(o model.ObjRef) bool { return o.ID == h.ID }) {
			continue
		}
		upd := *svc
		upd.Hosts = append(slices.Clone(svc.Hosts), model.ObjRef{ID: h.ID})
		out = append(out, Proposal{Key: "service:" + svc.ID, Title: "Bound service " + svc.Name,
			Consequence: fmt.Sprintf("Rules about %s name this host; discovery found port %d open on it.", svc.Name, port),
			Default:     "open ports from the device's evidence",
			Write:       &Write{Plural: "services", Method: "PUT", ID: svc.ID, Version: svc.Version, Object: mustJSON(upd)}})
	}

	// Groups the host's neighbours are in.
	for _, e := range st.List(model.KindHostGroup) {
		g := e.(*model.HostGroup)
		if scopeNet == nil || slices.ContainsFunc(g.Members, func(o model.ObjRef) bool { return o.ID == h.ID }) {
			continue
		}
		near := 0
		for _, m := range g.Members {
			if other, ok := st.Get(model.KindHost, m.ID); ok {
				for _, a := range other.(*model.Host).Addresses {
					if ip := net.ParseIP(a); ip != nil && scopeNet.Contains(ip) {
						near++
						break
					}
				}
			}
		}
		if near == 0 {
			continue
		}
		upd := *g
		upd.Members = append(slices.Clone(g.Members), model.ObjRef{ID: h.ID})
		out = append(out, Proposal{Key: "group:" + g.ID, Title: "Member of " + g.Name,
			Consequence: fmt.Sprintf("Rules about %s include this host.", g.Name),
			Default:     fmt.Sprintf("%d hosts of %s are in it", near, scopeNet),
			Write:       &Write{Plural: "host-groups", Method: "PUT", ID: g.ID, Version: g.Version, Object: mustJSON(upd)}})
	}

	// A NAC endpoint for the host's MAC, when network access is in use.
	if h.MAC != "" && len(st.List(model.KindRADIUSClient)) > 0 {
		var have, linked *model.NACEndpoint
		for _, e := range st.List(model.KindNACEndpoint) {
			ep := e.(*model.NACEndpoint)
			if strings.EqualFold(ep.MAC, h.MAC) {
				have = ep
			} else if ep.Host.ID == h.ID {
				linked = ep
			}
		}
		switch {
		case have == nil && linked != nil:
			// The host's MAC changed: its endpoint is offered the new one,
			// never given it unasked (a MAC is what 802.1X and MAB allow).
			upd := *linked
			upd.MAC = strings.ToLower(h.MAC)
			out = append(out, Proposal{Key: "nac", Title: "Network access endpoint " + linked.Name + ": the new MAC",
				Consequence: fmt.Sprintf("The endpoint authorises %s instead of %s.", strings.ToUpper(h.MAC), strings.ToUpper(linked.MAC)),
				Write:       &Write{Plural: "nac-endpoints", Method: "PUT", ID: linked.ID, Version: linked.Version, Object: mustJSON(upd)}})
		case have == nil:
			ep := model.NACEndpoint{Meta: model.Meta{ID: confstore.NewID(), Name: slug(h.Name)}, MAC: strings.ToLower(h.MAC), Host: ref}
			out = append(out, Proposal{Key: "nac", Title: "Network access endpoint",
				Consequence: strings.ToUpper(h.MAC) + " is a known endpoint of this host: NAC policies about the host match it.",
				Write:       &Write{Plural: "nac-endpoints", Method: "POST", ID: ep.ID, Object: mustJSON(ep)}})
		case have.Host.ID != h.ID:
			upd := *have
			upd.Host = ref
			out = append(out, Proposal{Key: "nac", Title: "Network access endpoint " + have.Name,
				Consequence: "The endpoint of " + strings.ToUpper(h.MAC) + " is linked to this host.",
				Write:       &Write{Plural: "nac-endpoints", Method: "PUT", ID: have.ID, Version: have.Version, Object: mustJSON(upd)}})
		}
	}
	return out
}

// localDomain is the domain names are made under, and where it came from.
func localDomain(st *confstore.State, scope *model.DHCPScope) (string, string) {
	if scope != nil && scope.Domain != "" {
		return strings.TrimSuffix(strings.ToLower(scope.Domain), "."), "of the DHCP scope " + scope.Name
	}
	for _, e := range st.List(model.KindNodeSettings) {
		if ns := e.(*model.NodeSettings); ns.Scope == model.ScopeGlobal && ns.DHCPDefaultDomain != "" {
			return strings.TrimSuffix(strings.ToLower(ns.DHCPDefaultDomain), "."), "of the DHCP settings"
		}
	}
	for _, e := range st.List(model.KindDNSResolver) {
		if d := e.(*model.DNSResolver); d.LocalDomain != "" {
			return strings.TrimSuffix(strings.ToLower(d.LocalDomain), "."), "of the resolver " + d.Name
		}
	}
	return "home.arpa", "(the default local domain)"
}

func recordWhat(st *confstore.State, r *model.DNSRecord) string {
	if r.Target.ID != "" {
		if h, ok := st.Get(model.KindHost, r.Target.ID); ok {
			return "publishing host " + h.GetMeta().Name
		}
	}
	return "pointing at " + r.Value
}

func reverseZone(a netip.Addr) string {
	if a.Is4() {
		b := a.As4()
		return fmt.Sprintf("%d.%d.%d.in-addr.arpa", b[2], b[1], b[0])
	}
	b := a.As16()
	var parts []string
	for i := 7; i >= 0; i-- {
		parts = append(parts, fmt.Sprintf("%x.%x", b[i]&0xf, b[i]>>4))
	}
	return strings.Join(parts, ".") + ".ip6.arpa"
}

func joinAddrs(as []netip.Addr) string {
	s := make([]string, len(as))
	for i, a := range as {
		s[i] = a.String()
	}
	return strings.Join(s, ", ")
}

// inPool reports whether ip is in a pool ("a-b" or a network).
func inPool(pool string, ip net.IP) bool {
	if ip == nil {
		return false
	}
	if lo, hi, ok := strings.Cut(pool, "-"); ok {
		a, b := netip.MustParseAddr(strings.TrimSpace(lo)), netip.MustParseAddr(strings.TrimSpace(hi))
		x, ok := netip.AddrFromSlice(ip)
		if !ok {
			return false
		}
		x = x.Unmap()
		return a.Compare(x) <= 0 && x.Compare(b) <= 0
	}
	if _, n, err := net.ParseCIDR(pool); err == nil {
		return n.Contains(ip)
	}
	return false
}

// servesPort reports the first open port the service names.
func servesPort(svc *model.Service, open []uint16) (uint16, bool) {
	for _, p := range open {
		for _, r := range svc.Ports {
			lo, hi, isRange := strings.Cut(r, "-")
			a, err := strconv.Atoi(lo)
			if err != nil {
				continue
			}
			b := a
			if isRange {
				if b, err = strconv.Atoi(hi); err != nil {
					continue
				}
			}
			if int(p) >= a && int(p) <= b {
				return p, true
			}
		}
	}
	return 0, false
}

// slug makes a name an object name.
func slug(s string) string {
	s = strings.ToLower(s)
	var b strings.Builder
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9', r == '.', r == '_', r == '-':
			b.WriteRune(r)
		default:
			b.WriteRune('-')
		}
	}
	out := strings.Trim(b.String(), "-.")
	if len(out) > 63 {
		out = out[:63]
	}
	return out
}
