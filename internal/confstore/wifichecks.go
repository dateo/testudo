package confstore

import (
	"slices"

	"github.com/dateo/testudo/internal/model"
)

// wifiChecks keep a roaming group one network (ADR 0039, R1 and R2): its
// members are the same network on different nodes of the group's site, in
// one zone, and in an HA pair on a segment the pair keeps a virtual
// address on. A network belongs to one group at most.
func wifiChecks(s *State, add func(model.Entity, string, string, ...any)) {
	inGroup := map[string]string{} // network id -> group name
	for _, e := range sortedByName(s.objects[model.KindWiFiRoaming]) {
		g := e.(*model.WiFiRoamingGroup)
		site := g.Scope.Target()
		var members []*model.WiFiNetwork
		nodes := map[string]string{} // node id -> network name
		for _, r := range g.Networks {
			n, ok := s.peek(model.KindWiFiNetwork, r.ID).(*model.WiFiNetwork)
			if !ok {
				continue // the reference check says so
			}
			if other, dup := inGroup[n.ID]; dup {
				add(g, "networks", "network %q is in roaming group %q already", n.Name, other)
			}
			inGroup[n.ID] = g.Name
			node := n.Scope.Target()
			if other, dup := nodes[node]; dup {
				add(g, "networks", "networks %q and %q are on the same node: a group takes one network of each node", other, n.Name)
				continue
			}
			nodes[node] = n.Name
			if cn, ok := s.peek(model.KindClusterNode, node).(*model.ClusterNode); ok && cn.Site.ID != site {
				add(g, "networks", "network %q is on node %q, which is not in the group's site", n.Name, cn.Name)
				continue
			}
			members = append(members, n)
		}
		if len(members) < 2 {
			continue
		}
		first := members[0]
		firstZone := s.wifiZone(first, site)
		for _, n := range members[1:] {
			for _, d := range roamingDiffs(first, n) {
				add(g, "networks", "networks %q and %q differ in their %s: clients roam only within one network", first.Name, n.Name, d)
			}
			if z := s.wifiZone(n, site); z != firstZone {
				add(g, "networks", "networks %q and %q arrive in different zones: a group is one segment", first.Name, n.Name)
			}
		}
		if g.Enabled {
			s.roamingGateway(g, members, site, add)
		}
	}
}

// roamingDiffs names what two members of a group do not share.
func roamingDiffs(a, b *model.WiFiNetwork) []string {
	var out []string
	if a.SSID != b.SSID {
		out = append(out, "name (SSID)")
	}
	if a.Security != b.Security {
		out = append(out, "security")
	}
	if a.Credential.ID != b.Credential.ID {
		out = append(out, "passphrase credential")
	}
	if a.Isolate != b.Isolate {
		out = append(out, "client isolation")
	}
	if a.Hidden != b.Hidden {
		out = append(out, "hidden setting")
	}
	if a.Enterprise() && !slices.Equal(vlanIDs(a), vlanIDs(b)) {
		out = append(out, "VLANs")
	}
	if a.Enterprise() && a.DeviceCertValidity() != b.DeviceCertValidity() {
		out = append(out, "device certificate validity")
	}
	return out
}

func vlanIDs(n *model.WiFiNetwork) []int {
	out := make([]int, 0, len(n.VLANs))
	for _, v := range n.VLANs {
		out = append(out, v.VID)
	}
	slices.Sort(out)
	return out
}

// wifiSegment is the device a network's clients arrive on at its node: its
// bridge, or the radio's own device.
func (s *State) wifiSegment(n *model.WiFiNetwork) string {
	if b, ok := s.peek(model.KindBridge, n.Bridge.ID).(*model.Bridge); ok {
		return b.Device
	}
	if r, ok := s.peek(model.KindWiFiRadio, n.Radio.ID).(*model.WiFiRadio); ok {
		return r.Device
	}
	return ""
}

// ifaceOn is the interface that configures a device on a node, as the
// node sees it after overrides.
func (s *State) ifaceOn(device, site, node string) (*model.Interface, string) {
	for _, e := range sortedByName(s.objects[model.KindInterface]) {
		if !model.AppliesTo(e, site, node) {
			continue
		}
		eff, _, err := model.Effective(e, site, node)
		if err != nil {
			continue
		}
		if i := eff.(*model.Interface); i.Enabled && i.Device == device {
			return i, e.GetMeta().ID
		}
	}
	return nil, ""
}

// wifiZone is the zone a network's clients arrive in; empty without one.
func (s *State) wifiZone(n *model.WiFiNetwork, site string) string {
	if i, _ := s.ifaceOn(s.wifiSegment(n), site, n.Scope.Target()); i != nil {
		return i.Zone.ID
	}
	return ""
}

// roamingGateway: when the members' nodes are an HA pair, the pair keeps a
// virtual address on each member's segment, so a client keeps its gateway
// whichever node it is on and whichever node is active (R2).
func (s *State) roamingGateway(g *model.WiFiRoamingGroup, members []*model.WiFiNetwork, site string, add func(model.Entity, string, string, ...any)) {
	for _, e := range sortedByName(s.objects[model.KindHAPair]) {
		p := e.(*model.HAPair)
		if !p.Enabled || p.Scope.Target() != site {
			continue
		}
		pairNodes := map[string]bool{}
		for _, r := range p.Nodes {
			pairNodes[r.ID] = true
		}
		for _, n := range members {
			node := n.Scope.Target()
			if !pairNodes[node] {
				continue
			}
			seg := s.wifiSegment(n)
			_, id := s.ifaceOn(seg, site, node)
			found := false
			for _, in := range p.Instances {
				if in.Interface.ID == id && id != "" {
					found = true
				}
			}
			if !found {
				add(g, "networks", "network %q arrives on %s, where HA pair %q keeps no virtual address: clients would lose their gateway on a move", n.Name, seg, p.Name)
			}
		}
	}
}
