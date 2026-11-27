package topograph

import (
	"context"
	"fmt"
	"os"
	"sort"
	"time"

	"github.com/noahzmr/testudo/internal/confstore"
	"github.com/noahzmr/testudo/internal/infra"
	"github.com/noahzmr/testudo/internal/model"
)

// The drafts' scenarios (ADR T9 in docs/development/design-system/topology), as content of
// the data model: model objects, checked by the store like any write, and
// the observed records (devices, the LLDP map, the live figures). The
// console started with --topology-fixtures answers ?fixture=<name> from
// them, through the same builders as live data; the tests use them too.

// Scenarios names the fixtures. The perf-* ones are the sizes of the
// topology's performance profile (docs/references/audits/topology-performance-profile.md): a small
// site, a normal one and one at scale.
var Scenarios = []string{"logical", "physical", "scale", "perf-small", "perf-normal", "perf-scale"}

// Scenario is one fixture: the model and what is observed.
type Scenario struct {
	Store    *confstore.Store
	Observed Observed
	dir      string
}

// Close removes the scenario's store.
func (s *Scenario) Close() {
	if s.Store != nil {
		s.Store.Close()
	}
	if s.dir != "" {
		os.RemoveAll(s.dir)
	}
}

// Graph builds the scenario's graph of a view.
func (s *Scenario) Graph(view string) Graph {
	var g Graph
	switch view {
	case "physical":
		g = Physical(s.Store.Current(), s.Observed)
	case "sites":
		g = Sites(s.Store.Current(), s.Observed)
	default:
		g = Logical(s.Store.Current(), s.Observed)
	}
	return g
}

func fid(n int) string { return fmt.Sprintf("00000000-0000-4000-9000-%012d", n) }

// Load makes a scenario's store in a temporary directory.
func Load(name string) (*Scenario, error) {
	dir, err := os.MkdirTemp("", "topograph-fixture-")
	if err != nil {
		return nil, err
	}
	st, err := confstore.Open(dir)
	if err != nil {
		os.RemoveAll(dir)
		return nil, err
	}
	s := &Scenario{Store: st, dir: dir}
	add := func(es ...model.Entity) error {
		for _, e := range es {
			if _, err := st.Create(context.Background(), "fixture", e); err != nil {
				return fmt.Errorf("%s %q: %w", e.Kind(), e.GetMeta().Name, err)
			}
		}
		return nil
	}
	now := time.Date(2026, 11, 24, 14, 6, 12, 0, time.UTC)
	s.Observed = Observed{Now: now, UpdatedAt: now, IfaceMbps: map[string]float64{}, IfaceUp: map[string]bool{}, Gateways: map[string]Health{},
		Tunnels: map[string]Health{}, HAInSync: map[string]bool{}, Segments: map[string]int{}, Unreachable: map[string]bool{}}
	switch name {
	case "logical", "physical", "scale":
		err = logicalModel(add, &s.Observed, now)
		if err == nil && name != "logical" {
			err = physicalObserved(&s.Observed, name == "scale", now)
		}
	case "perf-small", "perf-normal", "perf-scale":
		err = logicalModel(add, &s.Observed, now)
		if err == nil {
			perfObserved(&s.Observed, perfSizes[name])
		}
	default:
		err = fmt.Errorf("no fixture %q", name)
	}
	if err != nil {
		s.Close()
		return nil, err
	}
	return s, nil
}

// logicalModel is Topology-Logical's site: two WANs (one with 4% loss), an
// HA pair, five zones with their segments, three sites with one tunnel
// down, and an IPsec tunnel to a cloud.
func logicalModel(add func(...model.Entity) error, ob *Observed, now time.Time) error {
	m := func(n int, name string) model.Meta { return model.Meta{ID: fid(n), Name: name} }
	ref := func(n int) string { return fid(n) }
	fra, muc, ham := m(1, "frankfurt"), m(2, "munich"), m(3, "hamburg")
	if err := add(&model.Site{Meta: fra, Location: "Frankfurt"}, &model.Site{Meta: muc, Location: "Munich"}, &model.Site{Meta: ham, Location: "Hamburg"}); err != nil {
		return err
	}
	site := model.Ref[model.Site]{ID: fra.ID}
	if err := add(&model.ClusterNode{Meta: m(10, "fw-fra-01"), Site: site, Hostname: "fw-fra-01", Address: "10.0.0.1", SyncAddress: "10.0.0.11"},
		&model.ClusterNode{Meta: m(11, "fw-fra-02"), Site: site, Hostname: "fw-fra-02", Address: "10.0.0.2", SyncAddress: "10.0.0.12"},
		&model.ClusterNode{Meta: m(12, "fw-muc-01"), Site: model.Ref[model.Site]{ID: muc.ID}, Hostname: "fw-muc-01", Address: "10.1.0.1"},
		&model.ClusterNode{Meta: m(13, "fw-ham-01"), Site: model.Ref[model.Site]{ID: ham.ID}, Hostname: "fw-ham-01", Address: "10.2.0.1"}); err != nil {
		return err
	}
	zones := []struct {
		n    int
		name string
	}{{20, "internet"}, {21, "clients"}, {22, "servers"}, {23, "dmz"}, {24, "guests"}, {25, "mgmt"}}
	for _, z := range zones {
		if err := add(&model.Zone{Meta: m(z.n, z.name), DefaultAction: "drop"}); err != nil {
			return err
		}
	}
	z := func(n int) model.Ref[model.Zone] { return model.Ref[model.Zone]{ID: ref(n)} }
	atSite := func(meta model.Meta) model.Meta { meta.Scope = model.SiteScope(fra.ID); return meta }
	atNode := func(meta model.Meta) model.Meta { meta.Scope = model.NodeScope(ref(10)); return meta }
	ifs := []*model.Interface{
		{Meta: atSite(m(30, "wan1")), Device: "eth0", Zone: z(20), Addresses: []string{"198.51.100.2/24"}, Enabled: true},
		{Meta: atSite(m(31, "wan2")), Device: "eth1", Zone: z(20), Addresses: []string{"203.0.113.2/24"}, Enabled: true},
		{Meta: atSite(m(32, "clients-20")), Device: "eth3.20", Zone: z(21), Addresses: []string{"10.20.0.1/24"}, Enabled: true},
		{Meta: atSite(m(33, "clients-30")), Device: "eth3.30", Zone: z(21), Addresses: []string{"10.30.0.1/24"}, Enabled: true},
		{Meta: atSite(m(34, "servers")), Device: "eth1.10", Zone: z(22), Addresses: []string{"10.10.0.1/24"}, Enabled: true},
		{Meta: atSite(m(35, "dmz")), Device: "eth4", Zone: z(23), Addresses: []string{"10.50.0.1/24"}, Enabled: true},
		{Meta: atSite(m(36, "guest-wifi")), Device: "eth3.99", Zone: z(24), Addresses: []string{"10.99.0.1/22"}, Enabled: true},
		{Meta: atSite(m(37, "network-devices")), Device: "eth7", Zone: z(25), Addresses: []string{"10.0.0.254/24"}, Enabled: true},
	}
	for _, i := range ifs {
		if err := add(i); err != nil {
			return err
		}
	}
	if err := add(&model.Gateway{Meta: atSite(m(40, "WAN-1")), Enabled: true, Interface: model.Ref[model.Interface]{ID: ref(30)}, Address: "198.51.100.1", Monitor: "198.51.100.1"},
		&model.Gateway{Meta: atSite(m(41, "WAN-2")), Enabled: true, Interface: model.Ref[model.Interface]{ID: ref(31)}, Address: "203.0.113.1", Monitor: "203.0.113.1"},
		&model.HAPair{Meta: atSite(m(42, "fra")), Enabled: true, Nodes: []model.Ref[model.ClusterNode]{{ID: ref(10)}, {ID: ref(11)}},
			Instances:     []model.VRRPInstance{{Interface: model.Ref[model.Interface]{ID: ref(32)}, VRID: 20, VirtualIPs: []string{"10.20.0.254/24"}}},
			SyncInterface: model.Ref[model.Interface]{ID: ref(37)}},
		// The cloud VPN of the draft's sites column; its key is a credential
		// (the value itself lives in the secret store, never in the model).
		&model.Credential{Meta: m(44, "aws-vpn-psk"), Type: "psk", ValueSet: true},
		&model.IPsecTunnel{Meta: atNode(m(43, "aws-eu-central-1")), Enabled: true, Device: "ipsec0", InterfaceID: 1, RemoteAddress: "3.120.181.40",
			RemoteNetworks: []string{"172.31.0.0/16"}, Credential: model.Ref[model.Credential]{ID: ref(44)}},
		&model.Host{Meta: m(50, "web-01"), Addresses: []string{"10.50.0.15"}},
		&model.Host{Meta: m(51, "mail-01"), Addresses: []string{"10.50.0.25"}},
	); err != nil {
		return err
	}
	ob.SiteID, ob.NodeID, ob.Hostname = fra.ID, ref(10), "fw-fra-01"
	ob.Gateways[ref(40)] = Health{LatencyMs: 9, Provider: "Telekom"}
	ob.Gateways[ref(41)] = Health{LatencyMs: 31, LossPct: 4, Provider: "Vodafone"}
	ob.HAInSync[ref(42)] = true
	ob.Tunnels[muc.ID] = Health{Down: true, Since: now.Add(-74 * time.Minute)}
	ob.Tunnels[ham.ID] = Health{LatencyMs: 14}
	ob.Tunnels[ref(43)] = Health{LatencyMs: 9}
	for dev, v := range map[string]float64{"eth0": 1000, "eth1": 500, "eth3.20": 640, "eth3.30": 120, "eth1.10": 210, "eth4": 90, "eth3.99": 40, "eth7": 4} {
		ob.IfaceMbps[dev] = v
		ob.IfaceUp[dev] = true
	}
	for dev, n := range map[string]int{"eth3.20": 142, "eth3.30": 61, "eth1.10": 34, "eth3.99": 55, "eth7": 38} {
		ob.Segments[dev] = n
	}
	return nil
}

// physicalObserved is Topology-Physical's (or, with scale, Topology-
// Scale's) network as LLDP reports it: the HA pair, a core, access switches
// on floors of buildings, one uplink down with the spanning tree's backup,
// a device without SNMP, access points and clients.
func physicalObserved(ob *Observed, scale bool, now time.Time) error {
	var devs []infra.Device
	m := infra.Map{Devices: []infra.Node{}, Links: []infra.Link{}, Hosts: []infra.Host{}}
	node := func(id, name, class, model, loc string, polled bool, ports, up int) {
		m.Devices = append(m.Devices, infra.Node{ID: id, Name: name, Class: class, Model: model, Polled: polled, Ports: ports, PortsUp: up, Address: "10.0.0." + fmt.Sprint(len(m.Devices)+10)})
		d := infra.Device{ID: id, System: infra.System{Name: name, Location: loc}, ChassisID: id}
		if class == "firewall" {
			d.Profile = "local"
		}
		devs = append(devs, d)
	}
	link := func(a, ap, b, bp string, speed uint64, down, blocked bool) {
		m.Links = append(m.Links, infra.Link{A: a, APort: ap, B: b, BPort: bp, Source: "lldp", Both: true, SpeedMbps: speed, Down: down, Blocked: blocked})
	}
	node("fw-fra-01", "fw-fra-01", "firewall", "Testudo", "", true, 0, 0)
	node("fw-fra-02", "fw-fra-02", "firewall", "Testudo", "", true, 0, 0)
	node("sw-core-01", "sw-core-01", "switch", "C9300 · stack of 2", "Building B / Floor 0 / Server room", true, 48, 40)
	link("fw-fra-01", "eth2", "sw-core-01", "Te1/1/1", 10000, false, false)
	link("fw-fra-02", "eth2", "sw-core-01", "Te2/1/1", 10000, false, false)
	type sw struct {
		id, building, floor string
		aps, clients        int
	}
	var sws []sw
	if !scale {
		sws = []sw{{"sw-floor1", "Building B", "Floor 1", 6, 58}, {"sw-floor2", "Building B", "Floor 2", 4, 46}, {"sw-floor3", "Building B", "Floor 3", 7, 71},
			{"sw-dc-01", "Building B", "Floor 0", 0, 34}}
	} else {
		// Three buildings: 40 switches, 400 clients.
		for b, bname := range []string{"Building A", "Building B", "Data centre"} {
			floors := []int{4, 3, 1}[b]
			per := []int{3, 5, 4}[b]
			for f := 1; f <= floors; f++ {
				for k := 1; k <= per; k++ {
					if len(sws) >= 40 {
						break
					}
					id := fmt.Sprintf("sw-%c-floor%d-%d", 'a'+b, f, k)
					sws = append(sws, sw{id, bname, fmt.Sprintf("Floor %d", f), 1, 10})
				}
			}
		}
		for len(sws) < 40 {
			sws = append(sws, sw{fmt.Sprintf("sw-c-rack-%d", len(sws)), "Data centre", "Floor 1", 0, 10})
		}
	}
	for i, s := range sws {
		node(s.id, s.id, "switch", "2930F", s.building+" / "+s.floor+" / IDF", true, 52, 38)
		link("sw-core-01", fmt.Sprintf("Te1/1/%d", i+3), s.id, "Gi1/0/49", 1000, !scale && s.id == "sw-floor2", false)
		for a := 1; a <= s.aps; a++ {
			ap := fmt.Sprintf("ap-%s-%d", s.id, a)
			node(ap, ap, "access-point", "U6-Pro", "", true, 1, 1)
			link(s.id, fmt.Sprintf("Gi1/0/%d", a), ap, "eth0", 1000, false, false)
		}
		for c := 1; c <= s.clients; c++ {
			mac := fmt.Sprintf("02:00:%02x:%02x:00:%02x", i/256, i%256, c)
			m.Hosts = append(m.Hosts, infra.Host{MAC: mac, IP: fmt.Sprintf("10.%d.%d.%d", 30+i/200, i%200, c+10), Device: s.id, Port: fmt.Sprintf("Gi1/0/%d", c+10)})
		}
	}
	if !scale {
		// sw-floor2's uplink is down; the spanning tree unblocked its link
		// to sw-floor1, the backup path.
		link("sw-floor1", "Gi1/0/47", "sw-floor2", "Gi1/0/50", 1000, false, false)
		// A lab switch nobody gave SNMP to, named by the core only.
		node("sw-lab-01", "sw-lab-01", "switch", "", "", false, 0, 0)
		link("sw-core-01", "Gi1/0/30", "sw-lab-01", "", 1000, false, false)
	} else {
		// The searched client of Topology-Scale.
		m.Hosts = append(m.Hosts, infra.Host{MAC: "3c:7c:3f:12:9a:01", IP: "10.30.0.41", Device: "sw-b-floor1-1", Port: "Gi1/0/14", VLAN: 30})
	}
	sort.Slice(m.Devices, func(i, j int) bool { return m.Devices[i].ID < m.Devices[j].ID })
	ob.Devices, ob.Map = devs, m
	return nil
}

// perfSize is one size of the performance profile: access switches per
// building and floor, access points and clients on each.
type perfSize struct {
	buildings   []string
	floors      []int // per building
	perFloor    []int // access switches per floor, per building
	aps         int   // per access switch
	clients     int   // over all access switches
	maxSwitches int   // access switches, the core not counted
}

// perfSizes: small is ten network devices (a core, three access switches,
// six access points) behind the firewall pair; normal is five switches (a core and four
// access switches), forty access points and 400 clients; scale is forty
// switches (a core and 39 access switches) in three buildings with 2,000
// clients.
var perfSizes = map[string]perfSize{
	"perf-small":  {buildings: []string{"Building A"}, floors: []int{3}, perFloor: []int{1}, aps: 2, clients: 45, maxSwitches: 3},
	"perf-normal": {buildings: []string{"Building A"}, floors: []int{4}, perFloor: []int{1}, aps: 10, clients: 400, maxSwitches: 4},
	"perf-scale":  {buildings: []string{"Building A", "Building B", "Data centre"}, floors: []int{4, 3, 1}, perFloor: []int{4, 5, 6}, aps: 2, clients: 2000, maxSwitches: 39},
}

// perfObserved is physicalObserved at the profile's sizes: the HA pair, a
// core and the access switches, each with its access points and clients.
func perfObserved(ob *Observed, sz perfSize) {
	var devs []infra.Device
	m := infra.Map{Devices: []infra.Node{}, Links: []infra.Link{}, Hosts: []infra.Host{}}
	node := func(id, class, mdl, loc string, ports, up int) {
		m.Devices = append(m.Devices, infra.Node{ID: id, Name: id, Class: class, Model: mdl, Polled: true, Ports: ports, PortsUp: up, Address: fmt.Sprintf("10.0.%d.%d", len(m.Devices)/200, len(m.Devices)%200+10)})
		d := infra.Device{ID: id, System: infra.System{Name: id, Location: loc}, ChassisID: id}
		if class == "firewall" {
			d.Profile = "local"
		}
		devs = append(devs, d)
	}
	link := func(a, ap, b, bp string, speed uint64) {
		m.Links = append(m.Links, infra.Link{A: a, APort: ap, B: b, BPort: bp, Source: "lldp", Both: true, SpeedMbps: speed})
	}
	node("fw-fra-01", "firewall", "Testudo", "", 0, 0)
	node("fw-fra-02", "firewall", "Testudo", "", 0, 0)
	node("sw-core-01", "switch", "C9500", "Data centre / Floor 0 / Core", 48, 44)
	link("fw-fra-01", "eth2", "sw-core-01", "Te1/1/1", 10000)
	link("fw-fra-02", "eth2", "sw-core-01", "Te2/1/1", 10000)
	type sw struct{ id, building, floor string }
	var sws []sw
	for b, bname := range sz.buildings {
		for f := 1; f <= sz.floors[b]; f++ {
			for k := 1; k <= sz.perFloor[b] && len(sws) < sz.maxSwitches; k++ {
				sws = append(sws, sw{fmt.Sprintf("sw-%c-floor%d-%d", 'a'+b, f, k), bname, fmt.Sprintf("Floor %d", f)})
			}
		}
	}
	last := sz.buildings[len(sz.buildings)-1]
	for len(sws) < sz.maxSwitches {
		sws = append(sws, sw{fmt.Sprintf("sw-rack-%d", len(sws)), last, "Floor 1"})
	}
	total := 0
	for i, s := range sws {
		node(s.id, "switch", "2930F", s.building+" / "+s.floor+" / IDF", 52, 38)
		link("sw-core-01", fmt.Sprintf("Te1/1/%d", i+3), s.id, "Gi1/0/49", 1000)
		for a := 1; a <= sz.aps; a++ {
			ap := fmt.Sprintf("ap-%s-%d", s.id, a)
			node(ap, "access-point", "U6-Pro", "", 1, 1)
			link(s.id, fmt.Sprintf("Gi1/0/%d", a), ap, "eth0", 1000)
		}
		n := (sz.clients - total) / (len(sws) - i)
		for c := 1; c <= n; c++ {
			m.Hosts = append(m.Hosts, infra.Host{MAC: fmt.Sprintf("02:00:%02x:%02x:%02x:%02x", i/256, i%256, c/256, c%256),
				IP: fmt.Sprintf("10.%d.%d.%d", 30+i/200, i%200, c%240+10), Device: s.id, Port: fmt.Sprintf("Gi1/0/%d", c%40+5)})
		}
		total += n
	}
	sort.Slice(m.Devices, func(i, j int) bool { return m.Devices[i].ID < m.Devices[j].ID })
	ob.Devices, ob.Map = devs, m
}
