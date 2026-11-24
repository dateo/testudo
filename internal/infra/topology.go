package infra

import (
	"sort"
	"strings"
)

// Physical topology and "Where is it plugged in?" (N7 of
// docs/design/network-devices/adr-network-devices.md).

// Port roles.
const (
	RoleUplink  = "uplink"  // a neighbour that is a bridge, router or firewall
	RoleAP      = "ap"      // a neighbour that is an access point
	RoleLAG     = "lag"     // a member of a link aggregation
	RoleBlocked = "blocked" // spanning tree blocks it
	RoleEdge    = "edge"    // an end device's port
)

// PortRole is what a port is in the network.
type PortRole struct {
	Role  string `json:"role"`
	Trunk bool   `json:"trunk,omitempty"` // carries tagged VLANs
	// Neighbour is the device on the other end (uplink, ap).
	Neighbour string `json:"neighbour,omitempty"`
}

// Roles answers every port's role on every device of the map.
func Roles(devices []Device, m Map) map[string]map[int]PortRole {
	class := map[string]string{}
	for _, n := range m.Devices {
		class[n.ID] = n.Class
	}
	ids := deviceKeys(devices)
	out := map[string]map[int]PortRole{}
	for _, d := range devices {
		r := map[int]PortRole{}
		for _, p := range d.Ports {
			pr := PortRole{Role: RoleEdge, Trunk: len(p.Tagged) > 0}
			switch {
			case p.STPState == "blocking" || p.STPRole == "alternate" || p.STPRole == "backup":
				pr.Role = RoleBlocked
			case p.Aggregator != 0:
				pr.Role = RoleLAG
			}
			r[p.IfIndex] = pr
		}
		for _, nb := range d.Neighbors {
			pr := r[nb.IfIndex]
			if pr.Role == RoleBlocked || pr.Role == RoleLAG {
				continue
			}
			other := neighbourID(nb, ids)
			c := class[other]
			switch {
			case c == "access-point" || hasCap(nb.Caps, "wlan-access-point"):
				pr.Role = RoleAP
			case c == "switch" || c == "router" || c == "firewall" || hasCap(nb.Caps, "bridge") || hasCap(nb.Caps, "router"):
				pr.Role = RoleUplink
			default:
				continue // a phone or a host that speaks LLDP stays an edge
			}
			pr.Neighbour = other
			r[nb.IfIndex] = pr
		}
		out[d.ID] = r
	}
	return out
}

func hasCap(caps []string, c string) bool {
	for _, x := range caps {
		if x == c {
			return true
		}
	}
	return false
}

func deviceKeys(devices []Device) map[string]string {
	ids := map[string]string{}
	for _, d := range devices {
		for _, k := range []string{d.ID, d.ChassisID, norm(d.System.Name), d.Address} {
			if k != "" {
				ids[k] = d.ID
			}
		}
		for _, a := range d.Addresses {
			ids[strings.Split(a.Address, "/")[0]] = d.ID
		}
	}
	return ids
}

func neighbourID(nb Neighbor, ids map[string]string) string {
	for _, k := range append([]string{nb.ChassisID, norm(nb.SysName)}, nb.Management...) {
		if id, ok := ids[k]; ok && k != "" {
			return id
		}
	}
	if nb.ChassisID != "" {
		return nb.ChassisID
	}
	return norm(nb.SysName)
}

// Hop is one device on a path: where the path enters it and leaves it.
type Hop struct {
	Device string `json:"device"`
	Name   string `json:"name"`
	In     string `json:"in,omitempty"`  // the port it comes in on
	Out    string `json:"out,omitempty"` // the port it leaves by
	Trunk  bool   `json:"trunk,omitempty"`
	VLANs  []int  `json:"vlans,omitempty"` // tagged VLANs of the leaving port
	Speed  uint64 `json:"speed_mbps,omitempty"`
}

// Location is where a MAC is plugged in.
type Location struct {
	MAC    string `json:"mac"`
	IP     string `json:"ip,omitempty"`
	Device string `json:"device"`
	Name   string `json:"name"`
	Port   string `json:"port"`
	IfIdx  int    `json:"if_index"`
	VLAN   int    `json:"vlan,omitempty"`
	Mode   string `json:"mode,omitempty"` // access, trunk
	// BehindAP names the access point the MAC is behind (it is learned on
	// a port to that access point).
	BehindAP string `json:"behind_ap,omitempty"`
	// Path is from the edge device to Testudo; empty when no path is
	// known.
	Path []Hop `json:"path,omitempty"`
	// TestudoPort is the Testudo port the path arrives on.
	TestudoPort string `json:"testudo_port,omitempty"`
	// Others are other ports that could be it, when it is not clear.
	Others []string `json:"others,omitempty"`
}

// Locate finds where a MAC is plugged in: of the ports that learned it,
// leave out uplinks, LAG members (their aggregate counts), blocked ports
// and trunks to another switch; of the rest the port with the fewest MACs
// wins. self is the id of Testudo's own device of the map.
func Locate(devices []Device, m Map, roles map[string]map[int]PortRole, mac, self string) (Location, bool) {
	mac = NormMAC(mac)
	byID := map[string]*Device{}
	for i := range devices {
		byID[devices[i].ID] = &devices[i]
	}
	type cand struct {
		dev   *Device
		port  int
		vlan  int
		count int
		ap    string
	}
	var cs []cand
	for i := range devices {
		d := &devices[i]
		if d.ID == self {
			continue
		}
		count := map[int]int{}
		for _, e := range d.FDB {
			count[e.IfIndex]++
		}
		for _, e := range d.FDB {
			if e.MAC != mac || e.IfIndex == 0 || e.Status == "self" || e.Status == "mgmt" {
				continue
			}
			port := e.IfIndex
			if p := d.Port(port); p != nil && p.Aggregator != 0 {
				port = p.Aggregator // a MAC on a LAG is on the aggregate
			}
			r := roles[d.ID][port]
			if r.Role == "" {
				r = roles[d.ID][e.IfIndex]
			}
			switch r.Role {
			case RoleUplink, RoleBlocked:
				continue
			}
			if r.Role == RoleEdge && r.Trunk && agg(d, port) {
				continue // a LAG towards another switch
			}
			c := cand{dev: d, port: port, vlan: e.VLAN, count: count[e.IfIndex]}
			if r.Role == RoleAP {
				c.ap = r.Neighbour
			}
			cs = append(cs, c)
		}
	}
	if len(cs) == 0 {
		return Location{MAC: mac}, false
	}
	// An edge port beats an AP port (a wired MAC is not behind the AP);
	// then the fewest MACs.
	sort.SliceStable(cs, func(i, j int) bool {
		if (cs[i].ap == "") != (cs[j].ap == "") {
			return cs[i].ap == ""
		}
		return cs[i].count < cs[j].count
	})
	best := cs[0]
	loc := Location{MAC: mac, Device: best.dev.ID, Name: firstNonEmptyStr(best.dev.System.Name, best.dev.Address), IfIdx: best.port,
		VLAN: best.vlan, BehindAP: best.ap}
	if p := best.dev.Port(best.port); p != nil {
		loc.Port = p.Name
		if len(p.Tagged) > 0 {
			loc.Mode = "trunk"
		} else if p.PVID > 0 {
			loc.Mode = "access"
		}
	}
	for _, c := range cs[1:] {
		if c.count == best.count && c.ap == best.ap {
			if p := c.dev.Port(c.port); p != nil {
				loc.Others = append(loc.Others, firstNonEmptyStr(c.dev.System.Name, c.dev.ID)+" "+p.Name)
			}
		}
	}
	for _, d := range devices {
		for _, a := range d.ARP {
			if a.MAC == mac && loc.IP == "" {
				loc.IP = a.IP
			}
		}
	}
	loc.Path, loc.TestudoPort = pathTo(devices, m, best.dev.ID, best.port, self)
	return loc, true
}

func agg(d *Device, ifIndex int) bool {
	p := d.Port(ifIndex)
	return p != nil && p.Type == 161
}

func firstNonEmptyStr(ss ...string) string {
	for _, s := range ss {
		if s != "" {
			return s
		}
	}
	return ""
}

// pathTo is the shortest path over links that are up and not blocked from
// a device to Testudo (self), as hops; the first hop enters on the edge
// port. It answers the Testudo port the path arrives on.
func pathTo(devices []Device, m Map, from string, edgePort int, self string) ([]Hop, string) {
	byID := map[string]*Device{}
	for i := range devices {
		byID[devices[i].ID] = &devices[i]
	}
	type edge struct {
		to, out, in string
	}
	adj := map[string][]edge{}
	for _, l := range m.Links {
		if l.Down || l.Blocked {
			continue
		}
		adj[l.A] = append(adj[l.A], edge{l.B, l.APort, l.BPort})
		adj[l.B] = append(adj[l.B], edge{l.A, l.BPort, l.APort})
	}
	for k := range adj {
		sort.Slice(adj[k], func(i, j int) bool { return adj[k][i].to < adj[k][j].to })
	}
	prev := map[string]edge{} // device -> how it was reached (to = the device before)
	seen := map[string]bool{from: true}
	queue := []string{from}
	for len(queue) > 0 && !seen[self] {
		cur := queue[0]
		queue = queue[1:]
		for _, e := range adj[cur] {
			if seen[e.to] {
				continue
			}
			seen[e.to] = true
			prev[e.to] = edge{to: cur, out: e.out, in: e.in}
			queue = append(queue, e.to)
		}
	}
	if !seen[self] || self == "" {
		return nil, ""
	}
	// Walk back from Testudo.
	var rev []edge
	for at := self; at != from; at = prev[at].to {
		rev = append(rev, edge{to: at, out: prev[at].out, in: prev[at].in})
	}
	name := func(id string) string {
		if d := byID[id]; d != nil {
			return firstNonEmptyStr(d.System.Name, d.Address, id)
		}
		return id
	}
	edgeName := ""
	if d := byID[from]; d != nil {
		if p := d.Port(edgePort); p != nil {
			edgeName = p.Name
		}
	}
	hops := []Hop{{Device: from, Name: name(from), In: edgeName}}
	for i := len(rev) - 1; i >= 0; i-- {
		e := rev[i]
		last := &hops[len(hops)-1]
		last.Out = e.out
		if d := byID[last.Device]; d != nil {
			for _, p := range d.Ports {
				if p.Name == e.out {
					last.Trunk, last.VLANs, last.Speed = len(p.Tagged) > 0, p.Tagged, p.SpeedMbps
				}
			}
		}
		if e.to != self {
			hops = append(hops, Hop{Device: e.to, Name: name(e.to), In: e.in})
		}
	}
	return hops, rev[0].in
}
