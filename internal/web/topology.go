package web

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/noahzmr/testudo/internal/confapi"
	"github.com/noahzmr/testudo/internal/confstore"
	"github.com/noahzmr/testudo/internal/infra"
	"github.com/noahzmr/testudo/internal/model"
	"github.com/noahzmr/testudo/internal/topograph"
)

// The topology's graph (ADR T4 in docs/design/topology): built on the
// server from the model and what this node observes, laid out in the
// browser. With the console started with --topology-fixtures, ?fixture=
// answers from the drafts' scenarios built into the binary (ADR T9).

// topoFixtures keeps the scenarios loaded once per process.
type topoFixtures struct {
	mu   sync.Mutex
	open map[string]*topograph.Scenario
}

func (f *topoFixtures) get(name string) (*topograph.Scenario, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if sc, ok := f.open[name]; ok {
		return sc, nil
	}
	sc, err := topograph.Load(name)
	if err != nil {
		return nil, err
	}
	if f.open == nil {
		f.open = map[string]*topograph.Scenario{}
	}
	f.open[name] = sc
	return sc, nil
}

// topology answers GET /api/v1/topology for confapi: a fixture's graph
// when asked and allowed, else the graph of this node's model and
// observations; q searches either.
func (s *Server) topology(ctx context.Context, view, q, fixture string) (any, error) {
	if fixture != "" {
		if !s.TopologyFixtures {
			return nil, confapi.ErrTopologyFixtures
		}
		if !slices.Contains(topograph.Scenarios, fixture) {
			return nil, fmt.Errorf("%w: one of %s", confapi.ErrNoTopologyFixture, strings.Join(topograph.Scenarios, ", "))
		}
		sc, err := s.fixtures.get(fixture)
		if err != nil {
			return nil, err
		}
		g := sc.Graph(view)
		g.Fixture = fixture
		if q != "" {
			p, _ := topograph.Search(g, sc.Observed, q)
			p.Query = q
			g.Path = &p
		}
		return g, nil
	}
	st, ob, err := s.Engine.TopologyObserved(ctx)
	if err != nil && st == nil {
		return nil, err
	}
	s.topologyLive(st, &ob)
	var g topograph.Graph
	switch view {
	case "physical":
		g = topograph.Physical(st, ob)
	case "sites":
		g = topograph.Sites(st, ob)
	default:
		g = topograph.Logical(st, ob)
	}
	if q != "" {
		p, ok := topograph.Search(g, ob, q)
		if !ok {
			// The engine's locate also turns an address or a host's name
			// into a MAC through the ARP tables and the inventory.
			if loc, err := s.Engine.InfraLocate(ctx, q); err == nil {
				ob.Map.Hosts = append(ob.Map.Hosts, infra.Host{MAC: loc.MAC, IP: loc.IP, Device: loc.Device, Port: loc.Port, VLAN: loc.VLAN})
				p, _ = topograph.Search(g, ob, loc.MAC)
			}
		}
		p.Query = q
		g.Path = &p
	}
	return g, nil
}

// topologyLive adds the live snapshot's figures: the interfaces' carrier
// and throughput, the devices per segment, the probes of the gateways'
// monitor addresses, the IPsec tunnels and the other sites' members.
func (s *Server) topologyLive(st *confstore.State, ob *topograph.Observed) {
	sn := s.buildSnapshot()
	ob.IfaceUp = map[string]bool{}
	for _, i := range sn.Ifaces {
		ob.IfaceUp[i.Name] = i.Up
	}
	ob.IfaceMbps = map[string]float64{}
	for _, b := range sn.Bandwidth {
		ob.IfaceMbps[b.Iface] = 8 * (b.CurrentRx + b.CurrentTx) / 1e6
	}
	ob.Segments = map[string]int{}
	seen := map[string]bool{}
	for _, n := range sn.Neighbours {
		if n.MAC == "" || n.State == "FAILED" || n.State == "INCOMPLETE" || seen[n.Dev+"|"+n.MAC] {
			continue
		}
		seen[n.Dev+"|"+n.MAC] = true
		ob.Segments[n.Dev]++
	}

	probes := map[string]targetView{}
	for _, t := range sn.Targets {
		probes[t.Target] = t
	}
	if ob.Gateways == nil {
		ob.Gateways = map[string]topograph.Health{}
	}
	for _, o := range st.List(model.KindGateway) {
		gw := o.(*model.Gateway)
		t, ok := probes[gw.Monitor]
		if gw.Monitor == "" || !ok {
			continue
		}
		h := ob.Gateways[gw.ID]
		h.LatencyMs, h.LossPct = float64(t.AvgRTTus)/1000, t.LossPct
		ob.Gateways[gw.ID] = h
	}

	ob.Tunnels = map[string]topograph.Health{}
	for _, sa := range sn.IPsec {
		for _, o := range st.List(model.KindIPsecTunnel) {
			if t := o.(*model.IPsecTunnel); t.Name == sa.Name {
				ob.Tunnels[t.ID] = topograph.Health{Down: sa.State != "ESTABLISHED"}
			}
		}
	}

	// A site is down when none of its members answers.
	b, err := jsonMarshal(s.Engine.ClusterStatus())
	if err != nil {
		return
	}
	var cl clusterView
	if json.Unmarshal(b, &cl) != nil || !cl.Enabled {
		return
	}
	answering := map[string]bool{}
	for _, m := range cl.Members {
		answering[strings.ToLower(m.Name)] = m.InGroup && m.State != "unknown"
	}
	up := map[string]bool{}
	known := map[string]bool{}
	for _, o := range st.List(model.KindClusterNode) {
		n := o.(*model.ClusterNode)
		a, ok := answering[strings.ToLower(n.Hostname)]
		if !ok {
			a, ok = answering[strings.ToLower(n.Name)]
		}
		if ok {
			known[n.Site.ID] = true
			up[n.Site.ID] = up[n.Site.ID] || a
		}
	}
	var sites []string
	for _, o := range st.List(model.KindSite) {
		sites = append(sites, o.GetMeta().ID)
	}
	for _, id := range sites {
		if known[id] {
			ob.Tunnels[id] = topograph.Health{Down: !up[id]}
		}
	}
	for i, a := range sites {
		for _, c := range sites[i+1:] {
			if known[a] && known[c] {
				h := topograph.Health{Down: !up[a] || !up[c]}
				ob.Tunnels[a+"|"+c], ob.Tunnels[c+"|"+a] = h, h
			}
		}
	}
	ob.UpdatedAt = time.Now()
}
