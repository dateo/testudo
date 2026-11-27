package lanid

import (
	"net/netip"
	"sort"
	"time"

	"github.com/noahzmr/testudo/internal/confstore"
	"github.com/noahzmr/testudo/internal/identity"
	"github.com/noahzmr/testudo/internal/model"
)

// Who is at which address (ADR I1 in docs/development/design-system/identity): the bindings
// of every source, with how sure each is. A WireGuard peer bound to a user
// is exact (its tunnel address is that user's while the peer is
// configured); a captive portal or RADIUS session holds for the session;
// a directory sign-in event is a hint. The higher confidence wins an
// address; the newer of two equal claims wins (an address DHCP handed on),
// and a claim that loses to another user is a conflict.

// Confidence of a binding.
const (
	ConfidenceHint    = "hint"
	ConfidenceSession = "session"
	ConfidenceExact   = "exact"
)

// SourceDirectory marks a directory sign-in event (a later integration).
const SourceDirectory = "directory"

func rank(c string) int {
	return map[string]int{ConfidenceHint: 1, ConfidenceSession: 2, ConfidenceExact: 3}[c]
}

// ConfidenceOf is how sure a source is.
func ConfidenceOf(source string) string {
	switch source {
	case SourceWireGuard:
		return ConfidenceExact
	case SourceDirectory:
		return ConfidenceHint
	}
	return ConfidenceSession
}

// Binding is one address and who is there.
type Binding struct {
	Address string `json:"address"`
	// User is the name as the source reported it; UserID the model's user
	// it is, when there is one.
	User   string `json:"user"`
	UserID string `json:"user_id,omitempty"`
	Remote bool   `json:"remote,omitempty"`
	// Disabled: the model's user is disabled and matches nothing.
	Disabled bool `json:"disabled,omitempty"`
	// Groups are the model's groups the user is in (theirs, mapped,
	// reported with the session, the device's own, and the groups those
	// are in), by ID; GroupNames the same by name.
	Groups     []string  `json:"groups,omitempty"`
	GroupNames []string  `json:"group_names,omitempty"`
	Device     string    `json:"device,omitempty"`    // the peer's name, the reporter
	DeviceID   string    `json:"device_id,omitempty"` // the WireGuard peer
	Source     string    `json:"source"`              // wireguard, radius, portal, directory
	Confidence string    `json:"confidence"`
	Since      time.Time `json:"since,omitzero"`
	Until      time.Time `json:"until,omitzero"` // zero: while the peer is configured, or not stated
	Via        string    `json:"via,omitempty"`  // the HA partner that reported it
}

// Conflict is an address two users were claimed for.
type Conflict struct {
	Address string  `json:"address"`
	Kept    Binding `json:"kept"`
	Lost    Binding `json:"lost"`
}

// PeerRef names a WireGuard peer.
type PeerRef struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// View is every binding now, the conflicts, and the peers no user is
// bound to (which never match a user rule).
type View struct {
	Bindings     []Binding  `json:"bindings"`
	Conflicts    []Conflict `json:"conflicts"`
	UnboundPeers []PeerRef  `json:"unbound_peers"`
}

// Build makes the view from the model (the WireGuard peers, users and
// groups) and the entries the sources reported.
func Build(st *confstore.State, entries []Entry) View {
	v := View{Bindings: []Binding{}, Conflicts: []Conflict{}, UnboundPeers: []PeerRef{}}
	if st == nil {
		return v
	}
	users := map[string]*model.User{} // normalized name -> user
	for _, o := range st.List(model.KindUser) {
		u := o.(*model.User)
		users[Normalize(u.Username)] = u
	}
	groupName := map[string]string{}
	var groups []*model.Group
	for _, o := range st.List(model.KindGroup) {
		g := o.(*model.Group)
		groupName[g.ID] = g.Name
		groups = append(groups, g)
	}
	resolve := func(b *Binding, reported []string, extra []string) {
		var ids []string
		if u := users[Normalize(b.User)]; u != nil {
			b.UserID, b.Remote = u.ID, u.Remote
			if u.Disabled {
				b.Disabled = true // a disabled user matches nothing
				return
			}
			for _, g := range u.Groups {
				ids = append(ids, g.ID)
			}
			for _, g := range u.MappedGroups {
				ids = append(ids, g.ID)
			}
		}
		for _, r := range reported {
			for _, g := range groups {
				if g.Maps("", r) || g.Name == r {
					ids = append(ids, g.ID)
				}
			}
		}
		b.Groups = identity.ExpandGroups(st, append(ids, extra...))
		for _, id := range b.Groups {
			b.GroupNames = append(b.GroupNames, groupName[id])
		}
	}
	cands := map[netip.Addr][]Binding{}
	// The model's peers: exact.
	for _, o := range st.List(model.KindWGPeer) {
		p := o.(*model.WGPeer)
		if !p.Enabled {
			continue
		}
		if p.User.IsZero() {
			v.UnboundPeers = append(v.UnboundPeers, PeerRef{ID: p.ID, Name: p.Name})
			continue
		}
		uo, ok := st.Get(model.KindUser, p.User.ID)
		if !ok {
			continue
		}
		u := uo.(*model.User)
		var extra []string
		for _, g := range p.Groups {
			extra = append(extra, g.ID)
		}
		for _, c := range p.AllowedIPs {
			pre, err := netip.ParsePrefix(c)
			if err != nil || !pre.IsSingleIP() {
				continue // a network behind a site's peer is nobody's
			}
			b := Binding{Address: pre.Addr().Unmap().String(), User: u.Username, Device: p.Name, DeviceID: p.ID,
				Source: SourceWireGuard, Confidence: ConfidenceExact, Since: p.UpdatedAt}
			resolve(&b, nil, extra)
			cands[pre.Addr().Unmap()] = append(cands[pre.Addr().Unmap()], b)
		}
	}
	// What the sources reported (RADIUS, portals, the HA partner).
	for _, e := range entries {
		if e.Source == SourceWireGuard {
			continue // the model's peers above are the truth
		}
		a, err := netip.ParseAddr(e.Address)
		if err != nil {
			continue
		}
		b := Binding{Address: a.Unmap().String(), User: e.User, Device: e.NAS, Source: e.Source, Confidence: ConfidenceOf(e.Source),
			Since: e.Since, Until: e.Expires, Via: e.Via}
		if b.Since.IsZero() {
			b.Since = e.Updated
		}
		resolve(&b, e.Groups, nil)
		cands[a.Unmap()] = append(cands[a.Unmap()], b)
	}
	addrs := make([]netip.Addr, 0, len(cands))
	for a := range cands {
		addrs = append(addrs, a)
	}
	sort.Slice(addrs, func(i, j int) bool { return addrs[i].Less(addrs[j]) })
	for _, a := range addrs {
		cs := cands[a]
		sort.SliceStable(cs, func(i, j int) bool {
			if rank(cs[i].Confidence) != rank(cs[j].Confidence) {
				return rank(cs[i].Confidence) > rank(cs[j].Confidence)
			}
			return cs[i].Since.After(cs[j].Since)
		})
		win := cs[0]
		v.Bindings = append(v.Bindings, win)
		for _, other := range cs[1:] {
			if Normalize(other.User) != Normalize(win.User) {
				v.Conflicts = append(v.Conflicts, Conflict{Address: win.Address, Kept: win, Lost: other})
			}
		}
	}
	sort.Slice(v.UnboundPeers, func(i, j int) bool { return v.UnboundPeers[i].Name < v.UnboundPeers[j].Name })
	return v
}

// Matches reports whether a binding belongs to a rule's identities (ADR
// I3): a user, a group, a device, or anyone signed in.
func (b Binding) Matches(userIDs, groupIDs, deviceIDs map[string]bool, anyone bool) bool {
	if b.Disabled || b.User == "" {
		return false
	}
	if anyone || (b.UserID != "" && userIDs[b.UserID]) || (b.DeviceID != "" && deviceIDs[b.DeviceID]) {
		return true
	}
	for _, g := range b.Groups {
		if groupIDs[g] {
			return true
		}
	}
	return false
}

// BindingFor is the binding a user or a WireGuard peer would have (ADR I5:
// "Check a connection as this user"): the user, their groups and, for a
// peer, the device; false when id is neither.
func BindingFor(st *confstore.State, id string) (Binding, bool) {
	if st == nil {
		return Binding{}, false
	}
	user := func(u *model.User, b *Binding, extra []string) {
		b.User, b.UserID, b.Remote, b.Disabled = u.Username, u.ID, u.Remote, u.Disabled
		b.Groups = identity.ExpandGroups(st, append(identity.UserGroups(st, u), extra...))
		for _, gid := range b.Groups {
			if g, ok := st.Get(model.KindGroup, gid); ok {
				b.GroupNames = append(b.GroupNames, g.GetMeta().Name)
			} else {
				b.GroupNames = append(b.GroupNames, gid)
			}
		}
	}
	if o, ok := st.Get(model.KindUser, id); ok {
		b := Binding{Source: "as-user", Confidence: ConfidenceExact}
		user(o.(*model.User), &b, nil)
		return b, true
	}
	if o, ok := st.Get(model.KindWGPeer, id); ok {
		p := o.(*model.WGPeer)
		b := Binding{Source: SourceWireGuard, Confidence: ConfidenceExact, Device: p.Name, DeviceID: p.ID}
		if uo, ok := st.Get(model.KindUser, p.User.ID); ok && !p.User.IsZero() {
			var extra []string
			for _, g := range p.Groups {
				extra = append(extra, g.ID)
			}
			user(uo.(*model.User), &b, extra)
		}
		return b, true
	}
	return Binding{}, false
}

// Index finds the binding of an address in a view.
func (v View) Index() func(netip.Addr) (Binding, bool) {
	by := make(map[netip.Addr]Binding, len(v.Bindings))
	for _, b := range v.Bindings {
		if a, err := netip.ParseAddr(b.Address); err == nil {
			by[a] = b
		}
	}
	return func(a netip.Addr) (Binding, bool) {
		b, ok := by[a.Unmap()]
		return b, ok
	}
}
