package setupconsole

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
)

// fakeAPI answers GETs from fixtures and records every write.
type fakeAPI struct {
	get    map[string]any
	writes []string
	bodies map[string]any
	fail   string // a path prefix whose writes fail
}

func (f *fakeAPI) call(method, path string, body any, ifMatch int64, out any) error {
	if method == "GET" {
		v, ok := f.get[path]
		if !ok {
			return fmt.Errorf("no fixture for %s", path)
		}
		b, _ := json.Marshal(v)
		return json.Unmarshal(b, out)
	}
	f.writes = append(f.writes, fmt.Sprintf("%s %s %d", method, path, ifMatch))
	if f.bodies == nil {
		f.bodies = map[string]any{}
	}
	f.bodies[method+" "+path] = body
	if f.fail != "" && strings.HasPrefix(path, f.fail) {
		return errors.New("refused")
	}
	if out != nil {
		b, _ := json.Marshal(map[string]any{"id": "new-id"})
		return json.Unmarshal(b, out)
	}
	return nil
}

const (
	nodeID = "00000000-0000-4000-8000-000000000001"
	lanZ   = "00000000-0000-4000-8000-000000000002"
	wanZ   = "00000000-0000-4000-8000-000000000003"
)

func factoryAPI() *fakeAPI {
	return &fakeAPI{get: map[string]any{
		"/api/v1/cluster-nodes": []any{map[string]any{"id": nodeID, "name": "testudo", "hostname": "testudo", "site": "s1"}},
		"/api/v1/interfaces": []any{
			map[string]any{"id": "if-wan", "name": "wan", "device": "port1", "zone": wanZ, "scope": "node:" + nodeID, "version": 3, "dhcp": true, "enabled": true},
			map[string]any{"id": "if-lan", "name": "lan", "device": "port2", "zone": lanZ, "scope": "node:" + nodeID, "version": 4,
				"addresses": []string{"192.168.1.1/24"}, "enabled": true, "mtu": 1500},
			map[string]any{"id": "if-other", "name": "other", "device": "port2", "zone": wanZ, "scope": "node:someone-else", "version": 1, "enabled": true},
		},
		"/api/v1/zones":             []any{map[string]any{"id": lanZ, "name": "lan"}, map[string]any{"id": wanZ, "name": "wan"}},
		"/api/v1/firewall-policies": []any{map[string]any{"scope": "global", "management_zones": []string{lanZ}}},
		"/api/v1/dhcp-scopes": []any{map[string]any{"id": "sc1", "name": "lan-dhcp", "version": 7, "interface": "if-lan",
			"subnet": "192.168.1.0/24", "pools": []string{"192.168.1.100-192.168.1.199"}, "router": "192.168.1.1",
			"dns_servers": []string{"192.168.1.1"}, "reservations": []any{map[string]any{"mac": "aa:bb:cc:dd:ee:ff", "address": "192.168.1.20"}}}},
		"/api/v1/users": []any{map[string]any{"id": "u1", "username": "testudo", "source": "local"}},
		"/api/v1/roles": []any{map[string]any{"id": "r1", "name": "admin"}},
		"/api/setup":    map[string]any{"pending": true, "code": "ABCD-EFGH-JKLM"},
	}}
}

// fakeSys makes /sys/class/net with two Ethernet ports, a virtual device
// and a non-Ethernet one.
func fakeSys(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	mk := func(dev, typ, state, speed, mac string, hw bool) {
		d := filepath.Join(root, dev)
		os.MkdirAll(d, 0o755)
		if hw {
			os.MkdirAll(filepath.Join(d, "device"), 0o755)
		}
		for f, v := range map[string]string{"type": typ, "operstate": state, "speed": speed, "address": mac} {
			os.WriteFile(filepath.Join(d, f), []byte(v+"\n"), 0o644)
		}
	}
	mk("port10", "1", "down", "-1", "00:00:00:00:00:0a", true)
	mk("port2", "1", "up", "1000", "00:00:00:00:00:02", true)
	mk("port1", "1", "up", "1000", "00:00:00:00:00:01", true)
	mk("lo", "772", "unknown", "", "00:00:00:00:00:00", false)
	mk("wlan0", "801", "up", "", "00:00:00:00:00:99", true)
	return root
}

func source(t *testing.T, api *fakeAPI) Source {
	addrs := map[string][]string{"port1": {"203.0.113.7/24"}, "port2": {"192.168.1.1/24"}}
	return Source{Call: api.call, SysNet: fakeSys(t), WebPort: 8443,
		Host: func() (string, error) { return "testudo", nil }, Addrs: func(d string) []string { return addrs[d] }}
}

// The ports in order with their model interfaces; the Web UI only on
// the LAN, the management zone.
func TestGather(t *testing.T) {
	snap := source(t, factoryAPI()).Gather()
	if snap.Daemon != nil {
		t.Fatal(snap.Daemon)
	}
	var devs []string
	for _, p := range snap.Ports {
		devs = append(devs, p.Device)
	}
	if strings.Join(devs, ",") != "port1,port2,port10" {
		t.Fatalf("ports %v", devs)
	}
	p1, p2, p10 := snap.Ports[0], snap.Ports[1], snap.Ports[2]
	if p1.Iface == nil || !p1.Iface.DHCP || p1.Zone != "wan" || p1.Admin || p1.SpeedMbps != 1000 {
		t.Fatalf("port1 %+v", p1)
	}
	if p2.Iface == nil || p2.Iface.ID != "if-lan" || p2.Zone != "lan" || !p2.Admin {
		t.Fatalf("port2 %+v (the other node's interface must not win)", p2)
	}
	if p10.Iface != nil || p10.Link != "down" || p10.SpeedMbps != 0 || p10.Admin {
		t.Fatalf("port10 %+v", p10)
	}
	if strings.Join(snap.Console, " ") != "https://192.168.1.1:8443" {
		t.Fatalf("console %v", snap.Console)
	}
	if snap.SetupCode != "ABCD-EFGH-JKLM" {
		t.Fatalf("setup code %q", snap.SetupCode)
	}
}

// Without the daemon the ports still show, and the Web UI is offered on
// every port with an address.
func TestGatherWithoutDaemon(t *testing.T) {
	api := &fakeAPI{get: map[string]any{}}
	snap := source(t, api).Gather()
	if snap.Daemon == nil || len(snap.Ports) != 3 || len(snap.Console) != 2 {
		t.Fatalf("%+v", snap)
	}
}

// The new address and the DHCP scope that follows it go into one change
// set, applied and confirmed; the interface keeps its other fields.
func TestSetAddress(t *testing.T) {
	api := factoryAPI()
	snap := source(t, api).Gather()
	next, _ := ParseLANAddress("10.20.0.1/24")
	if err := SetAddress(api.call, snap.Ports[1].Iface, next); err != nil {
		t.Fatal(err)
	}
	want := []string{
		"POST /api/v1/changesets 0",
		"PUT /api/v1/interfaces/if-lan?changeset=new-id 4",
		"PUT /api/v1/dhcp-scopes/sc1?changeset=new-id 7",
		"POST /api/v1/apply 0",
		"POST /api/v1/apply/confirm 0",
	}
	if strings.Join(api.writes, "\n") != strings.Join(want, "\n") {
		t.Fatalf("writes:\n%s", strings.Join(api.writes, "\n"))
	}
	ifb := api.bodies["PUT /api/v1/interfaces/if-lan?changeset=new-id"].(map[string]any)
	if fmt.Sprint(ifb["addresses"]) != "[10.20.0.1/24]" || ifb["mtu"] != float64(1500) {
		t.Fatalf("interface body %v", ifb)
	}
	sb := api.bodies["PUT /api/v1/dhcp-scopes/sc1?changeset=new-id"].(map[string]any)
	if sb["subnet"] != "10.20.0.0/24" || fmt.Sprint(sb["pools"]) != "[10.20.0.100-10.20.0.199]" || sb["router"] != "10.20.0.1" ||
		fmt.Sprint(sb["reservations"]) != "[map[address:10.20.0.20 mac:aa:bb:cc:dd:ee:ff]]" {
		t.Fatalf("scope body %v", sb)
	}
}

// A refused write discards the change set; nothing is applied.
func TestSetAddressRefused(t *testing.T) {
	api := factoryAPI()
	api.fail = "/api/v1/dhcp-scopes/"
	snap := source(t, api).Gather()
	next, _ := ParseLANAddress("10.20.0.1/24")
	if err := SetAddress(api.call, snap.Ports[1].Iface, next); err == nil {
		t.Fatal("no error")
	}
	last := api.writes[len(api.writes)-1]
	if last != "DELETE /api/v1/changesets/new-id 0" || strings.Contains(strings.Join(api.writes, " "), "/apply") {
		t.Fatalf("writes %v", api.writes)
	}
	// A port by DHCP is not readdressed here.
	if err := SetAddress(api.call, snap.Ports[0].Iface, next); err == nil {
		t.Fatal("readdressed a DHCP port")
	}
}

func TestSetAdminPassword(t *testing.T) {
	api := factoryAPI()
	pw, err := SetAdminPassword(api.call)
	if err != nil || len(pw) != 16 || strings.ContainsAny(pw, "0O1lI") {
		t.Fatalf("%q %v", pw, err)
	}
	if got := strings.Join(api.writes, ","); got != "POST /api/v1/users/u1/password 0" {
		t.Fatalf("writes %s", got)
	}
	// No such user: made an administrator first, confirmed.
	api = factoryAPI()
	api.get["/api/v1/users"] = []any{}
	if _, err := SetAdminPassword(api.call); err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(api.writes, ","); got != "POST /api/v1/users 0,POST /api/v1/apply/confirm 0,POST /api/v1/users/new-id/password 0" {
		t.Fatalf("writes %s", got)
	}
	// A user from a directory keeps its password there.
	api = factoryAPI()
	api.get["/api/v1/users"] = []any{map[string]any{"id": "u1", "username": "testudo", "source": "oidc"}}
	if _, err := SetAdminPassword(api.call); err == nil {
		t.Fatal("set the password of an OIDC user")
	}
}

func keys(s string) tea.KeyMsg { return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)} }

// run feeds msg to the model and runs the command it returns (one level,
// each of a batch), as the program would.
func run(t *testing.T, m Model, msg tea.Msg) Model {
	t.Helper()
	nm, cmd := m.Update(msg)
	m = nm.(Model)
	if cmd == nil {
		return m
	}
	out := cmd()
	batch, isBatch := out.(tea.BatchMsg)
	if !isBatch {
		batch = tea.BatchMsg{func() tea.Msg { return out }}
	}
	for _, c := range batch {
		if c == nil {
			continue
		}
		// The spinner's turns are skipped: they only wait and turn.
		if o := c(); o != nil {
			if _, turn := o.(spinner.TickMsg); !turn {
				nm, _ = m.Update(o)
				m = nm.(Model)
			}
		}
	}
	return m
}

func TestScreen(t *testing.T) {
	api := factoryAPI()
	src := source(t, api)
	var blinked, readdressed string
	m := New(Deps{Version: "1.2.3", Gather: src.Gather,
		Identify: func(dev string, s int) error { blinked = fmt.Sprintf("%s %d", dev, s); return nil },
		Password: func() (string, error) { return "s3cretpassword", nil },
		Address:  func(f *Iface, next string) error { readdressed = f.Device + " " + next; return nil }})
	m = run(t, m, snapMsg(src.Gather()))
	v := m.View()
	for _, want := range []string{"Testudo 1.2.3", "https://192.168.1.1:8443", "port1", "203.0.113.7/24 (DHCP)", "[admin]", "port10", "ABCD-EFGH-JKLM"} {
		if !strings.Contains(v, want) {
			t.Errorf("screen has no %q:\n%s", want, v)
		}
	}

	// Blink the second port.
	m = run(t, m, tea.KeyMsg{Type: tea.KeyDown})
	m = run(t, m, keys("b"))
	if blinked != "port2 10" {
		t.Fatalf("blinked %q", blinked)
	}

	// A new password: asked first, shown once, gone after a key.
	m = run(t, m, keys("p"))
	if !strings.Contains(m.View(), "new random password?") {
		t.Fatalf("no question:\n%s", m.View())
	}
	m = run(t, m, keys("y"))
	if !strings.Contains(m.View(), "s3cretpassword") {
		t.Fatalf("password not shown:\n%s", m.View())
	}
	m = run(t, m, keys("x"))
	if strings.Contains(m.View(), "s3cretpassword") {
		t.Fatal("password still on screen")
	}
	// Anything but y keeps the old one.
	m = run(t, m, keys("p"))
	m = run(t, m, keys("n"))
	if m.mode != modeNormal {
		t.Fatal("still asking")
	}

	// A new address for port2: typed over the old, Enter applies.
	m = run(t, m, keys("a"))
	for range len("192.168.1.1/24") {
		m = run(t, m, tea.KeyMsg{Type: tea.KeyBackspace})
	}
	m = run(t, m, keys("10.20.0.1/24x"))
	m = run(t, m, tea.KeyMsg{Type: tea.KeyEnter})
	if readdressed != "port2 10.20.0.1/24" {
		t.Fatalf("readdressed %q", readdressed)
	}

	// port1 takes its address by DHCP: not readdressed here.
	m = run(t, m, tea.KeyMsg{Type: tea.KeyUp})
	m = run(t, m, keys("a"))
	if m.mode != modeNormal || !strings.Contains(m.View(), "one fixed address") {
		t.Fatalf("readdressing a DHCP port:\n%s", m.View())
	}
}
