// Package topograph builds the topology's graphs (ADR T4-T6 in
// docs/design/topology/adr-topology.md) from the annotated data model and
// what is observed: the Logical view (WAN uplinks, the firewalls with
// their HA pair, zones with their segments, sites and tunnels), the Sites
// view, and the Physical view (firewalls, core, distribution, access and
// edge from LLDP, grouped by building and floor). The map keeps no data of
// its own; the console lays the graph out (topolayout.js) and draws it.
package topograph

import (
	"fmt"
	"net/netip"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/noahzmr/testudo/internal/confstore"
	"github.com/noahzmr/testudo/internal/infra"
	"github.com/noahzmr/testudo/internal/model"
)

// Ranks of the views, top to bottom.
const (
	RankWAN, RankFirewall, RankZone = 0, 1, 2

	RankPhysFirewall, RankCore, RankDistribution, RankAccess, RankEdge = 0, 1, 2, 3, 4
)

// States of nodes and edges. Every state has a second signal besides its
// colour where it is drawn (dash, width, badge).
const (
	StateOK       = "ok"
	StateDegraded = "degraded"
	StateDown     = "down"
	StatePartial  = "partial" // only named by neighbours, no SNMP
	StateBlocked  = "blocked" // a link the spanning tree blocks
	StateBackup   = "backup"  // a link the spanning tree unblocked while the uplink is down
)

// Graph is one view's nodes, edges and groups.
type Graph struct {
	View      string    `json:"view"`
	Ranks     []string  `json:"ranks"` // each rank's label, top to bottom
	Nodes     []Node    `json:"nodes"`
	Edges     []Edge    `json:"edges"`
	Groups    []Group   `json:"groups"`
	Problems  []Problem `json:"problems"`
	UpdatedAt time.Time `json:"updated_at,omitzero"`
	Stale     bool      `json:"stale,omitempty"`
	Fixture   string    `json:"fixture,omitempty"`
	// Site is the site drawn; Range is what the links' traffic covers:
	// "now", or the average over "1h", "24h" or "7d". Observed is false
	// for another site's map, which this node knows from the model only.
	Site     string `json:"site,omitempty"`
	Range    string `json:"range,omitempty"`
	Observed bool   `json:"observed"`
	// Path is the answer to ?q=; its Node is empty when nothing has it.
	Path *Path `json:"path,omitempty"`
}

// Node is one shape: a device, a firewall, a WAN uplink, a segment, a
// host, a site, or a counted group ("4 APs · 46 clients").
type Node struct {
	ID    string `json:"id"`
	Kind  string `json:"kind"` // wan, firewall, ha, segment, host, more, site, tunnel, switch, router, ap, edge-group, device
	Label string `json:"label"`
	Sub   string `json:"sub,omitempty"` // one identifying line
	Rank  int    `json:"rank"`
	// Group is the group the node is drawn in (zone, HA pair, building,
	// floor, the sites column); empty is none.
	Group string `json:"group,omitempty"`
	State string `json:"state"`
	Why   string `json:"why,omitempty"` // what the state means, in words
	// Object is the model object or observed device it stands for.
	Object *Ref           `json:"object,omitempty"`
	Counts map[string]int `json:"counts,omitempty"`
	// Detail is what the inspector shows besides (model, firmware,
	// address, location, the derivation of a role).
	Detail map[string]string `json:"detail,omitempty"`
	// Match names what a search may find it by (addresses, MACs).
	Match []string `json:"match,omitempty"`
}

// Ref names a model object or an observed device.
type Ref struct {
	Kind string `json:"kind"`
	ID   string `json:"id"`
}

// Group is a frame or column: an HA pair, a zone, the sites column, a
// site, a building or a floor.
type Group struct {
	ID       string         `json:"id"`
	Kind     string         `json:"kind"` // ha, zone, sites, site, building, floor
	Label    string         `json:"label"`
	Sub      string         `json:"sub,omitempty"`
	Parent   string         `json:"parent,omitempty"`
	Rank     int            `json:"rank"`
	Color    int            `json:"color,omitempty"` // a zone's colour, 1..8
	Problems int            `json:"problems,omitempty"`
	Counts   map[string]int `json:"counts,omitempty"`
	// Collapsible groups may be drawn as one shape with their counts.
	Collapsible bool `json:"collapsible,omitempty"`
}

// Edge is a link: an uplink, a cable, a tunnel, the HA sync link. An end
// may be a group (a zone column, an HA frame).
type Edge struct {
	ID        string    `json:"id"`
	From      string    `json:"from"`
	To        string    `json:"to"`
	FromPort  string    `json:"from_port,omitempty"`
	ToPort    string    `json:"to_port,omitempty"`
	Kind      string    `json:"kind"` // uplink, link, tunnel, sync, zone
	State     string    `json:"state"`
	Mbps      float64   `json:"mbps,omitempty"`       // throughput now
	SpeedMbps uint64    `json:"speed_mbps,omitempty"` // the link's speed
	Since     time.Time `json:"since,omitzero"`
	Why       string    `json:"why,omitempty"`
}

// Problem is a line of the map's attention bar.
type Problem struct {
	Severity string `json:"severity"` // warn, error
	Text     string `json:"text"`
	Node     string `json:"node,omitempty"`
	Icon     string `json:"icon,omitempty"`
}

// Observed is what the node sees besides the model: rates, the gateway
// monitor, tunnels, the HA pair, the devices LLDP and SNMP found.
type Observed struct {
	SiteID, NodeID string
	Hostname       string
	Now, UpdatedAt time.Time
	Stale          bool
	// IfaceMbps and IfaceUp are by kernel device name.
	IfaceMbps map[string]float64
	IfaceUp   map[string]bool
	// Gateways and Tunnels are by model object ID.
	Gateways map[string]Health
	Tunnels  map[string]Health
	HAInSync map[string]bool // by HA pair ID
	// Segments are the devices seen per kernel device (neighbours, leases).
	Segments map[string]int
	// The physical view: the devices read, the map LLDP and CDP make, and
	// the devices that stopped answering.
	Devices     []infra.Device
	Map         infra.Map
	Unreachable map[string]bool
}

// Health is a gateway's or tunnel's state now.
type Health struct {
	Down      bool      `json:"down"`
	Since     time.Time `json:"since,omitzero"`
	LatencyMs float64   `json:"latency_ms,omitempty"`
	LossPct   float64   `json:"loss_pct,omitempty"`
	Provider  string    `json:"provider,omitempty"`
}

// Degraded thresholds of a WAN uplink (the anomaly defaults).
const (
	degradedLossPct   = 2
	degradedLatencyMs = 150
)

func (h Health) degraded() bool {
	return !h.Down && (h.LossPct >= degradedLossPct || h.LatencyMs >= degradedLatencyMs)
}

func newGraph(view string, ranks ...string) Graph {
	return Graph{View: view, Ranks: ranks, Nodes: []Node{}, Edges: []Edge{}, Groups: []Group{}, Problems: []Problem{}}
}

// effective lists one kind's objects that apply to the site and node.
func effective[T model.Entity](st *confstore.State, kind model.Kind, site, node string) []T {
	var out []T
	for _, o := range st.List(kind) {
		if site != "" || node != "" {
			if !model.AppliesTo(o, site, node) {
				continue
			}
		}
		eff, _, err := model.Effective(o, site, node)
		if err != nil {
			continue
		}
		out = append(out, eff.(T))
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].GetMeta().Name < out[j].GetMeta().Name })
	return out
}

func since(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.Local().Format("15:04")
}

// vlanOf reads a VLAN tag from a device name such as eth3.20.
func vlanOf(dev string) int {
	if i := strings.LastIndexByte(dev, '.'); i > 0 {
		if n, err := strconv.Atoi(dev[i+1:]); err == nil && n > 0 && n < 4095 {
			return n
		}
	}
	return 0
}

func mbps(v float64) string {
	switch {
	case v >= 1000:
		return strconv.FormatFloat(v/1000, 'f', 1, 64) + " G"
	case v >= 1:
		return strconv.FormatFloat(v, 'f', 0, 64) + " M"
	case v > 0:
		return strconv.FormatFloat(v*1000, 'f', 0, 64) + " k"
	}
	return ""
}

// ---- Logical ----

// Logical is the logical view of a site (or the node): WAN uplinks on top,
// the firewalls (an HA pair framed as one unit) below, the zones as
// columns with their segments and hosts, sites and tunnels on the right.
func Logical(st *confstore.State, ob Observed) Graph {
	g := newGraph("logical", "Internet", "Firewalls", "Zones")
	site, node := ob.SiteID, ob.NodeID
	fws := firewalls(st, &g, ob, RankFirewall)
	fwTarget := fws.target
	ifaces := effective[*model.Interface](st, model.KindInterface, site, node)
	byIface := map[string]*model.Interface{}
	for _, i := range ifaces {
		byIface[i.ID] = i
	}
	zones := effective[*model.Zone](st, model.KindZone, site, node)
	// The WAN uplinks: the gateways; their zones are the internet, not
	// columns.
	wanZone := map[string]bool{}
	for _, gw := range effective[*model.Gateway](st, model.KindGateway, site, node) {
		if !gw.Enabled {
			continue
		}
		h := ob.Gateways[gw.ID]
		n := Node{ID: "gw:" + gw.ID, Kind: "wan", Label: gw.Name, Rank: RankWAN, State: StateOK, Object: &Ref{Kind: string(model.KindGateway), ID: gw.ID},
			Match: []string{gw.Address}, Detail: map[string]string{"address": gw.Address}}
		var parts []string
		if h.Provider != "" {
			parts = append(parts, h.Provider)
		} else if gw.Description != "" {
			parts = append(parts, gw.Description)
		}
		switch {
		case h.Down:
			n.State, n.Why = StateDown, "down since "+since(h.Since)
			parts = append(parts, "down")
			g.Problems = append(g.Problems, Problem{Severity: "error", Text: gw.Name + ": down", Node: n.ID, Icon: "unplug"})
		case h.degraded():
			n.State = StateDegraded
			if h.LossPct >= degradedLossPct {
				n.Why = fmt.Sprintf("loss %.0f%%", h.LossPct)
			} else {
				n.Why = fmt.Sprintf("%.0f ms", h.LatencyMs)
			}
			parts = append(parts, n.Why)
			g.Problems = append(g.Problems, Problem{Severity: "warn", Text: gw.Name + ": " + n.Why, Node: n.ID, Icon: "activity"})
		case h.LatencyMs > 0:
			parts = append(parts, fmt.Sprintf("%.0f ms", h.LatencyMs))
		}
		n.Sub = strings.Join(parts, " · ")
		g.Nodes = append(g.Nodes, n)
		e := Edge{ID: "e:gw:" + gw.ID, From: n.ID, To: fwTarget, Kind: "uplink", State: n.State}
		if i := byIface[gw.Interface.ID]; i != nil {
			e.ToPort = i.Device
			e.Mbps = ob.IfaceMbps[i.Device]
			if z := i.Zone.ID; z != "" {
				wanZone[z] = true
			}
		}
		g.Edges = append(g.Edges, e)
	}
	// The zones: columns with their segments; hosts where a zone has few.
	hosts := effective[*model.Host](st, model.KindHost, site, node)
	color := 0
	for _, z := range zones {
		if wanZone[z.ID] {
			continue
		}
		color++
		gid := "zone:" + z.ID
		grp := Group{ID: gid, Kind: "zone", Label: z.Name, Rank: RankZone, Color: (color-1)%8 + 1, Collapsible: true, Counts: map[string]int{}}
		var devs []string
		var nets []netip.Prefix
		var total float64
		for _, i := range ifaces {
			if !i.Enabled || i.Zone.ID != z.ID {
				continue
			}
			devs = append(devs, i.Device)
			total += ob.IfaceMbps[i.Device]
			seg := Node{ID: "seg:" + i.ID, Kind: "segment", Label: i.Name, Rank: RankZone, Group: gid, State: StateOK,
				Object: &Ref{Kind: string(model.KindInterface), ID: i.ID}, Detail: map[string]string{"device": i.Device}}
			if v := vlanOf(i.Device); v > 0 {
				seg.Label = fmt.Sprintf("VLAN %d", v)
				seg.Detail["interface"] = i.Name
			}
			var sub []string
			for _, a := range i.Addresses {
				if p, err := netip.ParsePrefix(a); err == nil {
					sub = append(sub, p.Masked().String())
					nets = append(nets, p.Masked())
					seg.Match = append(seg.Match, p.Addr().String())
				}
			}
			if n := ob.Segments[i.Device]; n > 0 {
				seg.Counts = map[string]int{"devices": n}
				grp.Counts["devices"] += n
			}
			if up, ok := ob.IfaceUp[i.Device]; ok && !up {
				seg.State, seg.Why = StateDown, i.Device+" is down"
			}
			seg.Sub = strings.Join(sub, ", ")
			g.Nodes = append(g.Nodes, seg)
		}
		// Host objects in the zone's networks, when there are few (a DMZ).
		var in []*model.Host
		for _, h := range hosts {
			for _, a := range h.Addresses {
				if ad, err := netip.ParseAddr(a); err == nil && containsAny(nets, ad) {
					in = append(in, h)
					break
				}
			}
		}
		if len(in) > 0 && len(in) <= 4 {
			for _, h := range in {
				g.Nodes = append(g.Nodes, Node{ID: "host:" + h.ID, Kind: "host", Label: h.Name, Sub: strings.Join(h.Addresses, ", "), Rank: RankZone, Group: gid,
					State: StateOK, Object: &Ref{Kind: string(model.KindHost), ID: h.ID}, Match: h.Addresses})
			}
		}
		grp.Counts["hosts"] = len(in)
		g.Groups = append(g.Groups, grp)
		e := Edge{ID: "e:zone:" + z.ID, From: fwTarget, To: gid, Kind: "zone", State: StateOK, Mbps: total, ToPort: strings.Join(devs, " · ")}
		g.Edges = append(g.Edges, e)
	}
	// Sites and tunnels: a column on the right.
	sitesCol := tunnelsColumn(st, &g, ob, fwTarget, RankFirewall)
	_ = sitesCol
	g.UpdatedAt, g.Stale = ob.UpdatedAt, ob.Stale
	return g
}

func containsAny(nets []netip.Prefix, a netip.Addr) bool {
	for _, p := range nets {
		if p.Contains(a) {
			return true
		}
	}
	return false
}

// fwSet is what firewalls() drew and where an edge to "the firewall" goes.
type fwSet struct {
	target string // a node, or the HA pair's frame
	ids    []string
}

// firewalls draws the site's cluster nodes (or this node), an HA pair as
// a framed unit with its sync link.
func firewalls(st *confstore.State, g *Graph, ob Observed, rank int) fwSet {
	var out fwSet
	var nodes []*model.ClusterNode
	for _, o := range st.List(model.KindClusterNode) {
		n := o.(*model.ClusterNode)
		if ob.SiteID == "" || n.Site.ID == ob.SiteID {
			nodes = append(nodes, n)
		}
	}
	sort.Slice(nodes, func(i, j int) bool { return nodes[i].Name < nodes[j].Name })
	if len(nodes) == 0 {
		name := ob.Hostname
		if name == "" {
			name = "This firewall"
		}
		g.Nodes = append(g.Nodes, Node{ID: "fw:self", Kind: "firewall", Label: name, Sub: "this firewall", Rank: rank, State: StateOK})
		out.target, out.ids = "fw:self", []string{"fw:self"}
		return out
	}
	inPair := map[string]string{}
	for _, o := range st.List(model.KindHAPair) {
		p := o.(*model.HAPair)
		if !p.Enabled || len(p.Nodes) != 2 {
			continue
		}
		a, b := p.Nodes[0].ID, p.Nodes[1].ID
		if !hasNode(nodes, a) || !hasNode(nodes, b) {
			continue
		}
		gid := "ha:" + p.ID
		sync, known := ob.HAInSync[p.ID]
		sub := "HA pair"
		if known {
			sub += map[bool]string{true: " · state shared", false: " · state not shared"}[sync]
		}
		g.Groups = append(g.Groups, Group{ID: gid, Kind: "ha", Label: p.Name, Sub: sub, Rank: rank})
		inPair[a], inPair[b] = gid, gid
		st := StateOK
		if known && !sync {
			st = StateDegraded
			g.Problems = append(g.Problems, Problem{Severity: "warn", Text: "HA pair " + p.Name + " does not share connection state", Node: gid, Icon: "refresh-cw-off"})
		}
		g.Edges = append(g.Edges, Edge{ID: "e:sync:" + p.ID, From: "fw:" + a, To: "fw:" + b, Kind: "sync", State: st})
		if out.target == "" {
			out.target = gid
		}
	}
	for i, n := range nodes {
		role := "Active"
		if inPair[n.ID] != "" && i > 0 {
			role = "Standby"
		}
		node := Node{ID: "fw:" + n.ID, Kind: "firewall", Label: n.Name, Sub: role, Rank: rank, Group: inPair[n.ID], State: StateOK,
			Object: &Ref{Kind: string(model.KindClusterNode), ID: n.ID}, Match: []string{n.Address, n.Hostname}, Detail: map[string]string{"address": n.Address}}
		if inPair[n.ID] == "" {
			node.Sub = "firewall"
		}
		g.Nodes = append(g.Nodes, node)
		out.ids = append(out.ids, node.ID)
	}
	if out.target == "" {
		out.target = out.ids[0]
	}
	return out
}

func hasNode(nodes []*model.ClusterNode, id string) bool {
	for _, n := range nodes {
		if n.ID == id {
			return true
		}
	}
	return false
}

// tunnelsColumn draws the other sites (the fabric) and the IPsec tunnels
// as the right-hand column, linked to the firewall.
func tunnelsColumn(st *confstore.State, g *Graph, ob Observed, from string, rank int) string {
	gid := "col:sites"
	added := false
	add := func(n Node, h Health, hasHealth bool) {
		if !added {
			g.Groups = append(g.Groups, Group{ID: gid, Kind: "sites", Label: "Sites", Rank: rank})
			added = true
		}
		n.Group, n.Rank, n.State = gid, rank, StateOK
		e := Edge{ID: "e:" + n.ID, From: from, To: n.ID, Kind: "tunnel", State: StateOK}
		switch {
		case hasHealth && h.Down:
			n.State, n.Why = StateDown, "down since "+since(h.Since)
			n.Sub += " · down " + since(h.Since)
			e.State, e.Since = StateDown, h.Since
			g.Problems = append(g.Problems, Problem{Severity: "error", Text: "Tunnel to " + n.Label + " down", Node: n.ID, Icon: "lock-keyhole"})
		case hasHealth && h.LatencyMs > 0:
			n.Sub += fmt.Sprintf(" · %.0f ms", h.LatencyMs)
		}
		g.Nodes = append(g.Nodes, n)
		g.Edges = append(g.Edges, e)
	}
	for _, o := range st.List(model.KindSite) {
		s := o.(*model.Site)
		if s.ID == ob.SiteID || ob.SiteID == "" {
			continue
		}
		h, ok := ob.Tunnels[s.ID]
		add(Node{ID: "site:" + s.ID, Kind: "site", Label: s.Name, Sub: "WireGuard", Object: &Ref{Kind: string(model.KindSite), ID: s.ID}}, h, ok)
	}
	for _, t := range effective[*model.IPsecTunnel](st, model.KindIPsecTunnel, ob.SiteID, ob.NodeID) {
		if !t.Enabled {
			continue
		}
		h, ok := ob.Tunnels[t.ID]
		add(Node{ID: "ipsec:" + t.ID, Kind: "tunnel", Label: t.Name, Sub: "IPsec", Object: &Ref{Kind: string(model.KindIPsecTunnel), ID: t.ID}, Match: []string{t.RemoteAddress}}, h, ok)
	}
	return gid
}

// ---- Sites ----

// Sites is every site as a column with its firewalls, and the tunnels
// between them.
func Sites(st *confstore.State, ob Observed) Graph {
	g := newGraph("sites", "Sites")
	sites := effective[*model.Site](st, model.KindSite, "", "")
	for _, s := range sites {
		gid := "site:" + s.ID
		g.Groups = append(g.Groups, Group{ID: gid, Kind: "site", Label: s.Name, Sub: s.Location, Rank: 0})
		sub := ob
		sub.SiteID = s.ID
		tmp := newGraph("sites")
		fw := firewalls(st, &tmp, sub, 0)
		for _, n := range tmp.Nodes {
			if n.Group == "" {
				n.Group = gid
			}
			g.Nodes = append(g.Nodes, n)
		}
		for _, grp := range tmp.Groups {
			grp.Parent = gid
			g.Groups = append(g.Groups, grp)
		}
		g.Edges = append(g.Edges, tmp.Edges...)
		g.Problems = append(g.Problems, tmp.Problems...)
		_ = fw
	}
	// The fabric: one tunnel between each two sites; down when either
	// side says so.
	for i, a := range sites {
		for _, b := range sites[i+1:] {
			h, ok := ob.Tunnels[a.ID+"|"+b.ID]
			e := Edge{ID: "e:fabric:" + a.ID + ":" + b.ID, From: "site:" + a.ID, To: "site:" + b.ID, Kind: "tunnel", State: StateOK}
			if ok && h.Down {
				e.State, e.Since = StateDown, h.Since
				g.Problems = append(g.Problems, Problem{Severity: "error", Text: "Tunnel " + a.Name + " – " + b.Name + " down", Icon: "lock-keyhole"})
			}
			g.Edges = append(g.Edges, e)
		}
	}
	g.UpdatedAt, g.Stale = ob.UpdatedAt, ob.Stale
	return g
}

// ---- Physical ----

var floorWord = regexp.MustCompile(`(?i)^(floor|fl\.?|level|lvl|etage|og|eg|ug|stock(werk)?)\s*[-:]?\s*(\w+)$|^(\w+)\s*(\.\s*)?(og|floor|etage|stock)$`)

// ParseLocation splits a switch's sysLocation into building and floor by
// convention: "Building B / Floor 2 / IDF", "HQ, 2. OG, Raum 12",
// "Bldg A;Level 3". The first part is the building; the first part that
// names a floor is the floor.
func ParseLocation(s string) (building, floor string) {
	parts := strings.FieldsFunc(s, func(r rune) bool { return r == '/' || r == ',' || r == ';' || r == '|' })
	for i := range parts {
		parts[i] = strings.TrimSpace(parts[i])
	}
	var rest []string
	for _, p := range parts {
		if p != "" {
			rest = append(rest, p)
		}
	}
	if len(rest) == 0 {
		return "", ""
	}
	for _, p := range rest[1:] {
		if floorWord.MatchString(p) {
			floor = p
			break
		}
	}
	building = rest[0]
	if floorWord.MatchString(building) && len(rest) == 1 {
		return "", building
	}
	return building, floor
}

// edgeClasses are drawn as counted groups per switch, never one by one.
var edgeClasses = map[string]string{"access-point": "aps", "phone": "phones", "camera": "cameras", "printer": "printers",
	"server": "servers", "workstation": "clients", "iot": "clients", "host": "clients", "storage": "servers", "hypervisor": "servers"}

// Physical is the physical view: ranks by role (firewall, core,
// distribution, access, edge) from LLDP and CDP, switches grouped by
// building and floor, access points and clients counted per switch.
func Physical(st *confstore.State, ob Observed) Graph {
	g := newGraph("physical", "Firewalls", "Core", "Distribution", "Access", "Edge")
	m := ob.Map
	dev := map[string]infra.Device{}
	for _, d := range ob.Devices {
		dev[d.ID] = d
	}
	// The operator's word: an adopted device's role, building and floor.
	type pin struct{ role, building, floor string }
	pins := map[string]pin{}
	for _, o := range st.List(model.KindNetworkDevice) {
		nd := o.(*model.NetworkDevice)
		for _, n := range m.Devices {
			if strings.EqualFold(n.ID, nd.Match) || (nd.Address != "" && n.Address == nd.Address) {
				pins[n.ID] = pin{nd.Role, nd.Building, nd.Floor}
			}
		}
	}
	class := map[string]string{}
	node := map[string]infra.Node{}
	for _, n := range m.Devices {
		class[n.ID], node[n.ID] = n.Class, n
	}
	adj := map[string][]infra.Link{}
	for _, l := range m.Links {
		adj[l.A] = append(adj[l.A], l)
		adj[l.B] = append(adj[l.B], l)
	}
	other := func(l infra.Link, id string) (string, string, string) {
		if l.A == id {
			return l.B, l.APort, l.BPort
		}
		return l.A, l.BPort, l.APort
	}
	isFirewall := func(id string) bool {
		return dev[id].Profile == "local" || class[id] == "firewall" || pins[id].role == "firewall"
	}
	isEdge := func(id string) bool {
		if r := pins[id].role; r != "" {
			return r == "access-point"
		}
		_, ok := edgeClasses[class[id]]
		return ok
	}
	// Distance from a firewall over the links, through switches only.
	dist := map[string]int{}
	var queue []string
	for _, n := range m.Devices {
		if isFirewall(n.ID) {
			dist[n.ID] = 0
			queue = append(queue, n.ID)
		}
	}
	sort.Strings(queue)
	for len(queue) > 0 {
		id := queue[0]
		queue = queue[1:]
		if isEdge(id) {
			continue // a leaf: nothing hangs from it
		}
		nb := adj[id]
		sort.Slice(nb, func(i, j int) bool { a, _, _ := other(nb[i], id); b, _, _ := other(nb[j], id); return a < b })
		for _, l := range nb {
			o, _, _ := other(l, id)
			if _, seen := dist[o]; !seen {
				dist[o] = dist[id] + 1
				queue = append(queue, o)
			}
		}
	}
	hasSwitchBelow := func(id string) bool {
		for _, l := range adj[id] {
			o, _, _ := other(l, id)
			if d, ok := dist[o]; ok && d > dist[id] && !isEdge(o) && !isFirewall(o) {
				return true
			}
		}
		return false
	}
	// rankOf derives a device's rank and says how.
	rankOf := func(id string) (int, string) {
		switch pins[id].role {
		case "firewall":
			return RankPhysFirewall, "set on the device"
		case "core":
			return RankCore, "set on the device"
		case "distribution":
			return RankDistribution, "set on the device"
		case "access":
			return RankAccess, "set on the device"
		case "access-point":
			return RankEdge, "set on the device"
		}
		if isFirewall(id) {
			return RankPhysFirewall, "a firewall"
		}
		if isEdge(id) {
			return RankEdge, "an end device"
		}
		d, ok := dist[id]
		switch {
		case !ok:
			return RankAccess, "not connected to a firewall by any link LLDP reports"
		case d == 1:
			return RankCore, "core: its uplinks go to the firewall"
		case d == 2 && hasSwitchBelow(id):
			return RankDistribution, "distribution: below the core, with switches below it"
		default:
			return RankAccess, "access: its uplinks go to the core or distribution"
		}
	}
	ranks := map[string]int{}
	whys := map[string]string{}
	for _, n := range m.Devices {
		ranks[n.ID], whys[n.ID] = rankOf(n.ID)
	}
	// A device only named by its neighbours takes the rank below what it
	// hangs from, unless it is a switch the derivation placed.
	for _, n := range m.Devices {
		if n.Polled || isEdge(n.ID) {
			continue
		}
		up := -1
		for _, l := range adj[n.ID] {
			o, _, _ := other(l, n.ID)
			if r, ok := ranks[o]; ok && node[o].Polled && (up < 0 || r < up) {
				up = r
			}
		}
		if up >= 0 && pins[n.ID].role == "" {
			r := up + 1
			if r > RankAccess {
				r = RankAccess
			}
			if r > ranks[n.ID] {
				ranks[n.ID] = r
			}
		}
	}
	// Groups: building and floor of the access and distribution switches.
	groupOf := map[string]string{}
	buildings := map[string]*Group{}
	floors := map[string]*Group{}
	for _, n := range m.Devices {
		r := ranks[n.ID]
		if r < RankDistribution || r == RankEdge {
			continue
		}
		b, f := ParseLocation(dev[n.ID].System.Location)
		if p := pins[n.ID]; p.building != "" || p.floor != "" {
			b, f = p.building, p.floor
		}
		if b == "" {
			continue
		}
		bid := "b:" + strings.ToLower(b)
		if buildings[bid] == nil {
			buildings[bid] = &Group{ID: bid, Kind: "building", Label: b, Rank: RankAccess, Collapsible: true, Counts: map[string]int{}}
		}
		gid := bid
		if f != "" {
			fid := bid + "/" + strings.ToLower(f)
			if floors[fid] == nil {
				floors[fid] = &Group{ID: fid, Kind: "floor", Label: f, Parent: bid, Rank: RankAccess, Collapsible: true, Counts: map[string]int{}}
				buildings[bid].Counts["floors"]++
			}
			gid = fid
			floors[fid].Counts["switches"]++
		}
		buildings[bid].Counts["switches"]++
		groupOf[n.ID] = gid
	}
	// Nodes: every device except the edge ones, which are counted.
	edgeCount := map[string]map[string]int{} // switch -> what hangs from it
	for _, n := range m.Devices {
		if ranks[n.ID] == RankEdge {
			// Counted on the switch it hangs from (its lowest-rank neighbour).
			best, bestRank := "", 99
			for _, l := range adj[n.ID] {
				o, _, _ := other(l, n.ID)
				if r, ok := ranks[o]; ok && r < bestRank && r != RankEdge {
					best, bestRank = o, r
				}
			}
			if best != "" {
				if edgeCount[best] == nil {
					edgeCount[best] = map[string]int{}
				}
				edgeCount[best][edgeClasses[class[n.ID]]]++
			}
			continue
		}
		d := dev[n.ID]
		kind := "switch"
		switch {
		case ranks[n.ID] == RankPhysFirewall:
			kind = "firewall"
		case n.Class == "router":
			kind = "router"
		case n.Class != "switch" && n.Class != "":
			kind = "device"
		}
		sub := n.Model
		if n.Ports > 0 {
			sub = strings.TrimSpace(fmt.Sprintf("%s · %d/%d ports", n.Model, n.PortsUp, n.Ports))
		}
		nd := Node{ID: "d:" + n.ID, Kind: kind, Label: n.Name, Sub: strings.TrimPrefix(sub, " · "), Rank: ranks[n.ID], Group: groupOf[n.ID], State: StateOK,
			Object: &Ref{Kind: "infra_device", ID: n.ID}, Match: append([]string{n.ID, n.Address}, macsOf(d)...),
			Detail: map[string]string{"model": n.Model, "address": n.Address, "location": d.System.Location, "role": whys[n.ID], "firmware": d.Chassis.Firmware}}
		if !n.Polled {
			nd.State, nd.Why, nd.Sub = StatePartial, "no SNMP: only named by its neighbours", "no SNMP"
		}
		if ob.Unreachable[n.ID] {
			nd.State, nd.Why = StateDown, "does not answer"
		}
		g.Nodes = append(g.Nodes, nd)
	}
	// Edges between drawn devices; down, blocked, backup.
	drawn := map[string]bool{}
	for _, n := range g.Nodes {
		drawn[strings.TrimPrefix(n.ID, "d:")] = true
	}
	downUp := map[string]bool{} // a device whose uplink to the rank above is down
	for _, l := range m.Links {
		if !drawn[l.A] || !drawn[l.B] {
			continue
		}
		a, b, ap, bp := l.A, l.B, l.APort, l.BPort
		if ranks[b] < ranks[a] || (ranks[a] == ranks[b] && b < a) {
			a, b, ap, bp = b, a, bp, ap // from the upper end
		}
		e := Edge{ID: "e:" + a + "|" + ap + "|" + b + "|" + bp, From: "d:" + a, To: "d:" + b, FromPort: ap, ToPort: bp, Kind: "link", State: StateOK, SpeedMbps: l.SpeedMbps}
		switch {
		case l.Down:
			e.State, e.Why = StateDown, "link down"
			if ranks[a] < ranks[b] {
				downUp[b] = true
			}
		case l.Blocked:
			e.State, e.Why = StateBlocked, "blocked by the spanning tree"
		}
		g.Edges = append(g.Edges, e)
	}
	// A device whose uplink is down but reaches up another way: that way
	// is the backup, and the device is degraded.
	for i := range g.Edges {
		e := &g.Edges[i]
		b := strings.TrimPrefix(e.To, "d:")
		if downUp[b] && e.State == StateOK {
			e.State, e.Why = StateBackup, "the backup path while the uplink is down"
		}
	}
	for i := range g.Nodes {
		n := &g.Nodes[i]
		id := strings.TrimPrefix(n.ID, "d:")
		if downUp[id] && n.State == StateOK {
			n.State, n.Why = StateDegraded, "uplink down"
			n.Sub = "uplink down"
			g.Problems = append(g.Problems, Problem{Severity: "error", Text: n.Label + " uplink to the core down", Node: n.ID, Icon: "unplug"})
			if gid := n.Group; gid != "" {
				if f := floors[gid]; f != nil {
					f.Problems++
					buildings[f.Parent].Problems++
				} else if b := buildings[gid]; b != nil {
					b.Problems++
				}
			}
		}
	}
	// Counted edge groups, one per switch: access points, clients, servers.
	hostsOn := map[string]int{}
	for _, h := range m.Hosts {
		hostsOn[h.Device]++
	}
	for _, n := range g.Nodes {
		id := strings.TrimPrefix(n.ID, "d:")
		c := map[string]int{}
		for k, v := range edgeCount[id] {
			c[k] = v
		}
		c["clients"] += hostsOn[id]
		total := 0
		for _, v := range c {
			total += v
		}
		if total == 0 || n.Rank == RankPhysFirewall {
			continue
		}
		label := countWords(c)
		sub := ""
		if f := floors[n.Group]; f != nil {
			sub = strings.ToLower(f.Label)
		}
		g.Nodes = append(g.Nodes, Node{ID: "edge:" + id, Kind: "edge-group", Label: label, Sub: sub, Rank: RankEdge, Group: n.Group, State: StateOK, Counts: c})
		g.Edges = append(g.Edges, Edge{ID: "e:edge:" + id, From: n.ID, To: "edge:" + id, Kind: "link", State: StateOK})
		for gid := n.Group; gid != ""; {
			var grp *Group
			if floors[gid] != nil {
				grp = floors[gid]
			} else {
				grp = buildings[gid]
			}
			if grp == nil {
				break
			}
			for k, v := range c {
				grp.Counts[k] += v
			}
			gid = grp.Parent
		}
	}
	for _, id := range sortedKeys(buildings) {
		g.Groups = append(g.Groups, *buildings[id])
	}
	for _, id := range sortedKeys(floors) {
		g.Groups = append(g.Groups, *floors[id])
	}
	mergeHA(st, &g, ob)
	sortGraph(&g)
	g.UpdatedAt, g.Stale = ob.UpdatedAt, ob.Stale
	return g
}

// mergeHA draws an HA pair of the model as one firewall node (ADR T5):
// both members' links end at it, its label names both.
func mergeHA(st *confstore.State, g *Graph, ob Observed) {
	find := func(n *model.ClusterNode) int {
		for i, x := range g.Nodes {
			if x.Kind != "firewall" {
				continue
			}
			for _, m := range append([]string{x.Label}, x.Match...) {
				if m != "" && (strings.EqualFold(m, n.Hostname) || strings.EqualFold(m, n.Name) || m == n.Address) {
					return i
				}
			}
		}
		return -1
	}
	for _, o := range st.List(model.KindHAPair) {
		p := o.(*model.HAPair)
		if !p.Enabled || len(p.Nodes) != 2 {
			continue
		}
		var members []int
		for _, r := range p.Nodes {
			if cn, ok := st.Get(model.KindClusterNode, r.ID); ok {
				if i := find(cn.(*model.ClusterNode)); i >= 0 {
					members = append(members, i)
				}
			}
		}
		if len(members) != 2 || members[0] == members[1] {
			continue
		}
		a, b := g.Nodes[members[0]], g.Nodes[members[1]]
		if b.Label < a.Label {
			a, b = b, a
		}
		id := "ha:" + p.ID
		sub := "HA pair"
		if sync, ok := ob.HAInSync[p.ID]; ok {
			sub += map[bool]string{true: " · state shared", false: " · state not shared"}[sync]
		}
		n := Node{ID: id, Kind: "firewall", Label: pairLabel(a.Label, b.Label), Sub: sub, Rank: a.Rank, State: worse(a.State, b.State),
			Object: &Ref{Kind: string(model.KindHAPair), ID: p.ID}, Match: append(append([]string{a.Label, b.Label}, a.Match...), b.Match...),
			Detail: map[string]string{"members": a.Label + ", " + b.Label, "role": "a firewall: an HA pair of the model"}}
		gone := map[string]bool{a.ID: true, b.ID: true}
		var keep []Node
		for _, x := range g.Nodes {
			if !gone[x.ID] {
				keep = append(keep, x)
			}
		}
		g.Nodes = append(keep, n)
		for i := range g.Edges {
			if gone[g.Edges[i].From] {
				g.Edges[i].From = id
			}
			if gone[g.Edges[i].To] {
				g.Edges[i].To = id
			}
		}
	}
}

// pairLabel names two members: "fw-fra-01 · 02" when they differ only
// after the last dash, else both names.
func pairLabel(a, b string) string {
	if i := strings.LastIndex(a, "-"); i > 0 && strings.HasPrefix(b, a[:i+1]) {
		return a + " · " + b[i+1:]
	}
	return a + " · " + b
}

func worse(a, b string) string {
	rank := map[string]int{StateOK: 0, StateBackup: 1, StatePartial: 2, StateDegraded: 3, StateDown: 4}
	if rank[b] > rank[a] {
		return b
	}
	return a
}

func macsOf(d infra.Device) []string {
	var out []string
	if d.ChassisID != "" {
		out = append(out, d.ChassisID)
	}
	for _, a := range d.Addresses {
		out = append(out, strings.Split(a.Address, "/")[0])
	}
	return out
}

// countWords says a counted group: "4 APs · 46 clients".
func countWords(c map[string]int) string {
	var out []string
	for _, k := range []string{"aps", "phones", "cameras", "printers", "servers", "clients"} {
		if v := c[k]; v > 0 {
			word := map[string][2]string{"aps": {"AP", "APs"}, "phones": {"phone", "phones"}, "cameras": {"camera", "cameras"},
				"printers": {"printer", "printers"}, "servers": {"server", "servers"}, "clients": {"client", "clients"}}[k]
			w := word[1]
			if v == 1 {
				w = word[0]
			}
			out = append(out, fmt.Sprintf("%d %s", v, w))
		}
	}
	return strings.Join(out, " · ")
}

func sortedKeys[V any](m map[string]V) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// sortGraph puts nodes and edges in a stable order: the same data gives
// the same graph.
func sortGraph(g *Graph) {
	sort.SliceStable(g.Nodes, func(i, j int) bool {
		if g.Nodes[i].Rank != g.Nodes[j].Rank {
			return g.Nodes[i].Rank < g.Nodes[j].Rank
		}
		return g.Nodes[i].ID < g.Nodes[j].ID
	})
	sort.SliceStable(g.Edges, func(i, j int) bool { return g.Edges[i].ID < g.Edges[j].ID })
}
