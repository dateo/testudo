package topograph

import (
	"net/netip"
	"slices"
	"strings"

	"github.com/noahzmr/testudo/internal/infra"
)

// Path is a search's answer (ADR T6): the node the query is at, the nodes
// and edges from it up to the firewall, and, for a client, where it is
// plugged in.
type Path struct {
	Query string   `json:"query"`
	Node  string   `json:"node"`
	Nodes []string `json:"nodes"` // from the found node up to the top
	Edges []string `json:"edges"`
	// A client found in the switches' tables.
	MAC    string `json:"mac,omitempty"`
	IP     string `json:"ip,omitempty"`
	Name   string `json:"name,omitempty"`
	Device string `json:"device,omitempty"`
	Port   string `json:"port,omitempty"`
	VLAN   int    `json:"vlan,omitempty"`
}

// Search finds q in the graph: a node by its label or what it matches
// (names, addresses, MACs), else a client in the MAC tables the devices
// report, which is shown at its switch's counted group. ok is false when
// nothing has it.
func Search(g Graph, ob Observed, q string) (Path, bool) {
	q = strings.TrimSpace(q)
	if q == "" {
		return Path{}, false
	}
	p := Path{Query: q}
	for _, n := range g.Nodes {
		if strings.EqualFold(n.Label, q) || slices.ContainsFunc(n.Match, func(m string) bool { return strings.EqualFold(m, q) }) {
			p.Node = n.ID
			break
		}
	}
	if p.Node == "" {
		h, ok := findHost(ob.Map.Hosts, q)
		if !ok {
			return Path{}, false
		}
		p.MAC, p.IP, p.Name, p.Device, p.Port, p.VLAN = h.MAC, h.IP, h.Name, h.Device, h.Port, h.VLAN
		ids := map[string]bool{}
		for _, n := range g.Nodes {
			ids[n.ID] = true
		}
		switch {
		case ids["edge:"+h.Device]:
			p.Node = "edge:" + h.Device
		case ids["d:"+h.Device]:
			p.Node = "d:" + h.Device
		default:
			return Path{}, false
		}
	}
	p.Nodes, p.Edges = upward(g, p.Node)
	return p, true
}

func findHost(hosts []infra.Host, q string) (infra.Host, bool) {
	mac := infra.NormMAC(q)
	isMAC := strings.Count(mac, ":") == 5
	ip := ""
	if a, err := netip.ParseAddr(q); err == nil {
		ip = a.String()
	}
	for _, h := range hosts {
		switch {
		case isMAC && infra.NormMAC(h.MAC) == mac,
			ip != "" && h.IP == ip,
			h.Name != "" && strings.EqualFold(h.Name, q):
			return h, true
		}
	}
	return infra.Host{}, false
}

// upward walks from a node to rank 0 over edges to a lower rank (or to the
// group frame an edge ends at), preferring links that are up, then the
// lower rank, then the smaller ID: the same answer every time.
func upward(g Graph, from string) (nodes, edges []string) {
	rank := map[string]int{}
	group := map[string]string{}
	for _, n := range g.Nodes {
		rank[n.ID], group[n.ID] = n.Rank, n.Group
	}
	for _, gr := range g.Groups {
		if _, ok := rank[gr.ID]; !ok {
			rank[gr.ID] = gr.Rank
		}
	}
	// An edge to or from a group frame counts for its members.
	inFrame := func(id, frame string) bool {
		for x := group[id]; x != ""; {
			if x == frame {
				return true
			}
			next := ""
			for _, gr := range g.Groups {
				if gr.ID == x {
					next = gr.Parent
				}
			}
			x = next
		}
		return false
	}
	seen := map[string]bool{from: true}
	nodes = []string{from}
	cur := from
	for range len(g.Nodes) + len(g.Groups) {
		var best *Edge
		other := ""
		for i := range g.Edges {
			e := &g.Edges[i]
			var o string
			switch {
			case e.To == cur || inFrame(cur, e.To):
				o = e.From
			case e.From == cur || inFrame(cur, e.From):
				o = e.To
			default:
				continue
			}
			if seen[o] || rank[o] >= rank[cur] || e.Kind == "sync" {
				continue
			}
			if best == nil || better(*e, rank[o], *best, rank[other], o, other) {
				best, other = e, o
			}
		}
		if best == nil {
			break
		}
		edges = append(edges, best.ID)
		nodes = append(nodes, other)
		seen[other] = true
		cur = other
	}
	return nodes, edges
}

func better(a Edge, ra int, b Edge, rb int, ao, bo string) bool {
	ad, bd := a.State == StateDown, b.State == StateDown
	if ad != bd {
		return !ad
	}
	if ra != rb {
		return ra < rb
	}
	return ao < bo
}
