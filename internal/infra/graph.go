package infra

import (
	"sort"
	"strconv"
	"strings"
)

// Map is the infrastructure as the polled devices report it (ADR 0018).
type Map struct {
	Devices []Node `json:"devices"`
	Links   []Link `json:"links"`
	Hosts   []Host `json:"hosts"`
}

// Node is a device of the map: one that was polled, or a neighbour that
// was only named by others (Polled false).
type Node struct {
	ID       string   `json:"id"`
	Name     string   `json:"name"`
	Address  string   `json:"address,omitempty"`
	Polled   bool     `json:"polled"`
	Caps     []string `json:"caps,omitempty"`
	Descr    string   `json:"descr,omitempty"`
	Model    string   `json:"model,omitempty"`
	Ports    int      `json:"ports,omitempty"`
	PortsUp  int      `json:"ports_up,omitempty"`
	PolledAt string   `json:"polled_at,omitempty"`
	// Class is what the device is (Classes); ClassSet says an operator
	// set it rather than Classify.
	Class    string `json:"class"`
	ClassSet bool   `json:"class_set,omitempty"`
	objectID string
	keys     []string // chassis id, name, addresses, MACs: what an Override may name
}

// Link is a cable between two devices, as LLDP or CDP report it. A link
// seen from both ends is one link.
type Link struct {
	A      string `json:"a"`
	APort  string `json:"a_port"`
	B      string `json:"b"`
	BPort  string `json:"b_port"`
	Source string `json:"source"` // lldp, cdp
	Both   bool   `json:"both,omitempty"`
	// What the ports at the ends say (N7): the speed (the slower end),
	// down when either end is not up, blocked by spanning tree at either
	// end, and the aggregate when the port is a LAG member.
	SpeedMbps uint64 `json:"speed_mbps,omitempty"`
	Down      bool   `json:"down,omitempty"`
	Blocked   bool   `json:"blocked,omitempty"`
	LAG       string `json:"lag,omitempty"`
}

// Host is an end device placed on a switch port by its MAC.
type Host struct {
	MAC      string `json:"mac"`
	IP       string `json:"ip,omitempty"`
	Device   string `json:"device"`
	Port     string `json:"port"`
	VLAN     int    `json:"vlan,omitempty"`
	Name     string `json:"name,omitempty"`
	Class    string `json:"class"`
	ClassSet bool   `json:"class_set,omitempty"`
}

// Override is an operator's classification of a device or host: Match is
// a MAC, chassis id, address or system name.
type Override struct {
	Match string
	Class string
	Name  string
}

func norm(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	if i := strings.IndexByte(s, '.'); i > 0 && !strings.ContainsAny(s[:i], ":") && strings.Count(s, ".") != 3 {
		s = s[:i] // a host name without its domain
	}
	return s
}

// Build makes the map from the newest record of every polled device.
func Build(devices []Device) Map { return BuildWith(devices, nil) }

// BuildWith makes the map and applies the operator's classifications.
func BuildWith(devices []Device, overrides []Override) Map {
	m := Map{Devices: []Node{}, Links: []Link{}, Hosts: []Host{}}
	byID := map[string]*Device{}
	ids := map[string]string{} // chassis id, name, address, MAC -> device id
	for i := range devices {
		d := &devices[i]
		byID[d.ID] = d
		for _, k := range []string{d.ID, d.ChassisID, norm(d.System.Name), d.Address} {
			if k != "" {
				ids[k] = d.ID
			}
		}
		for _, a := range d.Addresses {
			ids[strings.Split(a.Address, "/")[0]] = d.ID
		}
		for _, p := range d.Ports {
			if p.MAC != "" {
				ids[p.MAC] = d.ID
			}
		}
	}
	// A neighbour as a device of the map: a polled one, or one named only.
	unpolled := map[string]*Node{}
	resolve := func(nb Neighbor) string {
		for _, k := range append([]string{nb.ChassisID, norm(nb.SysName)}, nb.Management...) {
			if id, ok := ids[k]; ok && k != "" {
				return id
			}
		}
		id := nb.ChassisID
		if id == "" {
			id = norm(nb.SysName)
		}
		if id == "" {
			return ""
		}
		if unpolled[id] == nil {
			n := &Node{ID: id, Name: nb.SysName, Caps: nb.Caps, Descr: firstLine(nb.SysDescr)}
			if n.Name == "" {
				n.Name = id
			}
			if len(nb.Management) > 0 {
				n.Address = nb.Management[0]
			}
			unpolled[id] = n
		}
		return id
	}
	// The other end's port: by name, description, alias or MAC on a polled
	// device; else as LLDP says it.
	remotePort := func(id string, nb Neighbor) string {
		if d := byID[id]; d != nil {
			for _, p := range d.Ports {
				for _, want := range []string{nb.PortID, nb.PortDescr} {
					if want != "" && (p.Name == want || p.Descr == want || p.Alias == want || p.MAC == strings.ToLower(want)) {
						return p.Name
					}
				}
			}
		}
		if nb.PortID != "" {
			return nb.PortID
		}
		return nb.PortDescr
	}
	links := map[string]*Link{}
	uplink := map[string]map[int]bool{} // device -> ifIndex with a neighbour
	var keys []string
	for _, d := range devices {
		for _, nb := range d.Neighbors {
			other := resolve(nb)
			if other == "" || other == d.ID {
				continue
			}
			if uplink[d.ID] == nil {
				uplink[d.ID] = map[int]bool{}
			}
			uplink[d.ID][nb.IfIndex] = true
			l := Link{A: d.ID, APort: nb.LocalPort, B: other, BPort: remotePort(other, nb), Source: nb.Protocol}
			linkState(&l, d.Port(nb.IfIndex), byID[other])
			ka, kb := l.A+"|"+l.APort, l.B+"|"+l.BPort
			key := ka + "~" + kb
			if kb < ka {
				key = kb + "~" + ka
			}
			if old, ok := links[key]; ok {
				old.Both = true
				old.Down = old.Down || l.Down
				old.Blocked = old.Blocked || l.Blocked
				continue
			}
			links[key] = &l
			keys = append(keys, key)
		}
	}
	sort.Strings(keys)
	for _, k := range keys {
		m.Links = append(m.Links, *links[k])
	}
	for _, d := range devices {
		n := Node{ID: d.ID, Name: d.System.Name, Address: d.Address, Polled: true, Descr: firstLine(d.System.Descr),
			Model: d.Chassis.Model, PolledAt: d.PolledAt.Format("2006-01-02T15:04:05Z")}
		if n.Name == "" {
			n.Name = d.Address
		}
		n.objectID = d.System.ObjectID
		n.keys = []string{d.ID, d.ChassisID, norm(d.System.Name), d.Address}
		for _, a := range d.Addresses {
			n.keys = append(n.keys, strings.Split(a.Address, "/")[0])
		}
		for _, p := range d.Ports {
			if p.MAC != "" {
				n.keys = append(n.keys, p.MAC)
			}
			if p.Type == 24 { // softwareLoopback
				continue
			}
			n.Ports++
			if p.Oper == "up" {
				n.PortsUp++
			}
		}
		// What others say it is.
		for _, o := range devices {
			for _, nb := range o.Neighbors {
				if resolve(nb) == d.ID && len(nb.Caps) > 0 && len(n.Caps) == 0 {
					n.Caps = nb.Caps
				}
			}
		}
		m.Devices = append(m.Devices, n)
	}
	for _, n := range unpolled {
		n.keys = []string{n.ID, norm(n.Name), n.Address}
		m.Devices = append(m.Devices, *n)
	}
	// What each device is: the operator's word, else Classify's.
	set := map[string]Override{}
	for _, o := range overrides {
		set[strings.ToLower(NormMAC(strings.TrimSpace(o.Match)))] = o
	}
	for i := range m.Devices {
		n := &m.Devices[i]
		n.Class = Classify(n.Descr, n.objectID, n.Caps, n.Ports)
		for _, k := range n.keys {
			if o, ok := set[strings.ToLower(k)]; ok && k != "" {
				n.Class, n.ClassSet = o.Class, true
				if o.Name != "" {
					n.Name = o.Name
				}
				break
			}
		}
	}
	sort.Slice(m.Devices, func(i, j int) bool { return m.Devices[i].Name < m.Devices[j].Name })
	m.Hosts = hosts(devices, ids, uplink)
	for i := range m.Hosts {
		h := &m.Hosts[i]
		h.Class = "host"
		for _, k := range []string{h.MAC, h.IP} {
			if o, ok := set[strings.ToLower(k)]; ok && k != "" {
				h.Class, h.ClassSet, h.Name = o.Class, true, o.Name
				break
			}
		}
	}
	return m
}

// hosts places every learned MAC that is no device of the map on an edge
// port (one without a neighbour); of several, the one where the fewest
// MACs are learned is the nearest. ARP entries of any device give the IP.
func hosts(devices []Device, ids map[string]string, uplink map[string]map[int]bool) []Host {
	ipOf := map[string]string{}
	for _, d := range devices {
		for _, a := range d.ARP {
			if ipOf[a.MAC] == "" {
				ipOf[a.MAC] = a.IP
			}
		}
	}
	type spot struct {
		dev   *Device
		port  int
		vlan  int
		count int
	}
	best := map[string]spot{}
	for i := range devices {
		d := &devices[i]
		count := map[int]int{}
		for _, e := range d.FDB {
			count[e.IfIndex]++
		}
		for _, e := range d.FDB {
			if e.Status == "self" || e.Status == "mgmt" || e.IfIndex == 0 || uplink[d.ID][e.IfIndex] {
				continue
			}
			if _, isDevice := ids[e.MAC]; isDevice {
				continue
			}
			if b, ok := best[e.MAC]; !ok || count[e.IfIndex] < b.count {
				best[e.MAC] = spot{dev: d, port: e.IfIndex, vlan: e.VLAN, count: count[e.IfIndex]}
			}
		}
	}
	out := make([]Host, 0, len(best))
	for m, s := range best {
		name := ""
		if p := s.dev.Port(s.port); p != nil {
			name = p.Name
		}
		out = append(out, Host{MAC: m, IP: ipOf[m], Device: s.dev.ID, Port: name, VLAN: s.vlan})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Device != out[j].Device {
			return out[i].Device < out[j].Device
		}
		return out[i].MAC < out[j].MAC
	})
	return out
}

// linkState fills a link's speed, state and LAG from its ports.
func linkState(l *Link, local *Port, other *Device) {
	if local != nil {
		l.SpeedMbps = local.SpeedMbps
		l.Down = local.Oper != "" && local.Oper != "up"
		l.Blocked = local.STPState == "blocking" || local.STPRole == "alternate" || local.STPRole == "backup"
		if local.Aggregator != 0 {
			l.LAG = "lag " + strconv.Itoa(local.Aggregator)
		}
	}
	if other == nil {
		return
	}
	for _, p := range other.Ports {
		if p.Name != l.BPort {
			continue
		}
		if p.SpeedMbps > 0 && (l.SpeedMbps == 0 || p.SpeedMbps < l.SpeedMbps) {
			l.SpeedMbps = p.SpeedMbps
		}
		l.Down = l.Down || (p.Oper != "" && p.Oper != "up")
		l.Blocked = l.Blocked || p.STPState == "blocking" || p.STPRole == "alternate" || p.STPRole == "backup"
	}
}

func firstLine(s string) string {
	s, _, _ = strings.Cut(s, "\n")
	if len(s) > 120 {
		s = s[:120]
	}
	return strings.TrimSpace(s)
}
