package engine

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/dateo/testudo/internal/collectors"
	"github.com/dateo/testudo/internal/confstore"
	"github.com/dateo/testudo/internal/model"
	"github.com/dateo/testudo/internal/netops"
)

// The members of a Wi-Fi roaming group tell each other what their access
// points do (docs/decisions/0039-wifi-roaming.md, R4 and R8): each sends the
// other members of its groups, every few seconds and over the cluster's
// member API, its access points' addresses, channels, whether they send,
// their clients and their neighbor reports. Each node then gives its
// hostapd the others as neighbors, counts the clients that move between
// members, and warns when another member's radio stops sending. A member
// hears only about the groups it is in.

const (
	roamTick = 5 * time.Second
	// roamStale is when a member that stopped reporting counts as down.
	roamStale = 20 * time.Second
	// roamWindow: a client seen on one member and then on another within
	// it has roamed.
	roamWindow = 10 * time.Second
	roamKeep   = 200 // roams kept per group
)

// roamAP is one access point of a group as its member reports it.
type roamAP struct {
	Network  string   `json:"network"` // the wifi_network
	Device   string   `json:"device"`
	BSSID    string   `json:"bssid"`
	Channel  int      `json:"channel"`
	Sends    bool     `json:"sends"`
	Stations []string `json:"stations,omitempty"`
	NR       string   `json:"nr,omitempty"` // neighbor report element, hex
}

// roamReport is what a member sends: its node and its access points.
type roamReport struct {
	Node string    `json:"node"` // the cluster_node
	APs  []roamAP  `json:"aps"`
	At   time.Time `json:"-"`
}

// RoamEvent is a client that moved from one member to another.
type RoamEvent struct {
	MAC  string    `json:"mac"`
	From string    `json:"from"` // node names
	To   string    `json:"to"`
	At   time.Time `json:"at"`
}

type roamSeen struct {
	node, group string
	at          time.Time
}

type roamState struct {
	mu        sync.Mutex
	started   time.Time
	local     roamReport
	peers     map[string]roamReport // by cluster member
	where     map[string]roamSeen   // client MAC -> where it was seen last
	roams     map[string][]RoamEvent
	neighbors map[string]string // device -> the list hostapd has
}

// roamGroupsHere are the enabled roaming groups of the node's site that
// have a network on this node.
func roamGroupsHere(st *confstore.State, site, node string) []*model.WiFiRoamingGroup {
	var out []*model.WiFiRoamingGroup
	for _, e := range st.List(model.KindWiFiRoaming) {
		g := e.(*model.WiFiRoamingGroup)
		if !g.Enabled || !model.AppliesTo(g, site, node) {
			continue
		}
		for _, r := range g.Networks {
			if n, ok := st.Get(model.KindWiFiNetwork, r.ID); ok && n.GetMeta().Scope.Target() == node {
				out = append(out, g)
				break
			}
		}
	}
	return out
}

// networkNode is the node of a network.
func networkNode(st *confstore.State, id string) string {
	if n, ok := st.Get(model.KindWiFiNetwork, id); ok {
		return n.GetMeta().Scope.Target()
	}
	return ""
}

// memberOf is the cluster member of a cluster_node, or "".
func (e *Engine) memberOf(st *confstore.State, nodeID string) string {
	mgr := e.cluster.mgr
	if mgr == nil || mgr.Node() == nil {
		return ""
	}
	obj, ok := st.Get(model.KindClusterNode, nodeID)
	if !ok {
		return ""
	}
	n := obj.(*model.ClusterNode)
	for id := range mgr.Node().State().Members {
		if strings.EqualFold(id, n.Name) || strings.EqualFold(id, n.Hostname) {
			return id
		}
	}
	return ""
}

// localRoamAPs are this node's access points of its groups, from the
// Wi-Fi stage's result and the collector's view of the devices.
func (e *Engine) localRoamAPs(st *confstore.State, site, node string, groups []*model.WiFiRoamingGroup) []roamAP {
	if e.conf.wifi == nil {
		return nil
	}
	res := e.conf.wifi.Applied()
	if res == nil {
		return nil
	}
	fast := map[string]bool{}
	in := map[string]bool{}
	for _, g := range groups {
		for _, r := range g.Networks {
			in[r.ID] = true
			fast[r.ID] = !g.NoFastRoaming
		}
	}
	snaps := map[string]int{}
	var list []collectors.WiFiSnapshot
	if e.wifi != nil {
		list = e.wifi.Snapshot()
	}
	for i, s := range list {
		if s.AP {
			snaps[s.Iface] = i
		}
	}
	var out []roamAP
	for _, r := range res.Radios {
		for _, b := range r.BSS {
			if !in[b.Network] {
				continue
			}
			ap := roamAP{Network: b.Network, Device: b.Device}
			ne, ok := st.Get(model.KindWiFiNetwork, b.Network)
			if !ok {
				continue
			}
			re, ok := st.Get(model.KindWiFiRadio, ne.(*model.WiFiNetwork).Radio.ID)
			if !ok {
				continue
			}
			eff, _, err := model.Effective(re, site, node)
			if err != nil {
				continue
			}
			radio := eff.(*model.WiFiRadio)
			ap.Channel = radio.Channel
			if i, ok := snaps[b.Device]; ok {
				s := list[i]
				ap.BSSID = strings.ToLower(s.HWAddr)
				ap.Sends = time.Since(s.Updated) < roamStale
				for _, sta := range s.Stations {
					ap.Stations = append(ap.Stations, strings.ToLower(sta.MAC))
				}
				sort.Strings(ap.Stations)
			}
			if ap.BSSID != "" {
				ap.NR = netops.NeighborReport(ap.BSSID, radio.Band, radio.Channel, radio.Width, radio.Standard, fast[b.Network])
			}
			out = append(out, ap)
		}
	}
	return out
}

// roamLoop runs the exchange while the engine runs.
func (e *Engine) roamLoop(ctx context.Context) {
	e.roamInit(time.Now())
	e.wg.Add(1)
	go func() {
		defer e.wg.Done()
		tick := time.NewTicker(roamTick)
		defer tick.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-tick.C:
				e.roamRound(ctx)
			}
		}
	}()
}

func (e *Engine) roamInit(now time.Time) {
	e.roam.mu.Lock()
	e.roam.started = now
	e.roam.peers, e.roam.where = map[string]roamReport{}, map[string]roamSeen{}
	e.roam.roams, e.roam.neighbors = map[string][]RoamEvent{}, map[string]string{}
	e.roam.mu.Unlock()
}

// roamRound is one round: report, send, look.
func (e *Engine) roamRound(ctx context.Context) {
	if e.conf.store == nil {
		return
	}
	st := e.conf.store.Current()
	site, node := e.locate(st)
	groups := roamGroupsHere(st, site, node)
	now := time.Now()
	local := roamReport{Node: node, At: now}
	if len(groups) > 0 {
		local.APs = e.localRoamAPs(st, site, node, groups)
	}
	e.roam.mu.Lock()
	e.roam.local = local
	e.roam.mu.Unlock()
	if len(groups) == 0 {
		e.syncNeighbors(st, nil, nil)
		return
	}
	// Each other member gets the access points of the groups it shares.
	share := map[string]map[string]bool{} // member -> networks of ours it may know
	for _, g := range groups {
		var ours []string
		var others []string
		for _, r := range g.Networks {
			if n := networkNode(st, r.ID); n == node {
				ours = append(ours, r.ID)
			} else if n != "" {
				others = append(others, n)
			}
		}
		for _, n := range others {
			if m := e.memberOf(st, n); m != "" {
				if share[m] == nil {
					share[m] = map[string]bool{}
				}
				for _, id := range ours {
					share[m][id] = true
				}
			}
		}
	}
	if mgr := e.cluster.mgr; mgr != nil {
		var wg sync.WaitGroup
		for m, nets := range share {
			out := roamReport{Node: node}
			for _, ap := range local.APs {
				if nets[ap.Network] {
					out.APs = append(out.APs, ap)
				}
			}
			wg.Add(1)
			go func() {
				defer wg.Done()
				cctx, cancel := context.WithTimeout(ctx, 3*time.Second)
				defer cancel()
				_ = mgr.SendTo(cctx, m, "/cluster/v1/wifi-roaming", out)
			}()
		}
		wg.Wait()
	}
	e.roamObserve(st, groups, now)
}

// peerWiFiRoaming takes another member's report. Only what that member may
// say is kept: access points of its own networks, in groups this node is
// in too.
func (e *Engine) peerWiFiRoaming(from string, body []byte) error {
	if e.conf.store == nil {
		return errors.New("no configuration")
	}
	var rep roamReport
	if err := json.Unmarshal(body, &rep); err != nil {
		return err
	}
	st := e.conf.store.Current()
	sender := clusterNodeFor(st, from)
	if sender == nil || sender.ID != rep.Node {
		return fmt.Errorf("%s does not speak for node %s", from, rep.Node)
	}
	site, node := e.locate(st)
	mayKnow := map[string]bool{}
	for _, g := range roamGroupsHere(st, site, node) {
		for _, r := range g.Networks {
			if networkNode(st, r.ID) == sender.ID {
				mayKnow[r.ID] = true
			}
		}
	}
	kept := roamReport{Node: rep.Node, At: time.Now()}
	for _, ap := range rep.APs {
		if !mayKnow[ap.Network] || len(kept.APs) >= model.MaxRoamingMembers*4 {
			continue
		}
		if m, err := net.ParseMAC(ap.BSSID); ap.BSSID != "" && (err != nil || len(m) != 6) {
			continue
		}
		if _, err := hex.DecodeString(ap.NR); err != nil || len(ap.NR) > 512 {
			ap.NR = ""
		}
		var stations []string
		for _, s := range ap.Stations {
			if m, err := net.ParseMAC(s); err == nil && len(m) == 6 && len(stations) < 2048 {
				stations = append(stations, m.String())
			}
		}
		ap.Stations = stations
		kept.APs = append(kept.APs, ap)
	}
	e.roam.mu.Lock()
	if e.roam.peers == nil {
		e.roam.peers = map[string]roamReport{}
	}
	e.roam.peers[from] = kept
	e.roam.mu.Unlock()
	return nil
}

// roamObserve counts the roams and gives hostapd its neighbors.
func (e *Engine) roamObserve(st *confstore.State, groups []*model.WiFiRoamingGroup, now time.Time) {
	groupOf := map[string]string{}
	for _, g := range groups {
		for _, r := range g.Networks {
			groupOf[r.ID] = g.ID
		}
	}
	e.roam.mu.Lock()
	reports := []roamReport{e.roam.local}
	for m, r := range e.roam.peers {
		if now.Sub(r.At) > roamStale {
			delete(e.roam.peers, m)
			continue
		}
		reports = append(reports, r)
	}
	// The latest sighting of each client.
	type sight struct {
		node, group string
		at          time.Time
	}
	cur := map[string]sight{}
	for _, r := range reports {
		for _, ap := range r.APs {
			g := groupOf[ap.Network]
			if g == "" {
				continue
			}
			for _, mac := range ap.Stations {
				if c, ok := cur[mac]; !ok || r.At.After(c.at) {
					cur[mac] = sight{r.Node, g, r.At}
				}
			}
		}
	}
	for mac, s := range cur {
		if was, ok := e.roam.where[mac]; ok && was.node != s.node && was.group == s.group && s.at.Sub(was.at) <= roamWindow {
			ev := RoamEvent{MAC: mac, From: nodeName(st, was.node), To: nodeName(st, s.node), At: s.at}
			list := append(e.roam.roams[s.group], ev)
			if len(list) > roamKeep {
				list = list[len(list)-roamKeep:]
			}
			e.roam.roams[s.group] = list
		}
		e.roam.where[mac] = roamSeen{node: s.node, group: s.group, at: s.at}
	}
	for mac, w := range e.roam.where {
		if now.Sub(w.at) > 10*time.Minute {
			delete(e.roam.where, mac)
		}
	}
	peers := reports[1:]
	local := reports[0]
	e.roam.mu.Unlock()
	e.syncNeighbors(st, groups, append([]roamReport{local}, peers...))
}

func nodeName(st *confstore.State, id string) string {
	if n, ok := st.Get(model.KindClusterNode, id); ok {
		return n.GetMeta().Name
	}
	return id
}

// syncNeighbors gives each of this node's access points of a group with
// neighbor reports the group's other access points, through the
// privileged side, when the list changed.
func (e *Engine) syncNeighbors(st *confstore.State, groups []*model.WiFiRoamingGroup, reports []roamReport) {
	want := wantNeighbors(st, groups, reports)
	w := e.netops
	e.roam.mu.Lock()
	defer e.roam.mu.Unlock()
	if e.roam.neighbors == nil {
		e.roam.neighbors = map[string]string{}
	}
	// Devices that had neighbors and have none to want now are emptied.
	for dev := range e.roam.neighbors {
		if _, ok := want[dev]; !ok {
			want[dev] = nil
		}
	}
	for dev, list := range want {
		key, _ := json.Marshal(list)
		if e.roam.neighbors[dev] == string(key) {
			continue
		}
		if w == nil || !w.AllowWrites {
			continue
		}
		if err := w.WithActor("system").SetHostapdNeighbors(netops.HostapdNeighbors{Device: dev, Neighbors: list}); err != nil {
			log.Printf("wifi roaming: neighbors of %s: %v", dev, err)
			delete(e.roam.neighbors, dev)
			continue
		}
		if len(list) == 0 {
			delete(e.roam.neighbors, dev)
		} else {
			e.roam.neighbors[dev] = string(key)
		}
	}
}

// wantNeighbors is each local access point's neighbors: the group's other
// members' access points that send. reports[0] is this node's.
func wantNeighbors(st *confstore.State, groups []*model.WiFiRoamingGroup, reports []roamReport) map[string][]netops.HostapdNeighbor {
	want := map[string][]netops.HostapdNeighbor{} // device -> neighbors
	if len(reports) > 0 {
		local := reports[0]
		for _, g := range groups {
			if g.NoNeighborReports {
				continue
			}
			in := map[string]bool{}
			for _, r := range g.Networks {
				in[r.ID] = true
			}
			var others []netops.HostapdNeighbor
			for _, r := range reports[1:] {
				for _, ap := range r.APs {
					if in[ap.Network] && ap.Sends && ap.BSSID != "" && ap.NR != "" {
						if n, ok := st.Get(model.KindWiFiNetwork, ap.Network); ok {
							others = append(others, netops.HostapdNeighbor{BSSID: ap.BSSID, SSID: hex.EncodeToString([]byte(n.(*model.WiFiNetwork).SSID)), NR: ap.NR})
						}
					}
				}
			}
			sort.Slice(others, func(i, j int) bool { return others[i].BSSID < others[j].BSSID })
			for _, ap := range local.APs {
				if in[ap.Network] && ap.Sends {
					want[ap.Device] = others
				}
			}
		}
	}
	return want
}

// roamHealth is what the Wi-Fi entry in Health says about the other
// members: a member whose radio does not send, or that stopped reporting,
// while this node's sends (R8). Empty when all is well, or in the first
// moments after a start.
func (e *Engine) roamHealth(st *confstore.State, site, node string, now time.Time) string {
	e.roam.mu.Lock()
	defer e.roam.mu.Unlock()
	if e.roam.started.IsZero() || now.Sub(e.roam.started) < roamStale+roamTick {
		return ""
	}
	sending := map[string]bool{}
	for _, ap := range e.roam.local.APs {
		sending[ap.Network] = ap.Sends
	}
	byNode := map[string]roamReport{}
	for _, r := range e.roam.peers {
		if now.Sub(r.At) <= roamStale {
			byNode[r.Node] = r
		}
	}
	var bad []string
	for _, g := range roamGroupsHere(st, site, node) {
		ourUp := false
		for _, r := range g.Networks {
			if networkNode(st, r.ID) == node && sending[r.ID] {
				ourUp = true
			}
		}
		if !ourUp {
			continue // the node's own entry says so
		}
		for _, r := range g.Networks {
			ne, ok := st.Get(model.KindWiFiNetwork, r.ID)
			if !ok || ne.GetMeta().Scope.Target() == node || !ne.(*model.WiFiNetwork).Enabled {
				continue
			}
			other := ne.GetMeta().Scope.Target()
			rep, ok := byNode[other]
			if !ok {
				bad = append(bad, fmt.Sprintf("roaming group %q: %s does not report (down or unreachable)", g.Name, nodeName(st, other)))
				continue
			}
			up := false
			for _, ap := range rep.APs {
				if ap.Network == r.ID && ap.Sends {
					up = true
				}
			}
			if !up {
				bad = append(bad, fmt.Sprintf("roaming group %q: the radio of %s does not send", g.Name, nodeName(st, other)))
			}
		}
	}
	slices.Sort(bad)
	return strings.Join(slices.Compact(bad), "; ")
}

// RoamMember is one member of a group as the console shows it.
type RoamMember struct {
	Node     string    `json:"node"`
	Network  string    `json:"network"`
	BSSID    string    `json:"bssid,omitempty"`
	Channel  int       `json:"channel,omitempty"`
	Sends    bool      `json:"sends"`
	Clients  int       `json:"clients"`
	Reported time.Time `json:"reported,omitzero"`
}

// RoamGroupStatus is a roaming group now: its members and its roams.
type RoamGroupStatus struct {
	ID       string       `json:"id"`
	Name     string       `json:"name"`
	Members  []RoamMember `json:"members"`
	LastHour int          `json:"roams_last_hour"`
	Recent   []RoamEvent  `json:"recent,omitempty"`
}

// WiFiRoaming is the state of this node's roaming groups.
func (e *Engine) WiFiRoaming() []RoamGroupStatus {
	if e.conf.store == nil {
		return nil
	}
	st := e.conf.store.Current()
	site, node := e.locate(st)
	now := time.Now()
	e.roam.mu.Lock()
	defer e.roam.mu.Unlock()
	reports := map[string]roamReport{node: e.roam.local}
	for _, r := range e.roam.peers {
		if now.Sub(r.At) <= roamStale {
			reports[r.Node] = r
		}
	}
	var out []RoamGroupStatus
	for _, g := range roamGroupsHere(st, site, node) {
		gs := RoamGroupStatus{ID: g.ID, Name: g.Name}
		for _, r := range g.Networks {
			ne, ok := st.Get(model.KindWiFiNetwork, r.ID)
			if !ok {
				continue
			}
			n := ne.GetMeta().Scope.Target()
			m := RoamMember{Node: nodeName(st, n), Network: ne.GetMeta().Name}
			if rep, ok := reports[n]; ok {
				m.Reported = rep.At
				for _, ap := range rep.APs {
					if ap.Network == r.ID {
						m.BSSID, m.Channel, m.Sends, m.Clients = ap.BSSID, ap.Channel, ap.Sends, len(ap.Stations)
					}
				}
			}
			gs.Members = append(gs.Members, m)
		}
		for _, ev := range e.roam.roams[g.ID] {
			if now.Sub(ev.At) <= time.Hour {
				gs.LastHour++
			}
		}
		recent := e.roam.roams[g.ID]
		if len(recent) > 20 {
			recent = recent[len(recent)-20:]
		}
		gs.Recent = slices.Clone(recent)
		slices.Reverse(gs.Recent)
		out = append(out, gs)
	}
	return out
}
