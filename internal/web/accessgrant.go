package web

import (
	"slices"
	"strings"
	"time"

	"github.com/dateo/testudo/internal/confstore"
	"github.com/dateo/testudo/internal/model"
)

// https resources of the access layer (docs/decisions/0036-access-by-name.md,
// DA4). The proxy asks about every request to one of them; a person gets
// through with an access grant for the resource that has not ended, or a
// policy for the resource that needs neither an approval nor a second
// factor and names them, one of their groups or everyone. When a grant
// ends the next request is refused; connections that are open run out by
// the proxy's idle timeout.

// httpsResourceFor is the https resource with the id that answers the
// host, or nil.
func httpsResourceFor(st *confstore.State, id, host string) *model.AccessResource {
	e, ok := st.Get(model.KindAccessResource, id)
	if !ok {
		return nil
	}
	res := e.(*model.AccessResource)
	if res.Type != "https" {
		return nil
	}
	for _, n := range res.Names {
		if strings.EqualFold(strings.TrimSuffix(n, "."), host) {
			return res
		}
	}
	return nil
}

// httpsResourceHost reports whether an https resource answers the host.
func httpsResourceHost(st *confstore.State, host string) bool {
	for _, e := range st.List(model.KindAccessResource) {
		if res := e.(*model.AccessResource); res.Type == "https" && httpsResourceFor(st, res.ID, host) != nil {
			return true
		}
	}
	return false
}

// accessUnder is the grant or policy that lets the session's person use
// the resource now, or "".
func accessUnder(st *confstore.State, rec *sessionRecord, res *model.AccessResource, now time.Time) string {
	var user *model.User
	for _, e := range st.List(model.KindUser) {
		u := e.(*model.User)
		if u.Username == rec.user && u.Source == rec.principal.Source && !u.Disabled {
			user = u
			break
		}
	}
	if user == nil {
		return ""
	}
	grants := st.List(model.KindAccessGrant)
	slices.SortFunc(grants, func(a, b model.Entity) int { return strings.Compare(a.GetMeta().ID, b.GetMeta().ID) })
	// A grant that waits for another one (ADR 0045) lets nobody in.
	policies := accessPolicies(st)
	inForce := model.GrantsInForce(accessGrants(grants), policies)
	for _, e := range grants {
		g := e.(*model.AccessGrant)
		if g.Resource.ID == res.ID && g.User.ID == user.ID && g.Ends != nil && now.Before(*g.Ends) && inForce[g.ID] && proxyGateOpen(st, g.Policy.ID, now) {
			return g.ID
		}
	}
	if standingPausedBy(st)[user.ID] != nil {
		return "" // a grant that pauses standing access is in force (ADR 0045)
	}
	for _, e := range st.List(model.KindAccessPolicy) {
		p := e.(*model.AccessPolicy)
		// The proxy has no packet filter rule behind it: it judges the
		// time step itself, and a device step it cannot judge at all (a
		// browser session reports no posture), so it lets nobody in.
		if p.Resource.ID != res.ID || p.DeviceStep() != nil || !p.StandingAt(user.Source, now, model.CalendarsOf(st)) {
			continue
		}
		if p.Names(user.ID, func(g string) bool { return slices.Contains(rec.principal.Groups, g) }) {
			return p.ID
		}
	}
	return ""
}

// proxyGateOpen says whether a grant's policy lets it be used through the
// proxy now (ADR 0043): not under a device step, which a browser session
// cannot pass, nor outside a time step's window. A break-glass grant has
// no policy and no such steps.
func proxyGateOpen(st *confstore.State, policyID string, now time.Time) bool {
	obj, ok := st.Get(model.KindAccessPolicy, policyID)
	if !ok {
		return true
	}
	p := obj.(*model.AccessPolicy)
	open, _ := p.OpenAt(now, model.CalendarsOf(st))
	return p.DeviceStep() == nil && open
}

// accessGrants are the grants of a list of the model.
// accessPolicies are the model's access policies.
func accessPolicies(st *confstore.State) []*model.AccessPolicy {
	list := st.List(model.KindAccessPolicy)
	out := make([]*model.AccessPolicy, 0, len(list))
	for _, e := range list {
		out = append(out, e.(*model.AccessPolicy))
	}
	return out
}

// standingPausedBy are the users whose grant in force pauses their
// standing access (ADR 0045), mapped to that grant.
func standingPausedBy(st *confstore.State) map[string]*model.AccessGrant {
	return model.StandingPausedBy(accessGrants(st.List(model.KindAccessGrant)), accessPolicies(st), func(id string) *model.AccessResource {
		if obj, ok := st.Get(model.KindAccessResource, id); ok {
			return obj.(*model.AccessResource)
		}
		return nil
	})
}

func accessGrants(list []model.Entity) []*model.AccessGrant {
	out := make([]*model.AccessGrant, 0, len(list))
	for _, e := range list {
		out = append(out, e.(*model.AccessGrant))
	}
	return out
}
