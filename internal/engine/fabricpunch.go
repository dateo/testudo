package engine

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net"
	"strconv"
	"sync"
	"time"

	"github.com/dateo/testudo/internal/confstore"
	"github.com/dateo/testudo/internal/mesh"
	"github.com/dateo/testudo/internal/netops"
)

// Hole punching for fabric pairs (docs/decisions/0048-nat-traversal.md,
// decision 3). A pair without a handshake has its member with the lower
// fabric index propose a start time to the other over the member API; the
// two swap what discovery found (the reflexive address of the pair's port,
// the node's LAN address) and, from the start time on, both step through
// the same list of endpoints in lockstep: the LAN addresses when both sit
// behind the same NAT, then the reflexive ones, then the configured ones.
// The engine's path probes over the tunnel make WireGuard send handshakes
// to whatever endpoint is set; a handshake ends the punch. The WireGuard
// stage leaves an endpoint that is an address where it is, so a punched
// endpoint stays while the pair keeps shaking hands.

const (
	punchStep  = 12 * time.Second // per endpoint: two handshake retries and some
	punchLead  = 2 * time.Second  // from the proposal to the start
	punchEvery = 5 * time.Minute  // a stuck pair is tried again after this
)

// punchCands is what one side knows of its own end of a pair.
type punchCands struct {
	Reflexive string `json:"reflexive,omitempty"` // address:port as the internet sees the pair's port
	LAN       string `json:"lan,omitempty"`       // the node's own address and the pair's port
	Kind      string `json:"kind,omitempty"`      // the NAT discovery found in front of the port
}

func (c punchCands) public() string {
	h, _, _ := net.SplitHostPort(c.Reflexive)
	return h
}

// punchSteps is the endpoints one side sets for its peer, in order. Both
// sides compute lists of the same length from the same two candidate sets,
// so they step in lockstep. configured is the peer's configured endpoint
// as this side has it ("" when the peer has none: the step keeps what is
// set).
func punchSteps(mine, theirs punchCands, configured string) []string {
	var steps []string
	if mine.public() != "" && mine.public() == theirs.public() && mine.LAN != "" && theirs.LAN != "" {
		steps = append(steps, theirs.LAN) // behind one NAT: straight across the LAN
	}
	// A symmetric NAT maps the port anew for the peer: what discovery saw
	// leads nowhere.
	if (mine.Reflexive != "" || theirs.Reflexive != "") && mine.Kind != NATSymmetric && theirs.Kind != NATSymmetric {
		if theirs.Reflexive != "" {
			steps = append(steps, theirs.Reflexive)
		} else {
			steps = append(steps, configured)
		}
	}
	return append(steps, configured)
}

// PunchState is the last punch of a pair, as the fabric card shows it.
type PunchState struct {
	At       time.Time `json:"at"`
	Endpoint string    `json:"endpoint,omitempty"` // where the handshake came from, on success
	Via      string    `json:"via,omitempty"`      // lan, reflexive or configured
	OK       bool      `json:"ok"`
	Error    string    `json:"error,omitempty"`
	// mine is this end's candidates the punch used; blind: the peer's
	// discovery had no result yet, so it is worth trying again soon.
	mine  punchCands
	blind bool
}

type punchCore struct {
	mu    sync.Mutex
	busy  map[string]bool // device -> a punch runs
	state map[string]PunchState
}

func (p *punchCore) begin(dev string) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.busy == nil {
		p.busy = map[string]bool{}
	}
	if p.busy[dev] {
		return false
	}
	p.busy[dev] = true
	return true
}

func (p *punchCore) end(dev string, s PunchState) {
	p.mu.Lock()
	defer p.mu.Unlock()
	delete(p.busy, dev)
	if p.state == nil {
		p.state = map[string]PunchState{}
	}
	p.state[dev] = s
}

func (p *punchCore) last(dev string) (PunchState, bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	s, ok := p.state[dev]
	return s, ok
}

func (p *punchCore) snapshot() map[string]PunchState {
	p.mu.Lock()
	defer p.mu.Unlock()
	out := make(map[string]PunchState, len(p.state))
	for k, v := range p.state {
		out[k] = v
	}
	return out
}

// candsFor is this node's own end of tunnel t, from its last discovery.
func (e *Engine) candsFor(t mesh.Tunnel) punchCands {
	r, ok := e.natResults()[t.Device]
	if !ok {
		return punchCands{}
	}
	c := punchCands{Reflexive: r.Reflexive, Kind: r.Kind}
	if r.Reflexive != "" && r.Local != "" {
		c.LAN = net.JoinHostPort(r.Local, strconv.Itoa(t.ListenPort))
	}
	return c
}

// punchQuestion and punchAnswer go over the member API.
type punchQuestion struct {
	Node  string     `json:"node"` // the proposing node's ID
	Color int        `json:"color"`
	Slot  int        `json:"slot"`
	Start time.Time  `json:"start"`
	Cands punchCands `json:"cands"`
}
type punchAnswer struct {
	Cands punchCands `json:"cands"`
}

// stuck: a tunnel whose peer has not shaken hands lately.
func stuck(d netops.WGDeviceInfo, now time.Time) bool {
	return len(d.Peers) == 1 && (d.Peers[0].LastHandshake.IsZero() || now.Sub(d.Peers[0].LastHandshake) > handshakeFresh)
}

// punchDue starts a punch for every stuck pair this node coordinates.
func (e *Engine) punchDue(ctx context.Context, st *confstore.State, plan mesh.Plan, devs map[string]netops.WGDeviceInfo, now time.Time) {
	for _, t := range plan.Tunnels {
		d, ok := devs[t.Device]
		if !ok || !stuck(d, now) || plan.Node.MeshIndex > t.PeerIndex {
			continue
		}
		// Only once discovery knows this end, and never through a
		// symmetric NAT: transit carries that pair.
		if r, ok := e.natResults()[t.Device]; !ok || !conclusive(r.Kind) || r.Kind == NATSymmetric {
			continue
		}
		if last, ok := e.fabric.punch.last(t.Device); ok {
			wait := punchEvery
			if last.blind {
				wait = discoverRetry
			}
			if now.Sub(last.At) < wait && last.mine == e.candsFor(t) {
				continue
			}
		}
		if !e.fabric.punch.begin(t.Device) {
			continue
		}
		go func(t mesh.Tunnel) {
			s := e.punchPropose(ctx, st, plan, t)
			e.fabric.punch.end(t.Device, s)
		}(t)
	}
}

// punchPropose asks the peer to punch at a start time and punches.
func (e *Engine) punchPropose(ctx context.Context, st *confstore.State, plan mesh.Plan, t mesh.Tunnel) PunchState {
	now := time.Now()
	member := e.memberOf(st, t.PeerNode)
	if member == "" {
		return PunchState{At: now, Error: "the peer is not a reachable cluster member"}
	}
	mine := e.candsFor(t)
	q := punchQuestion{Node: plan.Node.ID, Color: t.ColorIndex, Slot: t.Slot, Start: now.Add(punchLead), Cands: mine}
	cctx, cancel := context.WithTimeout(ctx, punchLead)
	var a punchAnswer
	err := e.cluster.mgr.AskTo(cctx, member, "/cluster/v1/fabric-punch", q, &a)
	cancel()
	if err != nil {
		return PunchState{At: now, Error: fmt.Sprintf("the peer did not take the proposal: %v", err), mine: mine, blind: true}
	}
	return e.punch(ctx, t, q.Start, mine, a.Cands)
}

// peerFabricPunch takes another member's proposal for the pair between it
// and this node, starts punching at its start time, and answers with this
// end's candidates.
func (e *Engine) peerFabricPunch(from string, body []byte) ([]byte, error) {
	var q punchQuestion
	if err := json.Unmarshal(body, &q); err != nil {
		return nil, err
	}
	st := e.conf.store.Current()
	if e.memberOf(st, q.Node) != from {
		return nil, errors.New("punch: the proposal names another node than its sender")
	}
	if d := time.Until(q.Start); d < 0 || d > time.Minute {
		return nil, errors.New("punch: the start time is not in the next minute")
	}
	site, node := e.locate(st)
	plan, _ := mesh.Build(st, site, node)
	for _, t := range plan.Tunnels {
		if t.PeerNode != q.Node || t.ColorIndex != q.Color || t.Slot != q.Slot {
			continue
		}
		if !e.fabric.punch.begin(t.Device) {
			return nil, errors.New("punch: one runs already")
		}
		mine := e.candsFor(t)
		go func(t mesh.Tunnel) {
			s := e.punch(e.rootCtx, t, q.Start, mine, q.Cands)
			e.fabric.punch.end(t.Device, s)
		}(t)
		return json.Marshal(punchAnswer{Cands: mine})
	}
	return nil, fmt.Errorf("punch: no tunnel to node %s on color %d, slot %d", q.Node, q.Color, q.Slot)
}

// blindTo: the peer's discovery had no result yet (none, or no answer
// from the anchors), so a punch without one is tried again soon.
func blindTo(theirs punchCands) bool {
	return theirs.Kind == "" || !conclusive(theirs.Kind)
}

// punch steps through the endpoints from start on, until the peer shakes
// hands.
func (e *Engine) punch(ctx context.Context, t mesh.Tunnel, start time.Time, mine, theirs punchCands) PunchState {
	s := e.punchSteps(ctx, t, start, mine, theirs)
	s.mine, s.blind = mine, blindTo(theirs)
	return s
}

func (e *Engine) punchSteps(ctx context.Context, t mesh.Tunnel, start time.Time, mine, theirs punchCands) PunchState {
	steps := punchSteps(mine, theirs, t.Endpoint)
	log.Printf("fabric: %s has no handshake; punching at %s through %q (this end %+v, the peer's %+v)",
		t.Device, start.Format(time.TimeOnly), steps, mine, theirs)
	via := func(ep string) string {
		switch ep {
		case theirs.LAN:
			return "lan"
		case theirs.Reflexive:
			return "reflexive"
		}
		return "configured"
	}
	for i, ep := range steps {
		at := start.Add(time.Duration(i) * punchStep)
		if !sleepUntil(ctx, at) {
			return PunchState{At: time.Now(), Error: "stopped"}
		}
		if ep != "" {
			if err := e.netops.SetFabricEndpoint(netops.FabricEndpoint{Device: t.Device, Endpoint: ep}); err != nil {
				return PunchState{At: time.Now(), Error: err.Error()}
			}
		}
		for poll := at.Add(time.Second); poll.Before(at.Add(punchStep)); poll = poll.Add(time.Second) {
			if !sleepUntil(ctx, poll) {
				return PunchState{At: time.Now(), Error: "stopped"}
			}
			if hs, seen := e.handshake(t.Device); !hs.IsZero() && hs.After(start) {
				if seen != t.Endpoint {
					log.Printf("fabric: %s punched through NAT to %s (%s)", t.Device, seen, via(ep))
				}
				return PunchState{At: time.Now(), OK: true, Endpoint: seen, Via: via(ep)}
			}
		}
	}
	log.Printf("fabric: %s: no handshake on any endpoint", t.Device)
	return PunchState{At: time.Now(), Error: "no handshake on any endpoint"}
}

// handshake is a fabric device's last handshake and its peer's endpoint.
func (e *Engine) handshake(dev string) (time.Time, string) {
	list, err := e.netops.ListWGDevices()
	if err != nil {
		return time.Time{}, ""
	}
	for _, d := range list {
		if d.Name == dev && len(d.Peers) == 1 {
			return d.Peers[0].LastHandshake, d.Peers[0].Endpoint
		}
	}
	return time.Time{}, ""
}

func sleepUntil(ctx context.Context, at time.Time) bool {
	t := time.NewTimer(time.Until(at))
	defer t.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-t.C:
		return true
	}
}
