package confstore

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sort"

	"github.com/noahzmr/testudo/internal/model"
)

// MigrateAddressAliases moves aliases of addresses and ports into the kinds
// made for them (ADR 0009), in one change by the actor system, keeping
// their IDs so every reference stays: an alias of hosts or networks without
// members becomes a host with its entries as addresses, one with members a
// host group of those members and, for its own entries, a host; an alias of
// ports becomes a service of tcp and udp on its ports (a rule of one
// protocol keeps its own), or a service group the same way. It returns how
// many aliases it moved.
func (s *Store) MigrateAddressAliases(ctx context.Context) (int, error) {
	st := s.Current()
	var aliases []*model.Alias
	for _, e := range st.objects[model.KindAlias] {
		if a := e.(*model.Alias); a.Type == "host" || a.Type == "network" || a.Type == "port" {
			aliases = append(aliases, a)
		}
	}
	if len(aliases) == 0 {
		return 0, nil
	}
	sort.Slice(aliases, func(i, j int) bool { return aliases[i].Name < aliases[j].Name })
	names := map[model.Kind]map[string]bool{}
	for _, k := range []model.Kind{model.KindHost, model.KindHostGroup, model.KindService, model.KindServiceGroup} {
		names[k] = map[string]bool{}
		for _, e := range st.objects[k] {
			names[k][e.GetMeta().Name] = true
		}
	}
	// A free name of a kind: the alias's, else with a suffix.
	name := func(k model.Kind, want string) string {
		n := want
		for i := 2; names[k][n]; i++ {
			n = fmt.Sprintf("%s-%d", want, i)
		}
		names[k][n] = true
		return n
	}
	var ops []Op
	add := func(e model.Entity) {
		ops = append(ops, Op{Type: OpCreate, Kind: e.Kind(), ID: e.GetMeta().ID, Object: mustJSON(e)})
	}
	for _, a := range aliases {
		ops = append(ops, Op{Type: OpDelete, Kind: model.KindAlias, ID: a.ID, IfMatch: a.Version})
		// Overrides of the entries become overrides of the addresses or
		// ports of the object that holds them; the rest has no meaning
		// there.
		field := map[bool]string{true: "ports", false: "addresses"}[a.Type == "port"]
		var own []model.Override
		for _, o := range a.Overrides {
			if v, ok := o.Values["entries"]; ok {
				own = append(own, model.Override{Scope: o.Scope, Values: map[string]any{field: v}})
			}
		}
		meta := func(k model.Kind, id, n string, owns bool) model.Meta {
			m := model.Meta{ID: id, Name: name(k, n), Description: a.Description, Scope: a.Scope, Labels: a.Labels}
			if owns {
				m.Overrides = own
			}
			return m
		}
		members := make([]model.ObjRef, 0, len(a.Members))
		for _, m := range a.Members {
			members = append(members, model.ObjRef{ID: m.ID})
		}
		// The alias's own entries, as one object: with its ID when it is
		// all the alias holds, else with an ID made from it.
		ownID := a.ID
		if len(members) > 0 {
			ownID = derivedID("alias-entries", a.ID)
		}
		if a.Type == "port" {
			if len(a.Entries) > 0 {
				add(&model.Service{Meta: meta(model.KindService, ownID, a.Name, true), Protocol: "tcp+udp", Ports: a.Entries})
				if len(members) > 0 {
					members = append(members, model.ObjRef{ID: ownID})
				}
			}
			if len(members) > 0 || len(a.Entries) == 0 {
				add(&model.ServiceGroup{Meta: meta(model.KindServiceGroup, a.ID, a.Name, false), Members: members})
			}
			continue
		}
		if len(a.Entries) > 0 {
			add(&model.Host{Meta: meta(model.KindHost, ownID, a.Name, true), Addresses: a.Entries})
			if len(members) > 0 {
				members = append(members, model.ObjRef{ID: ownID})
			}
		}
		if len(members) > 0 || len(a.Entries) == 0 {
			add(&model.HostGroup{Meta: meta(model.KindHostGroup, a.ID, a.Name, false), Members: members})
		}
	}
	if _, err := s.Commit(ctx, "system", "aliases of addresses and ports become hosts, services and their groups (ADR 0009)", ops); err != nil {
		return 0, err
	}
	return len(aliases), nil
}

// derivedID is a version 4 UUID made from its parts, the same every time.
func derivedID(parts ...string) string {
	h := sha256.New()
	for _, p := range parts {
		h.Write([]byte(p))
		h.Write([]byte{0})
	}
	sum := h.Sum(nil)
	sum[6] = sum[6]&0x0f | 0x40
	sum[8] = sum[8]&0x3f | 0x80
	x := hex.EncodeToString(sum[:16])
	return x[0:8] + "-" + x[8:12] + "-" + x[12:16] + "-" + x[16:20] + "-" + x[20:32]
}

// DerivedID is a version 4 UUID made from its parts, the same every time:
// for objects one object makes of another, so a second run finds them.
func DerivedID(parts ...string) string { return derivedID(parts...) }
