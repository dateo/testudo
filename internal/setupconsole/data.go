// Package setupconsole is the console on an appliance's screen (tty1):
// which port is which, where the Web UI is, a new password for the
// administrator and a new address for a port, without a browser. It is a
// client of the daemon's control socket (cmd/testudo, `testudo console`)
// and of the kernel's view of the ports; packaging/appliance runs it.
package setupconsole

import (
	"encoding/json"
	"fmt"
	"net"
	"net/netip"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

// Call is one request to the daemon's API over the control socket: method,
// path (with /api/v1), a JSON body or nil, the If-Match version or 0, and
// where to decode the answer (nil: dropped).
type Call func(method, path string, body any, ifMatch int64, out any) error

// Port is one Ethernet port: the kernel's view and, when the model has an
// interface on it here, the model's.
type Port struct {
	Device    string
	Link      string // up, down (no carrier), off (not brought up), ...
	SpeedMbps int    // 0 when unknown
	MAC       string
	Addrs     []string // the kernel's addresses with their prefixes

	Iface *Iface // nil: the model has no interface on this port
	Zone  string // the interface's zone's name
	Admin bool   // SSH and the console are reachable on it
}

// Iface is a model interface as the API serves it; Raw is the object for
// writing it back.
type Iface struct {
	ID, Name, Device, Zone, Scope string
	Version                       int64
	Addresses                     []string
	DHCP, Enabled                 bool
	Raw                           map[string]any
}

// Snapshot is what the screen shows.
type Snapshot struct {
	Host   string
	Daemon error // nil: the daemon answered
	// DaemonState is the daemon's unit's state while it does not answer
	// (activating, failed, inactive), "" when unknown; StateMount is the
	// state partition's mount unit's then (the daemon needs it).
	DaemonState, StateMount string
	Ports                   []Port
	Console                 []string // the Web UI's URLs
	// SetupCode is the code the Web UI's sign-in page asks for while the
	// node waits for its first administrator; "" once it has one.
	SetupCode string
	// BreakGlass are the host accounts in AdminGroup.
	BreakGlass []string
	// Uplinks are the ports that take their address by DHCP.
	Uplinks []Uplink
}

// The units the screen asks about while the daemon does not answer.
const (
	DaemonUnit     = "testudo.service"
	StateMountUnit = "var-lib-testudo.mount"
)

// Source gathers a snapshot.
type Source struct {
	Call    Call
	SysNet  string // /sys/class/net
	ProcNet string // /proc/net (default), for the default routes and neighbours
	WebPort int    // the Web UI's port
	Host    func() (string, error)
	Addrs   func(dev string) []string
	// Accounts lists the break-glass accounts; zero: none listed.
	Accounts HostAccounts
	// Unit reports a systemd unit's state (systemctl is-active); nil:
	// not asked.
	Unit func(name string) string
}

// Gather reads the ports and, when the daemon answers, the model.
func (s Source) Gather() Snapshot {
	host := s.Host
	if host == nil {
		host = os.Hostname
	}
	addrs := s.Addrs
	if addrs == nil {
		addrs = kernelAddrs
	}
	var snap Snapshot
	snap.Host, _ = host()
	snap.Ports = s.ports(addrs)
	if s.Accounts.GroupFile != "" {
		snap.BreakGlass = s.Accounts.Members()
	}
	ifs, zones, admin, err := s.model(snap.Host)
	snap.Daemon = err
	if err != nil && s.Unit != nil {
		snap.DaemonState = s.Unit(DaemonUnit)
		snap.StateMount = s.Unit(StateMountUnit)
	}
	if err == nil {
		var st struct {
			Code string `json:"code"`
		}
		if s.Call("GET", "/api/setup", nil, 0, &st) == nil {
			snap.SetupCode = st.Code
		}
	}
	for i := range snap.Ports {
		p := &snap.Ports[i]
		if f, ok := ifs[p.Device]; ok {
			p.Iface = f
			p.Zone = zones[f.Zone]
			p.Admin = admin == nil || admin[f.Zone]
		} else {
			p.Admin = admin == nil
		}
	}
	if err == nil {
		snap.Uplinks = s.uplinks(snap.Ports)
	}
	for _, p := range snap.Ports {
		if !p.Admin || p.Link != "up" {
			continue
		}
		for _, a := range p.Addrs {
			if pf, err := netip.ParsePrefix(a); err == nil && pf.Addr().Is4() {
				snap.Console = append(snap.Console, fmt.Sprintf("https://%s:%d", pf.Addr(), s.WebPort))
			}
		}
	}
	return snap
}

// ports are the devices with hardware behind them, by name.
func (s Source) ports(addrs func(string) []string) []Port {
	ents, _ := os.ReadDir(s.SysNet)
	var out []Port
	for _, e := range ents {
		dir := filepath.Join(s.SysNet, e.Name())
		if _, err := os.Stat(filepath.Join(dir, "device")); err != nil {
			continue // virtual: lo, bridges, tunnels
		}
		if t, _ := os.ReadFile(filepath.Join(dir, "type")); strings.TrimSpace(string(t)) != "1" {
			continue // not Ethernet (ARPHRD_ETHER)
		}
		read := func(f string) string { b, _ := os.ReadFile(filepath.Join(dir, f)); return strings.TrimSpace(string(b)) }
		speed, _ := strconv.Atoi(read("speed"))
		if speed < 0 {
			speed = 0
		}
		link := read("operstate")
		// A port nothing brought up reports "down" with a cable in: it
		// is off, not unplugged.
		if fl, err := strconv.ParseUint(strings.TrimPrefix(read("flags"), "0x"), 16, 32); err == nil && fl&1 == 0 {
			link = "off"
		}
		out = append(out, Port{Device: e.Name(), Link: link, SpeedMbps: speed, MAC: read("address"), Addrs: addrs(e.Name())})
	}
	sort.Slice(out, func(i, j int) bool { return natLess(out[i].Device, out[j].Device) })
	return out
}

// model reads this node's interfaces by device, the zones' names, and the
// zones SSH and the console are reachable from (nil: every zone).
func (s Source) model(host string) (map[string]*Iface, map[string]string, map[string]bool, error) {
	if s.Call == nil {
		return nil, nil, nil, fmt.Errorf("no daemon")
	}
	var nodes []struct {
		ID       string `json:"id"`
		Name     string `json:"name"`
		Hostname string `json:"hostname"`
		Site     string `json:"site"`
	}
	if err := s.Call("GET", "/api/v1/cluster-nodes", nil, 0, &nodes); err != nil {
		return nil, nil, nil, err
	}
	mine := map[string]bool{"global": true}
	for _, n := range nodes {
		if strings.EqualFold(n.Hostname, host) || strings.EqualFold(n.Name, host) {
			mine["node:"+n.ID], mine["site:"+n.Site] = true, true
		}
	}
	var raw []map[string]any
	if err := s.Call("GET", "/api/v1/interfaces", nil, 0, &raw); err != nil {
		return nil, nil, nil, err
	}
	ifs := map[string]*Iface{}
	for _, r := range raw {
		f := &Iface{Raw: r}
		b, _ := json.Marshal(r)
		_ = json.Unmarshal(b, &struct {
			ID        *string   `json:"id"`
			Name      *string   `json:"name"`
			Device    *string   `json:"device"`
			Zone      *string   `json:"zone"`
			Scope     *string   `json:"scope"`
			Version   *int64    `json:"version"`
			Addresses *[]string `json:"addresses"`
			DHCP      *bool     `json:"dhcp"`
			Enabled   *bool     `json:"enabled"`
		}{&f.ID, &f.Name, &f.Device, &f.Zone, &f.Scope, &f.Version, &f.Addresses, &f.DHCP, &f.Enabled})
		if f.Scope == "" {
			f.Scope = "global"
		}
		// This node's own interface wins over a site's or a global one.
		if old, ok := ifs[f.Device]; mine[f.Scope] && (!ok || strings.HasPrefix(f.Scope, "node:") && !strings.HasPrefix(old.Scope, "node:")) {
			ifs[f.Device] = f
		}
	}
	var zl []struct{ ID, Name string }
	if err := s.Call("GET", "/api/v1/zones", nil, 0, &zl); err != nil {
		return nil, nil, nil, err
	}
	zones := map[string]string{}
	for _, z := range zl {
		zones[z.ID] = z.Name
	}
	var pols []struct {
		Scope           string   `json:"scope"`
		ManagementZones []string `json:"management_zones"`
	}
	if err := s.Call("GET", "/api/v1/firewall-policies", nil, 0, &pols); err != nil {
		return nil, nil, nil, err
	}
	// The renderer's rule: the policy's management zones that have an
	// interface here; none: every zone.
	var admin map[string]bool
	for _, p := range pols {
		if !mine[p.Scope] && p.Scope != "" {
			continue
		}
		for _, z := range p.ManagementZones {
			for _, f := range ifs {
				if f.Zone == z && f.Enabled {
					if admin == nil {
						admin = map[string]bool{}
					}
					admin[z] = true
				}
			}
		}
	}
	return ifs, zones, admin, nil
}

func kernelAddrs(dev string) []string {
	i, err := net.InterfaceByName(dev)
	if err != nil {
		return nil
	}
	as, _ := i.Addrs()
	var out []string
	for _, a := range as {
		if n, ok := a.(*net.IPNet); ok && n.IP.To4() != nil {
			out = append(out, a.String())
		}
	}
	return out
}

// natLess orders port2 before port10.
func natLess(a, b string) bool {
	ta, na := splitNum(a)
	tb, nb := splitNum(b)
	if ta != tb {
		return ta < tb
	}
	return na < nb
}

func splitNum(s string) (string, int) {
	i := len(s)
	for i > 0 && s[i-1] >= '0' && s[i-1] <= '9' {
		i--
	}
	n, _ := strconv.Atoi(s[i:])
	return s[:i], n
}
