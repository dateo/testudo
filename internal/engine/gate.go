package engine

import (
	"context"
	"log"
	"reflect"
	"slices"
	"time"

	"github.com/dateo/testudo/internal/confstore"
	"github.com/dateo/testudo/internal/fwrender"
	"github.com/dateo/testudo/internal/model"
	"github.com/dateo/testudo/internal/posture"
)

// lister is the part of a state the gate sets read.
type lister interface {
	List(model.Kind) []model.Entity
}

// gateElements fills the gate set of every policy with run-time steps
// (ADR 0043). Outside a time step's window the set is empty, so its rules
// let nobody through. Inside it, or without a time step: with a device
// step, the addresses of the enabled WireGuard peers whose phone is
// paired, enabled and reported a posture that meets the step at now;
// without one, anyone (the rules still list their sources).
func (e *Engine) gateElements(st gateState, now time.Time, out map[string][]string) {
	var pols []*model.AccessPolicy
	for _, en := range st.List(model.KindAccessPolicy) {
		if p := en.(*model.AccessPolicy); p.DeviceStep() != nil || p.TimeStep() != nil {
			pols = append(pols, p)
		}
	}
	if len(pols) == 0 {
		return
	}
	reports := map[string]model.DevicePosture{}
	for _, en := range st.List(model.KindMobileDevice) {
		d := en.(*model.MobileDevice)
		if d.Disabled {
			continue
		}
		if p, ok := posture.Read(e.conf.secrets, d.ID); ok {
			reports[d.ID] = p
		}
	}
	for _, pol := range pols {
		addrs := []string{}
		step := pol.DeviceStep()
		switch open, _ := pol.OpenAt(now, model.CalendarsOf(st)); {
		case !open:
		case step == nil:
			addrs = append(addrs, fwrender.GateAnyone...)
		default:
			for _, en := range st.List(model.KindWGPeer) {
				p := en.(*model.WGPeer)
				rep, ok := reports[p.Device.ID]
				if !p.Enabled || !ok {
					continue
				}
				if meets, _ := step.Meets(rep, now); meets {
					addrs = append(addrs, p.AllowedIPs...)
				}
			}
		}
		out[fwrender.GateKey(pol.ID)] = addrs
	}
}

// gateWatch is what the grant loop last saw of the gate sets.
type gateWatch struct {
	sets map[string][]string
	// paused are the grants whose policy's run-time steps do not let
	// their user through now.
	paused map[string]bool
}

// gateState is the part of a state the gate watch reads.
type gateState interface {
	lister
	Get(model.Kind, string) (model.Entity, bool)
}

// gateChange is what a tick of the gate watch found.
type gateChange struct {
	// reload: a gate set changed and goes into the packet filter.
	reload bool
	// cut are, per resource, the addresses of phones that left the gate
	// set of a policy for it: their connections to it end.
	cut map[string][]string
	// closed are the policies whose window closed: the connections of all
	// their people to the resource end.
	closed []*model.AccessPolicy
	// events are grants that paused or resumed.
	events []gateEvent
}

type gateEvent struct {
	grant  *model.AccessGrant
	paused bool
	why    string
}

// judgeGates judges the run-time steps again while access lasts (ADR
// 0043): which gate sets changed, which phones left one, which windows
// closed, and which grants now cannot be used by their user (paused) or
// can again (resumed). A grant seen for the first time counts only when
// paused.
func (e *Engine) judgeGates(st gateState, w *gateWatch, now time.Time) gateChange {
	var ch gateChange
	cur := map[string][]string{}
	e.gateElements(st, now, cur)
	if (w.sets != nil || len(cur) > 0) && !reflect.DeepEqual(cur, w.sets) {
		ch.reload = true
		for _, en := range st.List(model.KindAccessPolicy) {
			p := en.(*model.AccessPolicy)
			gone := missing(w.sets[fwrender.GateKey(p.ID)], cur[fwrender.GateKey(p.ID)])
			if slices.Contains(gone, fwrender.GateAnyone[0]) {
				ch.closed = append(ch.closed, p)
				continue
			}
			if len(gone) > 0 {
				if ch.cut == nil {
					ch.cut = map[string][]string{}
				}
				ch.cut[p.Resource.ID] = append(ch.cut[p.Resource.ID], gone...)
			}
		}
	}
	w.sets = cur

	paused := map[string]bool{}
	for _, en := range st.List(model.KindAccessGrant) {
		g := en.(*model.AccessGrant)
		obj, found := st.Get(model.KindAccessPolicy, g.Policy.ID)
		if !found {
			continue
		}
		pol := obj.(*model.AccessPolicy)
		step := pol.DeviceStep()
		if step == nil && pol.TimeStep() == nil {
			continue
		}
		ok, why := pol.OpenAt(now, model.CalendarsOf(st))
		if ok && step != nil {
			ok, why = false, "no paired device has reported its posture"
			for _, rep := range posture.OfUser(e.conf.secrets, st, g.User.ID) {
				if ok, why = step.Meets(rep, now); ok {
					break
				}
			}
		}
		paused[g.ID] = !ok
		if was, seen := w.paused[g.ID]; (seen && was == ok) || (!seen && !ok) {
			ch.events = append(ch.events, gateEvent{grant: g, paused: !ok, why: why})
		}
	}
	w.paused = paused
	return ch
}

// watchGates applies a tick of the gate watch: it reloads the packet
// filter, cuts the connections of phones that fell below a device step
// and of the people of a window that closed, and logs grants that paused
// or resumed.
func (e *Engine) watchGates(ctx context.Context, st *confstore.State, cat accessCatalog, w *gateWatch, now time.Time) {
	ch := e.judgeGates(st, w, now)
	if ch.reload {
		e.refreshRuntime(st, "access gates")
	}
	for resID, gone := range ch.cut {
		if res, ok := cat.Resource(resID); ok {
			if n := e.killGrantFlows(gone, res.Targets()); n > 0 {
				log.Printf("access: %d device(s) fell below a device step for %s; %d connection(s) cut", len(gone), res.Name, n)
			}
		}
	}
	for _, p := range ch.closed {
		res, ok := cat.Resource(p.Resource.ID)
		if !ok {
			continue
		}
		if n := e.killGrantFlows(policySources(st, cat, p), res.Targets()); n > 0 {
			log.Printf("access: the window of %s closed; %d connection(s) cut", p.Name, n)
		}
	}
	// Every member judges the same state and cuts its own connections;
	// only the leader writes the access log, so a pause is one event (and
	// one push to the phone), not one per member.
	if e.LeadsCluster() {
		for _, ev := range ch.events {
			e.recordPause(ctx, ev.grant, ev.paused, ev.why)
		}
	}
}

// policySources are the addresses the people a policy names use it from
// now: their peers, or for a policy used from zones the devices tied to
// them.
func policySources(st *confstore.State, cat accessCatalog, p *model.AccessPolicy) []string {
	var out []string
	for _, en := range st.List(model.KindUser) {
		u := en.(*model.User)
		groups := map[string]bool{}
		for _, g := range u.Groups {
			groups[g.ID] = true
		}
		if u.Disabled || !p.Names(u.ID, func(g string) bool { return groups[g] }) {
			continue
		}
		ips, _ := cat.PeerIPs(u.Username, p.ID)
		out = append(out, ips...)
	}
	return out
}

func (e *Engine) recordPause(ctx context.Context, g *model.AccessGrant, paused bool, why string) {
	id := g.Request
	if id == "" {
		id = g.ID
	}
	if paused {
		log.Printf("access: grant %s paused: %s", g.ID, why)
	} else {
		log.Printf("access: grant %s resumed", g.ID)
	}
	if e.pam != nil {
		e.pam.RecordPause(ctx, id, paused, why)
	}
}

// missing are the entries of was that now lacks.
func missing(was, now []string) []string {
	have := map[string]bool{}
	for _, a := range now {
		have[a] = true
	}
	var out []string
	for _, a := range was {
		if !have[a] {
			out = append(out, a)
		}
	}
	return out
}
