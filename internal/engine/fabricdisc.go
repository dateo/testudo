package engine

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net"
	"net/netip"
	"sort"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"github.com/dateo/testudo/internal/confstore"
	"github.com/dateo/testudo/internal/mesh"
	"github.com/dateo/testudo/internal/netops"
)

// NAT discovery for the fabric (docs/decisions/0048-nat-traversal.md,
// decision 2). A NAT maps each tunnel's port on its own, so the node sends
// a probe from each tunnel's port (through the privileged helper) to two
// discovery ports of a member that reaches it, an anchor, and asks the
// anchor over the member API where the probes came from. The answer is the
// tunnel's address and port as the internet sees it, and whether the NAT
// keeps the port, keeps one mapping for every destination, or is symmetric.
// It is runtime state, shown read-only; punching (N1.3) uses it.

const (
	// discoverEvery is how often a tunnel is probed again; one without a
	// handshake is probed again after discoverRetry.
	discoverEvery = 5 * time.Minute
	discoverRetry = 30 * time.Second
	// handshakeFresh: a peer that shook hands this recently, at its
	// configured endpoint, is reachable there and can be an anchor.
	handshakeFresh = 180 * time.Second
	// probeWait is how long the anchors get to see the probes.
	probeWait = 700 * time.Millisecond
	probeKeep = 60 * time.Second
	probeMax  = 4096 // remembered probes at most
)

// NAT kinds a tunnel's discovery can find.
const (
	NATPreservesPort = "preserves_port" // the tunnel's own port, for every destination
	NATKeepsMapping  = "keeps_mapping"  // another port, but one for every destination: punching works
	NATSymmetric     = "symmetric"      // another port per destination: transit or a relay
	NATUnknown       = "unknown"        // one probe answered: the mapping, not its kind
	NATNoAnswer      = "no_answer"      // the anchors saw no probe
	NATNoAnchor      = "no_anchor"      // no member reaches this node on the tunnel's color
)

// NATResult is what the last probes of one tunnel found.
type NATResult struct {
	Kind string `json:"kind"`
	// Reflexive is the tunnel's address and port as the anchor saw it.
	Reflexive string   `json:"reflexive,omitempty"`
	Anchors   []string `json:"anchors,omitempty"` // node names
	// Local is the node's own address towards the anchor: behind NAT, its
	// LAN address, which a peer behind the same NAT reaches directly.
	Local string    `json:"local,omitempty"`
	At    time.Time `json:"at"`
	Error string    `json:"error,omitempty"`
}

type probeSeen struct {
	From string
	At   time.Time
}

// discoveryCore holds the listeners, what they saw, and the results.
type discoveryCore struct {
	running atomic.Bool
	mu      sync.Mutex
	base    int                  // the port base the listeners are bound for
	conns   map[int]*net.UDPConn // port -> listener
	failed  map[int]bool         // ports that could not be bound, logged once
	seen    map[string]probeSeen // nonce -> where the probe came from
	results map[string]NATResult // device -> last result
}

// discoveryListen binds the discovery ports for base, and every round
// again a port it could not bind: the ports lie where the kernel hands out
// ports for outgoing traffic, so one can be taken for a moment.
func (e *Engine) discoveryListen(ctx context.Context, base int) {
	d := &e.fabric.disc
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.base != base {
		for _, c := range d.conns {
			c.Close()
		}
		d.conns, d.failed, d.base = map[int]*net.UDPConn{}, map[int]bool{}, base
	}
	if d.seen == nil {
		d.seen = map[string]probeSeen{}
	}
	for _, p := range mesh.DiscoveryPorts(base) {
		if d.conns[p] != nil {
			continue
		}
		c, err := net.ListenUDP("udp4", &net.UDPAddr{Port: p})
		if err != nil {
			if !d.failed[p] {
				log.Printf("fabric: NAT discovery cannot listen on %d/udp yet: %v", p, err)
			}
			d.failed[p] = true
			continue
		}
		if d.failed[p] {
			log.Printf("fabric: NAT discovery listens on %d/udp", p)
		}
		d.conns[p], d.failed[p] = c, false
		go e.discoveryRead(ctx, c)
	}
}

func (e *Engine) discoveryRead(ctx context.Context, c *net.UDPConn) {
	go func() { <-ctx.Done(); c.Close() }()
	buf := make([]byte, 128)
	for {
		n, from, err := c.ReadFromUDPAddrPort(buf)
		if err != nil {
			return
		}
		nonce, ok := probeNonce(buf[:n])
		if !ok {
			continue
		}
		e.fabric.disc.remember(nonce, from.String(), time.Now())
	}
}

// probeNonce takes the nonce out of a probe's payload.
func probeNonce(b []byte) (string, bool) {
	rest, ok := bytes.CutPrefix(b, []byte(netops.ProbePrefix))
	if !ok || len(rest) != 32 {
		return "", false
	}
	if _, err := hex.DecodeString(string(rest)); err != nil {
		return "", false
	}
	return string(rest), true
}

func (d *discoveryCore) remember(nonce, from string, now time.Time) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.seen == nil {
		d.seen = map[string]probeSeen{}
	}
	if len(d.seen) >= probeMax {
		for k, v := range d.seen {
			if now.Sub(v.At) > probeKeep {
				delete(d.seen, k)
			}
		}
		if len(d.seen) >= probeMax {
			return
		}
	}
	if _, dup := d.seen[nonce]; !dup {
		d.seen[nonce] = probeSeen{From: from, At: now}
	}
}

func (d *discoveryCore) lookup(nonce string, now time.Time) string {
	d.mu.Lock()
	defer d.mu.Unlock()
	s, ok := d.seen[nonce]
	if !ok || now.Sub(s.At) > probeKeep {
		return ""
	}
	return s.From
}

// probeQuestion and probeAnswer go over the member API.
type probeQuestion struct {
	Nonce string `json:"nonce"`
}
type probeAnswer struct {
	Seen string `json:"seen"`
}

// peerFabricProbe answers another member: where its probe came from. The
// nonce travels only in the probe and over the member API, so nobody else
// can plant an answer.
func (e *Engine) peerFabricProbe(_ string, body []byte) ([]byte, error) {
	var q probeQuestion
	if err := json.Unmarshal(body, &q); err != nil {
		return nil, err
	}
	return json.Marshal(probeAnswer{Seen: e.fabric.disc.lookup(q.Nonce, time.Now())})
}

// anchor is a peer that reaches this node at its configured endpoint.
type anchor struct {
	node, name, host string
}

// anchorsByColor: per color, the peers whose tunnel has a fresh handshake
// at exactly the configured endpoint.
func anchorsByColor(plan mesh.Plan, devs map[string]netops.WGDeviceInfo, now time.Time) map[string][]anchor {
	out := map[string][]anchor{}
	seen := map[string]bool{}
	for _, t := range plan.Tunnels {
		d, ok := devs[t.Device]
		if !ok || len(d.Peers) != 1 {
			continue
		}
		p := d.Peers[0]
		if p.Endpoint != t.Endpoint || p.LastHandshake.IsZero() || now.Sub(p.LastHandshake) > handshakeFresh {
			continue
		}
		host, _, err := net.SplitHostPort(t.Endpoint)
		if err != nil || seen[t.Color+"/"+t.PeerNode] {
			continue
		}
		if a, err := netip.ParseAddr(host); err != nil || !a.Is4() {
			continue
		}
		seen[t.Color+"/"+t.PeerNode] = true
		out[t.Color] = append(out[t.Color], anchor{node: t.PeerNode, name: t.PeerName, host: host})
	}
	for c := range out {
		sort.Slice(out[c], func(i, j int) bool { return out[c][i].name < out[c][j].name })
	}
	return out
}

// localTowards is the address the kernel picks as the source towards
// host. A UDP "connection" sends nothing.
func localTowards(host string) string {
	c, err := net.Dial("udp4", net.JoinHostPort(host, "9"))
	if err != nil {
		return ""
	}
	defer c.Close()
	a, _ := netip.ParseAddrPort(c.LocalAddr().String())
	return a.Addr().String()
}

// conclusive: a result worth keeping for discoverEvery.
func conclusive(kind string) bool {
	return kind != NATNoAnswer && kind != NATNoAnchor && kind != NATUnknown
}

// classify turns what the two probes showed into a result.
func classify(listenPort int, seen1, seen2 string) NATResult {
	port := func(s string) int {
		_, p, _ := net.SplitHostPort(s)
		n, _ := strconv.Atoi(p)
		return n
	}
	switch {
	case seen1 == "" && seen2 == "":
		return NATResult{Kind: NATNoAnswer}
	case seen1 == "" || seen2 == "":
		s := seen1 + seen2
		if port(s) == listenPort {
			return NATResult{Kind: NATPreservesPort, Reflexive: s}
		}
		return NATResult{Kind: NATUnknown, Reflexive: s}
	case seen1 != seen2:
		return NATResult{Kind: NATSymmetric, Reflexive: seen1}
	case port(seen1) == listenPort:
		return NATResult{Kind: NATPreservesPort, Reflexive: seen1}
	default:
		return NATResult{Kind: NATKeepsMapping, Reflexive: seen1}
	}
}

func newNonce() string {
	b := make([]byte, 16)
	rand.Read(b)
	return hex.EncodeToString(b)
}

// discover runs one round in the background, unless one still runs.
func (e *Engine) discover(ctx context.Context, st *confstore.State, plan mesh.Plan) {
	if !plan.Enabled || e.netops == nil || e.cluster.mgr == nil {
		return
	}
	e.discoveryListen(ctx, plan.Fabric.PortBase)
	if !e.fabric.disc.running.CompareAndSwap(false, true) {
		return
	}
	go func() {
		defer e.fabric.disc.running.Store(false)
		e.discoverRound(ctx, st, plan, time.Now())
	}()
}

// discoverRound probes the tunnels that are due.
func (e *Engine) discoverRound(ctx context.Context, st *confstore.State, plan mesh.Plan, now time.Time) {
	list, err := e.netops.ListWGDevices()
	if err != nil {
		return
	}
	devs := map[string]netops.WGDeviceInfo{}
	for _, d := range list {
		devs[d.Name] = d
	}
	e.punchDue(ctx, st, plan, devs, now)
	anchors := anchorsByColor(plan, devs, now)
	d := &e.fabric.disc
	d.mu.Lock()
	if d.results == nil {
		d.results = map[string]NATResult{}
	}
	prev := map[string]NATResult{}
	for k, v := range d.results {
		prev[k] = v
	}
	d.mu.Unlock()

	type sent struct {
		t      mesh.Tunnel
		a1, a2 anchor
		n1, n2 string
	}
	var round []sent
	results := map[string]NATResult{}
	ports := mesh.DiscoveryPorts(plan.Fabric.PortBase)
	for _, t := range plan.Tunnels {
		dev, ok := devs[t.Device]
		if !ok {
			continue
		}
		fresh := len(dev.Peers) == 1 && !dev.Peers[0].LastHandshake.IsZero() && now.Sub(dev.Peers[0].LastHandshake) < handshakeFresh
		// What settled nothing is asked again soon: no answer, no anchor,
		// or a tunnel without a handshake.
		if p, ok := prev[t.Device]; ok && now.Sub(p.At) < discoverEvery && (fresh && conclusive(p.Kind) || now.Sub(p.At) < discoverRetry) {
			continue
		}
		as := anchors[t.Color]
		if len(as) == 0 {
			results[t.Device] = NATResult{Kind: NATNoAnchor, At: now}
			continue
		}
		s := sent{t: t, a1: as[0], a2: as[0], n1: newNonce(), n2: newNonce()}
		if len(as) > 1 {
			s.a2 = as[1]
		}
		var errs []string
		for i, p := range []struct {
			a     anchor
			nonce string
		}{{s.a1, s.n1}, {s.a2, s.n2}} {
			err := e.netops.FabricProbe(netops.FabricProbe{Device: t.Device, SrcPort: t.ListenPort, Nonce: p.nonce,
				Dst: net.JoinHostPort(p.a.host, strconv.Itoa(ports[i]))})
			if err != nil {
				errs = append(errs, err.Error())
			}
		}
		if len(errs) > 0 {
			results[t.Device] = NATResult{Kind: NATNoAnswer, At: now, Error: errs[0]}
			continue
		}
		round = append(round, s)
	}
	if len(round) > 0 {
		select {
		case <-ctx.Done():
			return
		case <-time.After(probeWait):
		}
	}
	ask := func(a anchor, nonce string) (string, error) {
		m := e.memberOf(st, a.node)
		if m == "" {
			return "", fmt.Errorf("%s is not a reachable cluster member", a.name)
		}
		cctx, cancel := context.WithTimeout(ctx, 3*time.Second)
		defer cancel()
		var ans probeAnswer
		if err := e.cluster.mgr.AskTo(cctx, m, "/cluster/v1/fabric-probe", probeQuestion{Nonce: nonce}, &ans); err != nil {
			return "", fmt.Errorf("asking %s: %w", a.name, err)
		}
		return ans.Seen, nil
	}
	for _, s := range round {
		seen1, err1 := ask(s.a1, s.n1)
		seen2, err2 := ask(s.a2, s.n2)
		r := classify(s.t.ListenPort, seen1, seen2)
		if err := errors.Join(err1, err2); err != nil {
			r.Error = err.Error()
		}
		r.At, r.Anchors, r.Local = now, []string{s.a1.name}, localTowards(s.a1.host)
		if s.a2.node != s.a1.node {
			r.Anchors = append(r.Anchors, s.a2.name)
		}
		results[s.t.Device] = r
	}
	d.mu.Lock()
	keep := map[string]bool{}
	for _, t := range plan.Tunnels {
		keep[t.Device] = true
	}
	for k := range d.results {
		if !keep[k] {
			delete(d.results, k)
		}
	}
	for k, v := range results {
		if old, ok := d.results[k]; ok && (old.Kind != v.Kind || old.Reflexive != v.Reflexive) {
			log.Printf("fabric: %s NAT %s %s (was %s %s)", k, v.Kind, v.Reflexive, old.Kind, old.Reflexive)
		}
		d.results[k] = v
	}
	d.mu.Unlock()
}

// natResults is a copy of the last results, by device.
func (e *Engine) natResults() map[string]NATResult {
	d := &e.fabric.disc
	d.mu.Lock()
	defer d.mu.Unlock()
	out := make(map[string]NATResult, len(d.results))
	for k, v := range d.results {
		out[k] = v
	}
	return out
}
