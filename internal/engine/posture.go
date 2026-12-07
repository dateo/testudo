package engine

import (
	"context"
	"log"
	"reflect"
	"time"

	"github.com/dateo/testudo/internal/confstore"
	"github.com/dateo/testudo/internal/fwrender"
	"github.com/dateo/testudo/internal/model"
	"github.com/dateo/testudo/internal/posture"
)

// lister is the part of a state the posture sets read.
type lister interface {
	List(model.Kind) []model.Entity
}

// postureElements fills the posture set of every policy with a device step
// (ADR 0043): the addresses of the enabled WireGuard peers whose phone is
// paired, enabled, and reported a posture that meets the step at now. A
// policy whose step nobody meets gets an empty set, so its rules let
// nobody through.
func (e *Engine) postureElements(st lister, now time.Time, out map[string][]string) {
	steps := map[string]*model.AccessStep{}
	for _, en := range st.List(model.KindAccessPolicy) {
		p := en.(*model.AccessPolicy)
		if s := p.DeviceStep(); s != nil {
			steps[p.ID] = s
		}
	}
	if len(steps) == 0 {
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
	for id, s := range steps {
		addrs := []string{}
		for _, en := range st.List(model.KindWGPeer) {
			p := en.(*model.WGPeer)
			rep, ok := reports[p.Device.ID]
			if !p.Enabled || !ok {
				continue
			}
			if meets, _ := s.Meets(rep, now); meets {
				addrs = append(addrs, p.AllowedIPs...)
			}
		}
		out[fwrender.PostureKey(id)] = addrs
	}
}

// postureWatch is what the grant loop last saw of the posture sets.
type postureWatch struct {
	sets map[string][]string
	// paused are the grants none of whose user's phones meets the device
	// step of the grant's policy.
	paused map[string]bool
}

// postureState is the part of a state the posture watch reads.
type postureState interface {
	lister
	Get(model.Kind, string) (model.Entity, bool)
}

// postureChange is what a tick of the posture watch found.
type postureChange struct {
	// reload: a posture set changed and goes into the packet filter.
	reload bool
	// cut are, per resource, the addresses of phones that left the
	// posture set of a policy for it: their connections to it end.
	cut map[string][]string
	// events are grants that paused or resumed.
	events []postureEvent
}

type postureEvent struct {
	grant  *model.AccessGrant
	paused bool
	why    string
}

// judgePosture judges device steps again while access lasts (ADR 0043):
// which posture sets changed, which phones left one, and which grants
// now have no phone of their user that passes (paused) or have one again
// (resumed). A grant seen for the first time counts only when paused.
func (e *Engine) judgePosture(st postureState, w *postureWatch, now time.Time) postureChange {
	var ch postureChange
	cur := map[string][]string{}
	e.postureElements(st, now, cur)
	if (w.sets != nil || len(cur) > 0) && !reflect.DeepEqual(cur, w.sets) {
		ch.reload = true
		for _, en := range st.List(model.KindAccessPolicy) {
			p := en.(*model.AccessPolicy)
			if gone := missing(w.sets[fwrender.PostureKey(p.ID)], cur[fwrender.PostureKey(p.ID)]); len(gone) > 0 {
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
		step := obj.(*model.AccessPolicy).DeviceStep()
		if step == nil {
			continue
		}
		ok, why := false, "no paired device has reported its posture"
		for _, rep := range posture.OfUser(e.conf.secrets, st, g.User.ID) {
			if ok, why = step.Meets(rep, now); ok {
				break
			}
		}
		paused[g.ID] = !ok
		if was, seen := w.paused[g.ID]; (seen && was == ok) || (!seen && !ok) {
			ch.events = append(ch.events, postureEvent{grant: g, paused: !ok, why: why})
		}
	}
	w.paused = paused
	return ch
}

// watchPosture applies a tick of the posture watch: it reloads the
// packet filter, cuts the connections of phones that fell below a device
// step and logs grants that paused or resumed.
func (e *Engine) watchPosture(ctx context.Context, st *confstore.State, cat accessCatalog, w *postureWatch, now time.Time) {
	ch := e.judgePosture(st, w, now)
	if ch.reload {
		e.refreshRuntime(st, "posture")
	}
	for resID, gone := range ch.cut {
		if res, ok := cat.Resource(resID); ok {
			if n := e.killGrantFlows(gone, res.Targets()); n > 0 {
				log.Printf("access: %d device(s) fell below a device step for %s; %d connection(s) cut", len(gone), res.Name, n)
			}
		}
	}
	// Every member judges the same reports and cuts its own connections;
	// only the leader writes the access log, so a pause is one event (and
	// one push to the phone), not one per member.
	if e.LeadsCluster() {
		for _, ev := range ch.events {
			e.recordPosture(ctx, ev.grant, ev.paused, ev.why)
		}
	}
}

func (e *Engine) recordPosture(ctx context.Context, g *model.AccessGrant, paused bool, why string) {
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
		e.pam.RecordPosture(ctx, id, paused, why)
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
