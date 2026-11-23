package infra

import (
	"fmt"
	"slices"
	"sort"
	"time"
)

// Change is a difference between two polls of one device.
type Change struct {
	Time     time.Time `json:"time"`
	Device   string    `json:"device"`
	Name     string    `json:"name"` // the device's system name, for reading
	Kind     string    `json:"kind"` // port, vlan, neighbor, mac
	Port     string    `json:"port,omitempty"`
	Detail   string    `json:"detail"`
	Severity string    `json:"severity"` // info, warning
}

// Diff says what changed on a device between two polls. A port with a
// neighbour going down, and a neighbour gone, are warnings: a cable or a
// switch the network relied on.
func Diff(prev, cur Device) []Change {
	var out []Change
	add := func(kind, port, sev, format string, args ...any) {
		name := cur.System.Name
		if name == "" {
			name = cur.Address
		}
		out = append(out, Change{Time: cur.PolledAt, Device: cur.ID, Name: name, Kind: kind, Port: port,
			Detail: fmt.Sprintf(format, args...), Severity: sev})
	}
	hadNeighbour := map[int]bool{}
	for _, nb := range prev.Neighbors {
		hadNeighbour[nb.IfIndex] = true
	}
	for _, p := range cur.Ports {
		o := prev.Port(p.IfIndex)
		if o == nil || p.Type == 24 {
			continue
		}
		if o.Oper != p.Oper && o.Oper != "" && p.Oper != "" {
			sev := "info"
			if p.Oper != "up" && hadNeighbour[p.IfIndex] {
				sev = "warning"
			}
			add("port", p.Name, sev, "%s went %s (was %s)", p.Name, p.Oper, o.Oper)
		}
		if o.Admin != p.Admin && o.Admin != "" && p.Admin != "" {
			add("port", p.Name, "info", "%s set administratively %s", p.Name, p.Admin)
		}
		if o.PVID != p.PVID && o.PVID != 0 && p.PVID != 0 {
			add("vlan", p.Name, "info", "%s: native VLAN %d → %d", p.Name, o.PVID, p.PVID)
		}
		for _, d := range [][3]any{{"untagged", o.Untagged, p.Untagged}, {"tagged", o.Tagged, p.Tagged}} {
			was, now := d[1].([]int), d[2].([]int)
			for _, v := range now {
				if !slices.Contains(was, v) {
					add("vlan", p.Name, "info", "%s: VLAN %d %s added", p.Name, v, d[0])
				}
			}
			for _, v := range was {
				if !slices.Contains(now, v) {
					add("vlan", p.Name, "info", "%s: VLAN %d %s removed", p.Name, v, d[0])
				}
			}
		}
	}
	key := func(nb Neighbor) string { return fmt.Sprintf("%d|%s|%s", nb.IfIndex, nb.ChassisID, nb.PortID) }
	label := func(nb Neighbor) string {
		who := nb.SysName
		if who == "" {
			who = nb.ChassisID
		}
		return who + " " + nb.PortID
	}
	was, now := map[string]Neighbor{}, map[string]Neighbor{}
	for _, nb := range prev.Neighbors {
		was[key(nb)] = nb
	}
	for _, nb := range cur.Neighbors {
		now[key(nb)] = nb
	}
	for k, nb := range now {
		if _, ok := was[k]; !ok {
			add("neighbor", nb.LocalPort, "info", "%s: new neighbour %s", nb.LocalPort, label(nb))
		}
	}
	for k, nb := range was {
		if _, ok := now[k]; !ok {
			add("neighbor", nb.LocalPort, "warning", "%s: neighbour %s gone", nb.LocalPort, label(nb))
		}
	}
	// A MAC learned on another port than before (each MAC once: the
	// device's own and management entries do not count).
	portOf := func(d Device) map[string]int {
		m := map[string]int{}
		for _, e := range d.FDB {
			if e.Status == "learned" || e.Status == "" {
				m[e.MAC] = e.IfIndex
			}
		}
		return m
	}
	before := portOf(prev)
	for m, idx := range portOf(cur) {
		if o, ok := before[m]; ok && o != idx {
			from, to := portName(prev, o), portName(cur, idx)
			add("mac", to, "info", "%s moved from %s to %s", m, from, to)
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Kind != out[j].Kind {
			return out[i].Kind < out[j].Kind
		}
		return out[i].Detail < out[j].Detail
	})
	return out
}

func portName(d Device, ifIndex int) string {
	if p := d.Port(ifIndex); p != nil {
		return p.Name
	}
	return fmt.Sprintf("ifIndex %d", ifIndex)
}
