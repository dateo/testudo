package engine

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/netip"
	"sort"
	"time"

	"github.com/dateo/testudo/internal/confstore"
	"github.com/dateo/testudo/internal/harender"
	"github.com/dateo/testudo/internal/hastage"
	"github.com/dateo/testudo/internal/nac"
)

// Changes of authorization (R7) leave from the active node's shared
// address; a standby node does not send them.

// ErrNACStandby: this node is the standby of its pair.
var ErrNACStandby = errors.New("this node is the standby of its pair: the active node sends changes of authorization")

// nacSource is the address changes leave from: the pair's shared address
// (IPv4 first) on the active node, the system's choice outside a pair.
func (e *Engine) nacSource(st *confstore.State, to netip.Addr) (netip.Addr, error) {
	// The node's own access point asks from the loopback and takes changes
	// from there, on either node of a pair (ADR 0037 W12).
	if to.IsLoopback() {
		return netip.Addr{}, nil
	}
	site, node := e.locate(st)
	res, err := harender.Render(st, harender.Options{SiteID: site, NodeID: node})
	if err != nil || !res.Enabled || len(res.VirtualIPs) == 0 {
		return netip.Addr{}, nil
	}
	if active, _ := hastage.Active(res.VirtualIPs); !active {
		return netip.Addr{}, ErrNACStandby
	}
	return coaSource(res.VirtualIPs, to), nil
}

// coaSource is the shared address a change of authorization leaves from:
// the one of the switch's own network, which it sends its requests to and
// takes changes from (hostapd's DAS client, a switch's CoA server list);
// else the first IPv4 one.
func coaSource(vips []string, to netip.Addr) netip.Addr {
	for _, v := range vips {
		if p, err := netip.ParsePrefix(v); err == nil && to.IsValid() && p.Masked().Contains(to) {
			return p.Addr()
		}
	}
	for _, v := range vips {
		if p, err := netip.ParsePrefix(v); err == nil && p.Addr().Is4() {
			return p.Addr()
		}
	}
	p, _ := netip.ParsePrefix(vips[0])
	return p.Addr()
}

// NACChange re-authenticates or disconnects the session of an endpoint,
// audited with the actor and why.
func (e *Engine) NACChange(ctx context.Context, mac string, action nac.CoAAction, actor, why string) (nac.CoAResult, error) {
	mac = nac.NormalizeMAC(mac)
	s, ok := e.nacSessionOf(mac)
	if !ok {
		return nac.CoAResult{}, fmt.Errorf("%s has no session on this node", mac)
	}
	p := e.nac.plan.Load()
	if p == nil {
		return nac.CoAResult{}, errNoPlan
	}
	c := p.ClientFor(s.Request.NASAddr, s.Request.Client)
	if c == nil {
		return nac.CoAResult{}, fmt.Errorf("the session's switch is no RADIUS client any more")
	}
	if !c.CoA {
		return nac.CoAResult{}, fmt.Errorf("%s does not take changes of authorization (RADIUS client setting)", c.Name)
	}
	st := e.conf.store.Current()
	to := s.Request.NASAddr
	if !to.IsValid() {
		for _, pf := range c.Prefixes() {
			if pf.IsSingleIP() {
				to = pf.Addr()
			}
		}
	}
	if !to.IsValid() {
		return nac.CoAResult{}, fmt.Errorf("the address of %s is not known (no NAS-IP-Address, no single address)", c.Name)
	}
	from, err := e.nacSource(st, to)
	if err != nil {
		return nac.CoAResult{}, err
	}
	secret, err := e.credentialValue(c.Secret.ID)
	if err != nil {
		return nac.CoAResult{}, err
	}
	res := nac.CoA{To: to, Port: c.CoAPort, Secret: secret, Vendor: c.Vendor, Action: action, From: from,
		MAC: s.Request.MAC, User: s.Request.User, Port_: s.Request.Port}.Send(ctx)
	args, _ := json.Marshal(map[string]any{"mac": mac, "client": c.Name, "action": action, "why": why, "sent": res.Sent, "ack": res.Ack})
	var aerr error
	if !res.Ack {
		aerr = errors.New(res.Error)
	}
	e.Audit(actor, "nac.coa", string(args), aerr)
	return res, aerr
}

// nacImpact are the sessions whose answer a plan would change: the MACs,
// with the role they have and the one they would get.
func (e *Engine) nacImpact(p *nac.Plan) []NACImpact {
	if p == nil {
		return nil
	}
	env := e.nacEnv()
	sessions := e.nacAllSessions()
	var out []NACImpact
	for _, s := range sessions {
		d := p.Decide(s.Request, env)
		if d.Accept != s.Decision.Accept || d.Role != s.Decision.Role || d.VLAN != s.Decision.VLAN {
			out = append(out, NACImpact{MAC: s.Request.MAC, From: s.Decision.Role, To: d.Role, Accept: d.Accept})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].MAC < out[j].MAC })
	return out
}

// NACImpactNow are the sessions the plan now in force would move.
func (e *Engine) NACImpactNow() []NACImpact {
	e.compileNAC()
	out := e.nacImpact(e.nac.plan.Load())
	if out == nil {
		out = []NACImpact{}
	}
	return out
}

// NACImpact is one session a change would move.
type NACImpact struct {
	MAC    string `json:"mac"`
	From   string `json:"from"`
	To     string `json:"to"`
	Accept bool   `json:"accept"`
}

// nacReevaluate re-authenticates every session the current plan answers
// differently.
func (e *Engine) nacReevaluate(ctx context.Context, actor, why string) {
	if e.conf.store == nil {
		return
	}
	e.compileNAC()
	p := e.nac.plan.Load()
	if p == nil || !p.AccessEnabled() {
		return
	}
	for _, im := range e.nacImpact(p) {
		action := nac.CoAReauthenticate
		if !im.Accept {
			action = nac.CoADisconnect
		}
		want := fmt.Sprintf("%t %s", im.Accept, im.To)
		s, _ := e.nacSessionOf(im.MAC)
		if e.nacChangedAlready(im.MAC, s.At, want, time.Now()) {
			continue
		}
		res, err := e.NACChange(ctx, im.MAC, action, actor, why)
		if errors.Is(err, ErrNACStandby) {
			return
		}
		if res.Ack {
			e.nacNoteChanged(im.MAC, nacChanged{Session: s.At, Want: want, At: time.Now()})
		}
	}
}

// nacChangeRepeat is how long a re-evaluation leaves a session alone that
// it already changed towards the same answer: the switch's Stop or the
// device's next decision normally arrive well within it.
const nacChangeRepeat = 30 * time.Second

// nacChangedAlready: this session was already sent the change toward want.
func (e *Engine) nacChangedAlready(mac string, session time.Time, want string, now time.Time) bool {
	e.nac.mu.Lock()
	defer e.nac.mu.Unlock()
	c, ok := e.nac.changed[mac]
	return ok && c.Session.Equal(session) && c.Want == want && now.Sub(c.At) < nacChangeRepeat
}

func (e *Engine) nacNoteChanged(mac string, c nacChanged) {
	e.nac.mu.Lock()
	defer e.nac.mu.Unlock()
	if e.nac.changed == nil {
		e.nac.changed = map[string]nacChanged{}
	}
	for m, old := range e.nac.changed {
		if c.At.Sub(old.At) >= nacChangeRepeat {
			delete(e.nac.changed, m)
		}
	}
	e.nac.changed[mac] = c
}

// NACImpactOf is the preview of a change before it is committed: the
// sessions the state st would answer differently.
func (e *Engine) NACImpactOf(st *confstore.State) ([]NACImpact, error) {
	site, node := e.locate(st)
	p, err := nac.Compile(st, site, node)
	if err != nil {
		return nil, err
	}
	return e.nacImpact(p), nil
}
