package wgrender

import (
	"net/netip"
	"slices"
	"sort"

	"github.com/dateo/testudo/internal/confstore"
	"github.com/dateo/testudo/internal/identity"
	"github.com/dateo/testudo/internal/model"
)

// What a user may reach without asking, for the app's list of standing
// access (#146, ADR 0043), and the addresses a client reaches a resource
// at.

// StandingPolicies are the policies that give the user standing access:
// they name the user, a group of theirs (or of extraGroups, such as the
// groups of a peer), or everyone, and leave nothing to ask for the user's
// identity source. Ordered by name.
func StandingPolicies(st *confstore.State, u *model.User, extraGroups []string) []*model.AccessPolicy {
	if u == nil || u.Disabled {
		return nil
	}
	groups := map[string]bool{}
	for _, g := range identity.UserGroups(st, u) {
		groups[g] = true
	}
	for _, g := range identity.ExpandGroups(st, extraGroups) {
		groups[g] = true
	}
	var out []*model.AccessPolicy
	for _, e := range st.List(model.KindAccessPolicy) {
		p := e.(*model.AccessPolicy)
		if _, ok := st.Get(model.KindAccessResource, p.Resource.ID); !ok {
			continue
		}
		if p.StandingFor(u.Source) && p.Names(u.ID, func(g string) bool { return groups[g] }) {
			out = append(out, p)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// StandingPausedBy is the user's grant in force that pauses their
// standing access (ADR 0045), or nil.
func StandingPausedBy(st *confstore.State, userID string) *model.AccessGrant {
	return model.StandingPausedBy(grants(st), policies(st), func(id string) *model.AccessResource {
		if e, ok := st.Get(model.KindAccessResource, id); ok {
			return e.(*model.AccessResource)
		}
		return nil
	})[userID]
}

// ResourceRoutes are the addresses a client sends a resource's traffic to:
// its virtual addresses when it is reached by one, otherwise its target
// and more targets (hosts, host groups and aliases by their static
// content). An https resource is reached through the proxy and a
// resource that follows lookups at addresses nobody knows in advance:
// neither has routes.
func ResourceRoutes(st *confstore.State, res *model.AccessResource) []string {
	var addrs []string
	switch res.EffectiveReach() {
	case model.ReachProxy:
		return nil
	case model.ReachVirtual:
		addrs = res.VirtualAddresses
	default:
		if res.FollowLookups {
			return nil
		}
		addrs = append(addrs, res.Target)
		seen := map[string]bool{}
		var walk func(id string)
		walk = func(id string) {
			if seen[id] {
				return
			}
			seen[id] = true
			if e, ok := st.Get(model.KindHost, id); ok {
				addrs = append(addrs, e.(*model.Host).Addresses...)
			}
			if e, ok := st.Get(model.KindHostGroup, id); ok {
				for _, m := range e.(*model.HostGroup).Members {
					walk(m.ID)
				}
			}
			if e, ok := st.Get(model.KindAlias, id); ok {
				a := e.(*model.Alias)
				if a.Type == "host" || a.Type == "network" {
					addrs = append(addrs, a.Entries...)
				}
				for _, m := range a.Members {
					walk(m.ID)
				}
			}
		}
		for _, id := range res.TargetRefs() {
			walk(id)
		}
		addrs = append(addrs, res.TargetNets()...)
	}
	return prefixes(addrs)
}

// prefixes are the addresses and networks among addrs in CIDR form,
// sorted, without repeats.
func prefixes(addrs []string) []string {
	var out []string
	for _, a := range addrs {
		if p, err := netip.ParsePrefix(a); err == nil {
			out = append(out, p.Masked().String())
		} else if ad, err := netip.ParseAddr(a); err == nil {
			out = append(out, netip.PrefixFrom(ad, ad.BitLen()).String())
		}
	}
	sort.Strings(out)
	return slices.Compact(out)
}

func grants(st *confstore.State) []*model.AccessGrant {
	var out []*model.AccessGrant
	for _, e := range st.List(model.KindAccessGrant) {
		out = append(out, e.(*model.AccessGrant))
	}
	return out
}

func policies(st *confstore.State) []*model.AccessPolicy {
	var out []*model.AccessPolicy
	for _, e := range st.List(model.KindAccessPolicy) {
		out = append(out, e.(*model.AccessPolicy))
	}
	return out
}
