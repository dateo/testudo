package lanid

import (
	"net/netip"
	"strings"

	"github.com/noahzmr/testudo/internal/confstore"
	"github.com/noahzmr/testudo/internal/model"
)

// SourceWireGuard marks entries of the model's WireGuard peers.
const SourceWireGuard = "wireguard"

// PeerEntries are the model's WireGuard peers that name their user: each
// host address the peer may use is that user's.
func PeerEntries(st *confstore.State) []Entry {
	if st == nil {
		return nil
	}
	var out []Entry
	for _, o := range st.List(model.KindWGPeer) {
		p := o.(*model.WGPeer)
		if p.User.IsZero() || !p.Enabled {
			continue
		}
		u, ok := st.Get(model.KindUser, p.User.ID)
		if !ok {
			continue
		}
		for _, c := range p.AllowedIPs {
			pre, err := netip.ParsePrefix(c)
			if err != nil || !pre.IsSingleIP() {
				continue // a network behind a site's peer is nobody's
			}
			out = append(out, Entry{Address: pre.Addr().String(), User: u.(*model.User).Username, Source: SourceWireGuard, NAS: p.Name})
		}
	}
	return out
}

// GroupPrefix marks an identity alias entry that names a group of the
// model; any other entry is a user name.
const GroupPrefix = "group:"

// Elements returns, per identity alias of the model, the addresses its
// users are behind now. A user is in a group of the model when the
// directory reported the group's claim value for them, or when a user
// object of that name lists the group.
func Elements(st *confstore.State, entries []Entry) map[string][]string {
	if st == nil {
		return nil
	}
	var aliases []*model.Alias
	for _, o := range st.List(model.KindAlias) {
		if a := o.(*model.Alias); a.Type == "identity" {
			aliases = append(aliases, a)
		}
	}
	if len(aliases) == 0 {
		return nil
	}
	groupByName := map[string]*model.Group{}
	for _, o := range st.List(model.KindGroup) {
		g := o.(*model.Group)
		groupByName[strings.ToLower(g.Name)] = g
	}
	// The groups each user object lists, by normalized name.
	listed := map[string]map[string]bool{}
	for _, o := range st.List(model.KindUser) {
		u := o.(*model.User)
		n := Normalize(u.Username)
		if listed[n] == nil {
			listed[n] = map[string]bool{}
		}
		for _, g := range u.Groups {
			listed[n][g.ID] = true
		}
	}
	out := map[string][]string{}
	for _, a := range aliases {
		users := map[string]bool{}
		var groups []*model.Group
		for _, e := range a.Entries {
			if name, ok := strings.CutPrefix(e, GroupPrefix); ok {
				if g := groupByName[strings.ToLower(name)]; g != nil {
					groups = append(groups, g)
				}
				continue
			}
			users[Normalize(e)] = true
		}
		for _, e := range entries {
			u := Normalize(e.User)
			if users[u] || inAny(groups, e.Groups, listed[u]) {
				out[a.ID] = append(out[a.ID], e.Address)
			}
		}
	}
	return out
}

func inAny(groups []*model.Group, reported []string, listed map[string]bool) bool {
	for _, g := range groups {
		if listed[g.ID] {
			return true
		}
		if g.Claim == "" {
			continue
		}
		for _, r := range reported {
			if strings.EqualFold(r, g.Claim) {
				return true
			}
		}
	}
	return false
}
