package confstore

import (
	"fmt"
	"net/netip"
	"reflect"
	"sort"
	"strings"

	"github.com/noahzmr/testudo/internal/model"
)

// How an object relates to another one.
const (
	// Direct: a reference field; it blocks deleting its target.
	Direct = "direct"
	// Generated: made with the other object (made_with).
	Generated = "generated"
	// Derived: computed from addresses; it warns on change, never blocks.
	Derived = "derived"
)

// Reference is one relation of an object, seen from it.
type Reference struct {
	Use
	// How: Direct, Generated or Derived.
	How string `json:"how"`
	// Via says what a derived relation comes from ("10.1.0.20 in
	// 10.1.0.0/24").
	Via string `json:"via,omitempty"`
	// Depth is how many steps away the object is (1: next to it); From is
	// the object it was reached through.
	Depth int    `json:"depth"`
	From  string `json:"from,omitempty"`
}

// reverse is the index of direct references by target id, built once per
// state (a state does not change once made).
func (s *State) reverse() map[string][]Use {
	if p := s.rev.Load(); p != nil {
		return *p
	}
	idx := map[string][]Use{}
	for _, info := range model.Kinds() {
		for _, e := range s.objects[info.Kind] {
			m := e.GetMeta()
			for _, r := range model.Refs(e) {
				idx[r.ID] = append(idx[r.ID], Use{Kind: e.Kind(), ID: m.ID, Name: m.Name, Field: r.Field, Role: r.Role})
			}
		}
	}
	for _, list := range idx {
		sort.Slice(list, func(i, j int) bool {
			return string(list[i].Kind)+list[i].Name+list[i].Field < string(list[j].Kind)+list[j].Name+list[j].Field
		})
	}
	s.rev.Store(&idx)
	return idx
}

// References lists what an object uses ("uses") or what uses it
// ("used_by"), up to depth steps away (1 to 3): direct references, objects
// made with it, and relations derived from addresses (what lies in an
// interface's or a zone's networks).
func (s *State) References(kind model.Kind, id, direction string, depth int) ([]Reference, error) {
	if s.peek(kind, id) == nil {
		return nil, fmt.Errorf("%s %s does not exist", kind, id)
	}
	if depth < 1 {
		depth = 1
	}
	if depth > 3 {
		depth = 3
	}
	seen := map[string]bool{id: true}
	var out []Reference
	frontier := []model.Entity{s.peek(kind, id)}
	for d := 1; d <= depth && len(frontier) > 0; d++ {
		var next []model.Entity
		for _, e := range frontier {
			for _, r := range s.neighbours(e, direction) {
				if seen[r.ID+"|"+r.Field] {
					continue
				}
				seen[r.ID+"|"+r.Field] = true
				r.Depth, r.From = d, e.GetMeta().ID
				out = append(out, r)
				if !seen[r.ID] {
					seen[r.ID] = true
					if o := s.peek(r.Kind, r.ID); o != nil {
						next = append(next, o)
					}
				}
			}
		}
		frontier = next
	}
	return out, nil
}

// neighbours are the relations one step from e.
func (s *State) neighbours(e model.Entity, direction string) []Reference {
	m := e.GetMeta()
	var out []Reference
	name := func(k model.Kind, id string) string {
		if o := s.peek(k, id); o != nil {
			return o.GetMeta().Name
		}
		return ""
	}
	if direction == "uses" {
		for _, r := range model.Refs(e) {
			out = append(out, Reference{Use: Use{Kind: r.Target, ID: r.ID, Name: name(r.Target, r.ID), Field: r.Field, Role: r.Role}, How: Direct})
		}
		if w := m.MadeWith; w != nil {
			out = append(out, Reference{Use: Use{Kind: w.Kind, ID: w.ID, Name: name(w.Kind, w.ID), Field: "made_with"}, How: Generated})
		}
		// The interfaces and zones its addresses lie in.
		for _, a := range addressesOf(e) {
			for _, n := range s.networks() {
				if n.ID != m.ID && n.prefix.Contains(a.addr) {
					out = append(out, Reference{Use: Use{Kind: n.Kind, ID: n.ID, Name: n.Name, Field: a.field}, How: Derived,
						Via: fmt.Sprintf("%s in %s", a.addr, n.prefix)})
				}
			}
		}
		return out
	}
	for _, u := range s.reverse()[m.ID] {
		out = append(out, Reference{Use: u, How: Direct})
	}
	for _, info := range model.Kinds() {
		for _, o := range s.objects[info.Kind] {
			if w := o.GetMeta().MadeWith; w != nil && w.ID == m.ID {
				out = append(out, Reference{Use: Use{Kind: o.Kind(), ID: o.GetMeta().ID, Name: o.GetMeta().Name, Field: "made_with"}, How: Generated})
			}
		}
	}
	// What lies in its networks, when it has any.
	var mine []network
	for _, n := range s.networks() {
		if n.ID == m.ID {
			mine = append(mine, n)
		}
	}
	if len(mine) > 0 {
		for _, info := range model.Kinds() {
			for _, o := range s.objects[info.Kind] {
				if o.GetMeta().ID == m.ID || (o.Kind() == model.KindInterface && e.Kind() == model.KindZone) {
					continue
				}
				for _, a := range addressesOf(o) {
					for _, n := range mine {
						if n.prefix.Contains(a.addr) {
							out = append(out, Reference{Use: Use{Kind: o.Kind(), ID: o.GetMeta().ID, Name: o.GetMeta().Name, Field: a.field},
								How: Derived, Via: fmt.Sprintf("%s in %s", a.addr, n.prefix)})
							break
						}
					}
				}
			}
		}
	}
	return out
}

// network is a subnet an interface has, or a zone has through its
// interfaces.
type network struct {
	Kind     model.Kind
	ID, Name string
	prefix   netip.Prefix
}

func (s *State) networks() []network {
	var out []network
	for _, e := range s.objects[model.KindInterface] {
		i := e.(*model.Interface)
		for _, a := range i.Addresses {
			p, err := netip.ParsePrefix(a)
			if err != nil || p.Bits() == p.Addr().BitLen() {
				continue
			}
			out = append(out, network{Kind: model.KindInterface, ID: i.ID, Name: i.Name, prefix: p.Masked()})
			if z := i.Zone.ID; z != "" {
				out = append(out, network{Kind: model.KindZone, ID: z, Name: s.peekName(model.KindZone, z), prefix: p.Masked()})
			}
		}
	}
	return out
}

func (s *State) peekName(k model.Kind, id string) string {
	if o := s.peek(k, id); o != nil {
		return o.GetMeta().Name
	}
	return ""
}

type address struct {
	field string
	addr  netip.Addr
}

// addressesOf finds the addresses an object names: every string of a
// field validated as an address or a network (a network counts by its
// first address).
func addressesOf(e model.Entity) []address {
	var out []address
	var walk func(v reflect.Value, path string, isAddr bool)
	walk = func(v reflect.Value, path string, isAddr bool) {
		switch v.Kind() {
		case reflect.Pointer:
			if !v.IsNil() {
				walk(v.Elem(), path, isAddr)
			}
		case reflect.Slice:
			for i := 0; i < v.Len(); i++ {
				walk(v.Index(i), fmt.Sprintf("%s[%d]", path, i), isAddr)
			}
		case reflect.String:
			// A field validated as an address may hold a range or a port
			// too; any other counts when it is exactly an address or a
			// network (a DNS record's value).
			if isAddr {
				if a, ok := parseAddr(v.String()); ok {
					out = append(out, address{field: path, addr: a})
				}
			} else if a, ok := strictAddr(v.String()); ok {
				out = append(out, address{field: path, addr: a})
			}
		case reflect.Struct:
			t := v.Type()
			if t == reflect.TypeOf(model.Meta{}) {
				return
			}
			for i := 0; i < t.NumField(); i++ {
				f := t.Field(i)
				if !f.IsExported() {
					continue
				}
				p := path
				if !f.Anonymous {
					jn, _, _ := strings.Cut(f.Tag.Get("json"), ",")
					if p != "" {
						p += "."
					}
					p += jn
				}
				walk(v.Field(i), p, addrRule(f.Tag.Get("validate")))
			}
		}
	}
	walk(reflect.ValueOf(e).Elem(), "", false)
	return out
}

func addrRule(validate string) bool {
	for _, r := range []string{"cidr", "ip", "hostorip", "iprange", "hostport"} {
		for _, part := range strings.Split(validate, ",") {
			if part == r || strings.HasPrefix(part, r+"_") || strings.HasSuffix(part, "_"+r) {
				return true
			}
		}
	}
	return false
}

func parseAddr(s string) (netip.Addr, bool) {
	s = strings.TrimSpace(s)
	if p, err := netip.ParsePrefix(s); err == nil {
		return p.Addr().Unmap(), true
	}
	if a, err := netip.ParseAddr(s); err == nil {
		return a.Unmap(), true
	}
	if ap, err := netip.ParseAddrPort(s); err == nil {
		return ap.Addr().Unmap(), true
	}
	if lo, _, ok := strings.Cut(s, "-"); ok {
		if a, err := netip.ParseAddr(strings.TrimSpace(lo)); err == nil {
			return a.Unmap(), true
		}
	}
	return netip.Addr{}, false
}

func strictAddr(s string) (netip.Addr, bool) {
	if p, err := netip.ParsePrefix(s); err == nil {
		return p.Addr().Unmap(), true
	}
	if a, err := netip.ParseAddr(s); err == nil {
		return a.Unmap(), true
	}
	return netip.Addr{}, false
}
