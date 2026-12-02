package confstore

import (
	"encoding/json"
	"fmt"
	"net/netip"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/dateo/testudo/internal/model"
)

// Virtual addresses of access resources (docs/decisions/0036-access-by-name.md,
// DA2): a resource reached by a virtual address gets one IPv4 and, with an
// IPv6 pool, one IPv6 address from the access settings' pools. They are
// assigned here, in the model, so they replicate with the record and are
// audited, and they stay with the resource until the pool no longer holds
// them.

// withAccessSettings adds the creation of the access settings, with the
// default pools and a generated unique local IPv6 network, to ops that
// make the first resource that needs a virtual address. It runs before
// prepare, which stays deterministic: the random network comes in as an op.
func withAccessSettings(cur *State, ops []Op) []Op {
	if len(cur.objects[model.KindAccessSettings]) > 0 {
		return ops
	}
	need := false
	for _, op := range ops {
		switch {
		case op.Kind == model.KindAccessSettings && op.Type == OpCreate:
			return ops
		case op.Kind == model.KindAccessResource && op.Type != OpDelete:
			if e, err := model.Decode(op.Kind, op.Object); err == nil && e.(*model.AccessResource).EffectiveReach() == model.ReachVirtual {
				need = true
			}
		}
	}
	if !need {
		return ops
	}
	settings := &model.AccessSettings{
		Meta:          model.Meta{ID: NewID(), Name: "access", Scope: model.ScopeGlobal, Description: "Made with the defaults for the first resource reached by a virtual address"},
		VirtualPoolV4: model.DefaultVirtualPoolV4,
		VirtualPoolV6: model.NewULA64(),
	}
	b, _ := json.Marshal(settings)
	return append(slices.Clone(ops), Op{Type: OpCreate, Kind: model.KindAccessSettings, ID: settings.ID, Object: b})
}

// assignVirtual gives every resource reached by a virtual address its
// addresses and takes them from those that are not. inOps are the
// resources the transaction itself creates or updates; their addresses
// start from what prev held (a write cannot set them), except on create,
// where an address that is free and in the pool is kept (an import).
// It returns the resources outside inOps it had to change, already copied
// and stored in s.
func (s *State) assignVirtual(prev *State, inOps map[string]OpType, index int64, actor string, now time.Time) []model.Entity {
	var settings *model.AccessSettings
	for _, id := range sortedKeys(s.objects[model.KindAccessSettings]) {
		settings = s.objects[model.KindAccessSettings][id].(*model.AccessSettings)
		break
	}
	v4, v6 := settings.Pools()

	ids := sortedKeys(s.objects[model.KindAccessResource])
	want := make(map[string][2]netip.Addr, len(ids))
	used := map[netip.Addr]bool{}
	// Pass 1: what each resource keeps, in id order.
	for _, id := range ids {
		r := s.objects[model.KindAccessResource][id].(*model.AccessResource)
		if r.EffectiveReach() != model.ReachVirtual {
			continue
		}
		base := r.VirtualAddresses
		if inOps[id] == OpUpdate {
			base = nil
			if old, ok := prev.peek(model.KindAccessResource, id).(*model.AccessResource); ok {
				base = old.VirtualAddresses
			}
		}
		var w [2]netip.Addr
		for _, a := range base {
			addr, err := netip.ParseAddr(a)
			if err != nil || used[addr] {
				continue
			}
			switch {
			case addr.Is4() && v4.Contains(addr) && !w[0].IsValid():
				w[0] = addr
			case addr.Is6() && v6.IsValid() && v6.Contains(addr) && !w[1].IsValid():
				w[1] = addr
			default:
				continue
			}
			used[addr] = true
		}
		want[id] = w
	}
	// Pass 2: the missing ones, lowest free first, in id order.
	for _, id := range ids {
		w, ok := want[id]
		if !ok {
			continue
		}
		if !w[0].IsValid() {
			if a, ok := model.NextFree(v4, used); ok {
				w[0], used[a] = a, true
			}
		}
		if !w[1].IsValid() && v6.IsValid() {
			if a, ok := model.NextFree(v6, used); ok {
				w[1], used[a] = a, true
			}
		}
		want[id] = w
	}

	var changed []model.Entity
	for _, id := range ids {
		r := s.objects[model.KindAccessResource][id].(*model.AccessResource)
		var addrs []string
		for _, a := range want[id] {
			if a.IsValid() {
				addrs = append(addrs, a.String())
			}
		}
		if slices.Equal(addrs, r.VirtualAddresses) {
			continue
		}
		if _, mine := inOps[id]; mine {
			r.VirtualAddresses = addrs
			continue
		}
		// Another resource's addresses move (the pool changed): a copy,
		// the earlier state's object stays as it was.
		cp := copyEntity(r).(*model.AccessResource)
		cp.VirtualAddresses = addrs
		cp.Version, cp.UpdatedAt, cp.UpdatedBy = index, now, actor
		s.objects[model.KindAccessResource][id] = cp
		changed = append(changed, cp)
	}
	return changed
}

func copyEntity(e model.Entity) model.Entity {
	c, err := model.Decode(e.Kind(), mustJSON(e))
	if err != nil {
		panic(err) // what was stored decodes
	}
	return c
}

func sortedKeys(m map[string]model.Entity) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// signInChecks: one sign-in settings object.
func signInChecks(s *State, add func(e model.Entity, field, format string, args ...any)) {
	all := sortedByName(s.objects[model.KindSignInSettings])
	for _, e := range all[min(1, len(all)):] {
		add(e, "name", "there is one sign-in settings object, %q already exists", all[0].GetMeta().Name)
	}
}

// accessChecks: one access settings object; pools that overlap no network
// of the installation; a virtual address per resource that is its own.
func accessChecks(s *State, add func(e model.Entity, field, format string, args ...any)) {
	all := sortedByName(s.objects[model.KindAccessSettings])
	for _, e := range all[min(1, len(all)):] {
		add(e, "name", "there is one access settings object, %q already exists", all[0].GetMeta().Name)
	}
	var settings *model.AccessSettings
	if len(all) > 0 {
		settings = all[0].(*model.AccessSettings)
	}
	v4, v6 := settings.Pools()

	// What the pools may not overlap: where a virtual address would be
	// ambiguous to the members that translate it.
	type taken struct {
		what string
		p    netip.Prefix
	}
	var nets []taken
	addNet := func(what, cidr string) {
		if p, err := netip.ParsePrefix(cidr); err == nil {
			nets = append(nets, taken{what, p.Masked()})
		} else if a, err := netip.ParseAddr(cidr); err == nil {
			nets = append(nets, taken{what, netip.PrefixFrom(a, a.BitLen())})
		}
	}
	for _, e := range sortedByName(s.objects[model.KindInterface]) {
		for _, a := range e.(*model.Interface).Addresses {
			addNet("interface "+e.GetMeta().Name, a)
		}
	}
	for _, e := range sortedByName(s.objects[model.KindWGTunnel]) {
		for _, a := range e.(*model.WGTunnel).Addresses {
			addNet("WireGuard tunnel "+e.GetMeta().Name, a)
		}
	}
	for _, e := range sortedByName(s.objects[model.KindSite]) {
		for _, a := range e.(*model.Site).Networks {
			addNet("site "+e.GetMeta().Name, a)
		}
	}
	for _, e := range sortedByName(s.objects[model.KindRoute]) {
		if d := e.(*model.Route).Destination; d != "0.0.0.0/0" && d != "::/0" {
			addNet("route "+e.GetMeta().Name, d)
		}
	}
	for _, e := range sortedByName(s.objects[model.KindAccessResource]) {
		if t := e.(*model.AccessResource).Target; t != "" {
			addNet("access resource "+e.GetMeta().Name, t)
		}
	}
	// The settings are checked when they exist; without them only the
	// default IPv4 pool is in use, and a clash shows on the resources.
	owner, field4, field6 := model.Entity(settings), "virtual_pool_v4", "virtual_pool_v6"
	for _, pool := range []struct {
		p     netip.Prefix
		field string
	}{{v4, field4}, {v6, field6}} {
		if !pool.p.IsValid() {
			continue
		}
		for _, n := range nets {
			if n.p.Overlaps(pool.p) {
				if settings != nil {
					add(owner, pool.field, "the virtual pool %s overlaps %s (%s); choose another pool", pool.p, n.what, n.p)
				} else {
					for _, e := range sortedByName(s.objects[model.KindAccessResource]) {
						if e.(*model.AccessResource).EffectiveReach() == model.ReachVirtual {
							add(e, "reach", "the default virtual pool %s overlaps %s (%s); set another pool in the access settings", pool.p, n.what, n.p)
							break
						}
					}
				}
				break
			}
		}
	}

	// A DNS name belongs to one resource: the resolver answers it with
	// one resource's addresses.
	named := map[string]string{}
	for _, e := range sortedByName(s.objects[model.KindAccessResource]) {
		r := e.(*model.AccessResource)
		for i, n := range r.Names {
			key := strings.ToLower(strings.TrimSuffix(n, "."))
			if other, dup := named[key]; dup && other != r.Name {
				add(r, fmt.Sprintf("names[%d]", i), "%s is already a name of resource %q", n, other)
			}
			named[key] = r.Name
		}
	}

	// An https resource is offered on proxy services that speak https, with
	// a certificate for each of its names (ADR 0036, DA4).
	for _, e := range sortedByName(s.objects[model.KindAccessResource]) {
		r := e.(*model.AccessResource)
		if r.Type != "https" {
			continue
		}
		for i, l := range r.Listeners {
			if svc, ok := s.peek(model.KindLBService, l.ID).(*model.LBService); ok && (svc.Mode != "proxy" || svc.Protocol != "https") {
				add(r, fmt.Sprintf("listeners[%d]", i), "service %q is not an https service of the proxy", svc.Name)
			}
		}
		if c, ok := s.peek(model.KindCertificate, r.Certificate.ID).(*model.Certificate); ok {
			for i, n := range r.Names {
				if !coversName(c.Domains, n) {
					add(r, fmt.Sprintf("names[%d]", i), "certificate %q does not cover %s", c.Name, n)
				}
			}
		}
	}

	// Each virtual address belongs to one resource; a resource reached by
	// a virtual address has one (the pool may be full).
	seen := map[string]string{}
	for _, e := range sortedByName(s.objects[model.KindAccessResource]) {
		r := e.(*model.AccessResource)
		for _, a := range r.VirtualAddresses {
			if other, dup := seen[a]; dup {
				add(r, "virtual_addresses", "virtual address %s is already %q's", a, other)
			}
			seen[a] = r.Name
		}
		if r.EffectiveReach() == model.ReachVirtual && len(r.VirtualAddresses) == 0 {
			add(r, "reach", "the virtual pool %s has no free address left; make it larger in the access settings", v4)
		}
	}
}

// coversName reports whether a certificate's domains cover a host name; a
// wildcard covers one label.
func coversName(domains []string, name string) bool {
	name = strings.ToLower(strings.TrimSuffix(name, "."))
	for _, d := range domains {
		d = strings.ToLower(strings.TrimSuffix(d, "."))
		if d == name {
			return true
		}
		if rest, ok := strings.CutPrefix(d, "*."); ok {
			if head, tail, found := strings.Cut(name, "."); found && head != "" && tail == rest {
				return true
			}
		}
	}
	return false
}
