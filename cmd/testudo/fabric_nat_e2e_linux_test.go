//go:build linux

package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"golang.zx2c4.com/wireguard/wgctrl"

	"github.com/dateo/testudo/internal/testnet"
)

// TestFabricBehindConeNAT and TestFabricBehindSymmetricNAT record what the
// fabric does today when sites sit behind NAT (the measurement behind
// ADR 0048, docs/decisions/0048-nat-traversal.md):
//
//	                 root: the internet, and the management network
//	n1  eth0 100.64.1.1 (public)
//	n2  eth0 192.168.2.1 -> nat2 (wan 100.64.2.1, masquerade) -> root
//	n3  eth0 192.168.3.1 -> nat3 (wan 100.64.3.1, masquerade) -> root
//	nN  eth1 100.65.N.1 (cluster traffic, no NAT)
//
// The model names each node's uplink as the address the others see: the
// NAT's public address for n2 and n3. Nothing forwards a port to them, and
// the NAT boxes drop what nobody inside asked for, as home routers do.
// The cluster runs over the management network, so only the fabric
// crosses the NATs.
func TestFabricBehindConeNAT(t *testing.T)      { fabricBehindNAT(t, natCone, false, false) }
func TestFabricBehindSymmetricNAT(t *testing.T) { fabricBehindNAT(t, natSymmetric, false, false) }

// TestFabricTransitInOneAS: the sites share one AS, so passing on is
// reflecting (iBGP), with the passing node as the next hop.
func TestFabricTransitInOneAS(t *testing.T) { fabricBehindNAT(t, natSymmetric, true, false) }

// TestFabricPunchThroughRemappingNAT: the NATs move every port into
// 40000-40999 but keep one mapping for every destination. The configured
// ports lead nowhere; the pair punches through with the ports discovery
// found (ADR 0048, decision 3).
func TestFabricPunchThroughRemappingNAT(t *testing.T) { fabricBehindNAT(t, natRemap, false, false) }

// TestFabricPunchToNodeWithoutAddress: n3 has no address the others
// reach (as behind carrier-grade NAT); n2 has nowhere to send until the
// pair punches.
func TestFabricPunchToNodeWithoutAddress(t *testing.T) { fabricBehindNAT(t, natCone, false, true) }

const (
	natCone      = "cone"      // masquerade: keeps the port
	natSymmetric = "symmetric" // another port for every destination
	natRemap     = "remap"     // another port, the same for every destination
)

func fabricBehindNAT(t *testing.T, kind string, oneAS, n3NoAddr bool) {
	symmetric := kind == natSymmetric
	bin := os.Getenv("TESTUDO_E2E_BIN")
	if bin == "" {
		t.Skip("TESTUDO_E2E_BIN is not set")
	}
	if testnet.Isolate(t) {
		return
	}
	if os.Geteuid() != 0 {
		t.Skip("needs root")
	}
	if _, err := os.Stat("/usr/lib/frr/frrinit.sh"); err != nil {
		t.Skip("FRR is not installed")
	}
	sh := func(script string) string {
		out, err := exec.Command("sh", "-c", script).CombinedOutput()
		if err != nil {
			t.Fatalf("%s: %v\n%s", script, err, out)
		}
		return string(out)
	}
	run := func(cmds ...[]string) error {
		for _, c := range cmds {
			if out, err := exec.Command(c[0], c[1:]...).CombinedOutput(); err != nil {
				return fmt.Errorf("%v: %v %s", c, err, out)
			}
		}
		return nil
	}
	testnet.Must(t, testnet.Sysctl("net/ipv4/ip_forward", "1"))
	sh("mkdir -p /run/frr /etc/frr")
	nat := map[string]string{natCone: "masquerade", natSymmetric: "masquerade fully-random", natRemap: `meta l4proto udp masquerade to :40000-40999; add rule ip nat post oifname "wan" masquerade`}[kind]
	var nodes []*clusterNode
	for i := 1; i <= 3; i++ {
		n := &clusterNode{t: t, name: fmt.Sprintf("n%d", i), ip: fmt.Sprintf("100.65.%d.1", i), dir: t.TempDir(), bin: bin}
		n.ns = testnet.NewNS(t, n.name)
		mgmt := fmt.Sprintf("m%d", i)
		testnet.Veth(t, mgmt, n.ns, "eth1")
		testnet.Must(t, testnet.Addr(mgmt, fmt.Sprintf("100.65.%d.254/24", i)))
		inet := fmt.Sprintf("i%d", i)
		gw := fmt.Sprintf("100.64.%d.254", i)
		addr := fmt.Sprintf("100.64.%d.1/24", i)
		if i == 1 {
			testnet.Veth(t, inet, n.ns, "eth0")
		} else {
			// A NAT box between the node and the internet. The veth to the
			// node is made in the root namespace and moved into the node's,
			// through a process that sits there.
			box := testnet.NewNS(t, fmt.Sprintf("nat%d", i))
			testnet.Veth(t, inet, box, "wan")
			lan := fmt.Sprintf("l%d", i)
			testnet.Veth(t, lan, box, "lan")
			sleeper := exec.Command("sleep", "infinity")
			testnet.Must(t, n.ns.Do(func() error { return sleeper.Start() }))
			t.Cleanup(func() { sleeper.Process.Kill(); sleeper.Wait() })
			sh(fmt.Sprintf("ip link set %s netns %d", lan, sleeper.Process.Pid))
			testnet.Must(t, n.ns.Do(func() error {
				return run([]string{"ip", "link", "set", lan, "name", "eth0"}, []string{"ip", "link", "set", "eth0", "up"})
			}))
			testnet.Must(t, box.Do(func() error {
				return run(
					[]string{"ip", "addr", "add", addr, "dev", "wan"},
					[]string{"ip", "addr", "add", fmt.Sprintf("192.168.%d.254/24", i), "dev", "lan"},
					[]string{"ip", "route", "add", "default", "via", gw},
					[]string{"sysctl", "-qw", "net.ipv4.ip_forward=1"},
					[]string{"nft", fmt.Sprintf(`add table ip nat; add chain ip nat post { type nat hook postrouting priority 100; }; add rule ip nat post oifname "wan" %s`, nat)},
					// A home router: what nobody inside asked for is dropped,
					// at the box and on the way in. A box that took it would
					// keep it in conntrack, and its own reply tuple would
					// push the inside's mapping onto another port.
					[]string{"nft", `add table ip filter; add chain ip filter input { type filter hook input priority 0; policy drop; }; add rule ip filter input ct state established,related accept; add rule ip filter input iifname "lan" accept`},
					[]string{"nft", `add chain ip filter forward { type filter hook forward priority 0; policy drop; }; add rule ip filter forward ct state established,related accept; add rule ip filter forward iifname "lan" accept`},
				)
			}))
			addr = fmt.Sprintf("192.168.%d.1/24", i)
			gw = fmt.Sprintf("192.168.%d.254", i)
		}
		testnet.Must(t, testnet.Addr(inet, fmt.Sprintf("100.64.%d.254/24", i)))
		testnet.Must(t, n.ns.Do(func() error {
			return run(
				[]string{"ip", "addr", "add", addr, "dev", "eth0"},
				[]string{"ip", "addr", "add", n.ip + "/24", "dev", "eth1"},
				[]string{"ip", "route", "add", "default", "via", gw},
				[]string{"ip", "route", "add", "100.65.0.0/16", "via", fmt.Sprintf("100.65.%d.254", i)},
				[]string{"ip", "link", "add", "lan0", "type", "dummy"},
				[]string{"ip", "addr", "add", fmt.Sprintf("10.%d.0.1/24", i), "dev", "lan0"},
				[]string{"ip", "link", "set", "lan0", "up"},
				[]string{"sysctl", "-qw", "net.ipv4.ip_forward=1", "net.ipv4.ping_group_range=0 2147483647"},
			)
		}))
		n.frr = filepath.Join(n.dir, "frr")
		sh(fmt.Sprintf(`mkdir -p %[1]s/run %[1]s/etc && cp -a /etc/frr/. %[1]s/etc/ &&
			sed -i 's/^bgpd=no/bgpd=yes/;s/^bfdd=no/bfdd=yes/' %[1]s/etc/daemons &&
			printf 'frr defaults traditional\nhostname %[2]s\nservice integrated-vtysh-config\n!\n' > %[1]s/etc/frr.conf &&
			chown -R frr:frr %[1]s`, n.frr, n.name))
		frr := exec.Command("unshare", "-m", "--propagation", "private", "sh", "-c",
			"mount --bind "+n.frr+"/run /run/frr && mount --bind "+n.frr+"/etc /etc/frr && exec /usr/lib/frr/frrinit.sh start")
		testnet.Must(t, n.ns.Do(func() error { return frr.Run() }))
		nodes = append(nodes, n)
	}
	n1, n2, n3 := nodes[0], nodes[1], nodes[2]
	for i, n := range nodes {
		var ln net.Listener
		testnet.Must(t, n.ns.Do(func() error {
			var err error
			ln, err = net.Listen("tcp", fmt.Sprintf("10.%d.0.1:9999", i+1))
			return err
		}))
		t.Cleanup(func() { ln.Close() })
		name := n.name
		go func() {
			for {
				c, err := ln.Accept()
				if err != nil {
					return
				}
				fmt.Fprint(c, name)
				c.Close()
			}
		}()
	}
	reach := func(from *clusterNode, src, dst string) bool {
		var c net.Conn
		err := from.ns.Do(func() error {
			var err error
			d := net.Dialer{Timeout: time.Second, LocalAddr: &net.TCPAddr{IP: net.ParseIP(src)}}
			c, err = d.Dial("tcp", dst+":9999")
			return err
		})
		if err != nil {
			return false
		}
		defer c.Close()
		c.SetDeadline(time.Now().Add(2 * time.Second))
		b, _ := io.ReadAll(c)
		return len(b) > 0
	}
	in := func(n *clusterNode, cmd string) string {
		pid, _ := os.ReadFile(filepath.Join(n.frr, "run", "zebra.pid"))
		out, _ := exec.Command("nsenter", "-t", strings.TrimSpace(string(pid)), "-m", "-n", "--", "sh", "-c", cmd).CombinedOutput()
		return string(out)
	}
	// handshake reports when the node's tunnel device last completed a
	// handshake and the endpoint it now sends to.
	handshake := func(n *clusterNode, dev string) (time.Time, string) {
		var at time.Time
		var ep string
		n.ns.Do(func() error {
			c, err := wgctrl.New()
			if err != nil {
				return err
			}
			defer c.Close()
			d, err := c.Device(dev)
			if err != nil || len(d.Peers) == 0 {
				return err
			}
			at = d.Peers[0].LastHandshakeTime
			if d.Peers[0].Endpoint != nil {
				ep = d.Peers[0].Endpoint.String()
			}
			return nil
		})
		return at, ep
	}
	defer func() {
		for _, n := range nodes {
			n.stop(syscall.SIGINT)
			if t.Failed() && n.stderr != nil {
				t.Logf("%s stderr:\n%.4000s", n.name, n.stderr.String())
			}
		}
	}()
	dump := func() {
		for _, n := range nodes {
			if n.cmd != nil {
				t.Logf("== %s\n%s\n%s", n.name, in(n, "ip -br link | grep tm; ip route"), in(n, "vtysh -c 'show bgp summary'"))
			}
		}
	}
	eventually := func(what string, within time.Duration, cond func() bool) bool {
		t.Helper()
		for deadline := time.Now().Add(within); time.Now().Before(deadline); time.Sleep(500 * time.Millisecond) {
			if cond() {
				return true
			}
		}
		return false
	}
	must := func(what string, within time.Duration, cond func() bool) {
		t.Helper()
		if !eventually(what, within, cond) {
			dump()
			t.Fatalf("never: %s", what)
		}
	}
	write := func(n *clusterNode, method, path string, body any) map[string]any {
		t.Helper()
		status, data, h := n.call(method, "/api/v1"+path, body)
		if status/100 != 2 {
			t.Fatalf("%s %s on %s: %d %s", method, path, n.name, status, data)
		}
		if h.Get("Testudo-Pending") != "" {
			if s, d, _ := n.call("POST", "/api/v1/apply/confirm", nil); s != 204 {
				t.Fatalf("confirm on %s: %d %s", n.name, s, d)
			}
		}
		var m map[string]any
		json.Unmarshal(data, &m)
		return m
	}

	for _, n := range nodes {
		n.start()
	}
	for _, n := range nodes {
		n.login()
	}
	if status, body, _ := n1.call("POST", "/api/v1/cluster/init", nil); status != 200 {
		t.Fatalf("init: %d %s", status, body)
	}
	for _, n := range []*clusterNode{n2, n3} {
		_, data, _ := n1.call("POST", "/api/v1/cluster/token", map[string]any{"voter": true})
		var tok map[string]any
		json.Unmarshal(data, &tok)
		if status, body, _ := n.call("POST", "/api/v1/cluster/join", map[string]any{"token": tok["token"]}); status != 200 {
			t.Fatalf("join %s: %d %s", n.name, status, body)
		}
	}
	must("the cluster has three voters", 90*time.Second, func() bool {
		members, _ := n1.status()["members"].([]any)
		voters := 0
		for _, m := range members {
			if r := m.(map[string]any)["role"]; r == "leader" || r == "voter" {
				voters++
			}
		}
		return voters == 3
	})

	zone := write(n1, "POST", "/zones", map[string]any{"name": "fabric", "default_action": "accept"})
	write(n1, "POST", "/firewall-policies", map[string]any{"name": "default", "allow_established": true, "allow_loopback": true, "allow_icmp": true})
	write(n1, "POST", "/fabrics", map[string]any{"name": "fabric", "enabled": true, "topology": "full_mesh", "pool": "10.255.0.0/16",
		"port_base": 52000, "asn": 65000, "colors": []string{"inet"}, "zone": zone["id"], "bfd": true,
		"switch_margin_ms": 5, "hold_seconds": 3})
	for i := 1; i <= 3; i++ {
		site := map[string]any{"name": fmt.Sprintf("site%d", i), "asn": 65000 + i, "networks": []string{fmt.Sprintf("10.%d.0.0/24", i)}}
		if oneAS {
			delete(site, "asn") // the fabric's 65000 for all
		}
		s := write(n1, "POST", "/sites", site)
		uplink := map[string]any{"color": "inet", "endpoint": fmt.Sprintf("100.64.%d.1", i)}
		if i == 3 && n3NoAddr {
			delete(uplink, "endpoint")
		}
		write(n1, "POST", "/cluster-nodes", map[string]any{"name": fmt.Sprintf("n%d", i), "site": s["id"], "hostname": fmt.Sprintf("n%d", i),
			"address": fmt.Sprintf("100.65.%d.1", i), "mesh_index": i,
			"uplinks": []map[string]any{uplink}})
	}
	must("the public site has its tunnels", 90*time.Second, func() bool {
		out := in(n1, "ip -br link")
		return strings.Contains(out, "tm02c0s0") && strings.Contains(out, "tm03c0s0")
	})

	// A public site and a site behind NAT: the NATed side's keepalive
	// opens its NAT, and the public side learns the mapping.
	up := func(n *clusterNode, dev string) bool { at, _ := handshake(n, dev); return !at.IsZero() }
	must("n1 and n2 shake hands", 90*time.Second, func() bool { return up(n1, "tm02c0s0") })
	must("n1 and n3 shake hands", 30*time.Second, func() bool { return up(n1, "tm03c0s0") })
	_, ep2 := handshake(n1, "tm02c0s0")
	_, ep3 := handshake(n1, "tm03c0s0")
	t.Logf("N1.0: n1 sees n2 at %s and n3 at %s (the configured uplink port is %d)", ep2, ep3, 52000)

	// NAT discovery (ADR 0048, decision 2): n2 probes from its tunnel's
	// port towards n3 to n1, which reaches it, and learns how its NAT
	// maps that port.
	natOf := func(n *clusterNode, dev string) (kind, refl string) {
		_, data, _ := n.call("GET", "/api/v1/runtime", nil)
		var rt struct {
			Fabric struct {
				Tunnels []struct {
					Device string `json:"device"`
					NAT    *struct {
						Kind      string `json:"kind"`
						Reflexive string `json:"reflexive"`
					} `json:"nat"`
				} `json:"tunnels"`
			} `json:"fabric"`
		}
		json.Unmarshal(data, &rt)
		for _, tu := range rt.Fabric.Tunnels {
			if tu.Device == dev && tu.NAT != nil {
				return tu.NAT.Kind, tu.NAT.Reflexive
			}
		}
		return "", ""
	}
	oneLineJSON := func(n *clusterNode, dev string) string {
		_, data, _ := n.call("GET", "/api/v1/runtime", nil)
		var rt struct {
			Fabric struct {
				Tunnels []struct {
					Device string          `json:"device"`
					Punch  json.RawMessage `json:"punch"`
				} `json:"tunnels"`
			} `json:"fabric"`
		}
		json.Unmarshal(data, &rt)
		for _, tu := range rt.Fabric.Tunnels {
			if tu.Device == dev {
				return string(tu.Punch)
			}
		}
		return ""
	}
	wantKind := map[string]string{natCone: "preserves_port", natSymmetric: "symmetric", natRemap: "keeps_mapping"}[kind]
	var seen, refl string
	discovered := eventually("n2 learns its NAT on tm03c0s0", 90*time.Second, func() bool {
		seen, refl = natOf(n2, "tm03c0s0")
		return seen == wantKind
	})
	t.Logf("N1.2: n2's tunnel to n3: NAT %s, seen at %s", seen, refl)
	if !discovered || !strings.HasPrefix(refl, "100.64.2.1:") || (kind == natCone && refl != "100.64.2.1:52003") ||
		(kind == natRemap && !strings.HasPrefix(refl, "100.64.2.1:40")) {
		t.Errorf("NAT discovery on n2's tunnel to n3: kind %q (want %s), reflexive %q", seen, wantKind, refl)
	}

	// Two sites behind NAT: is there a direct tunnel, and do their
	// networks reach each other at all?
	// A punch that ran before the peer's discovery had a result is tried
	// again after discoverRetry: give that a second round.
	within := 150 * time.Second
	if kind == natSymmetric {
		within = 90 * time.Second
	}
	direct := eventually("n2 and n3 shake hands", within, func() bool { return up(n2, "tm03c0s0") })
	_, ep23 := handshake(n2, "tm03c0s0")
	reached := eventually("site2 reaches site3", 60*time.Second, func() bool { return reach(n2, "10.2.0.1", "10.3.0.1") })
	t.Logf("N1.0 (%s NAT, n3 without address=%v): n2-n3 direct handshake=%v (n2 sends to %q), site2 reaches site3=%v",
		kind, n3NoAddr, direct, ep23, reached)
	punched := oneLineJSON(n2, "tm03c0s0")
	t.Logf("N1.3: n2's punch towards n3: %s", punched)
	if symmetric && punched != "" && punched != "null" {
		t.Errorf("n2 punched through a symmetric NAT: %s", punched)
	}
	for _, n := range []*clusterNode{n2, n3} {
		for _, l := range strings.Split(n.stderr.String(), "\n") {
			if strings.Contains(l, "punch") || strings.Contains(l, "NAT") {
				t.Logf("N1.3: %s: %s", n.name, l)
			}
		}
	}
	t.Logf("N1.0: n2 route to site3: %s", strings.TrimSpace(in(n2, "ip route get 10.3.0.1 from 10.2.0.1")))
	// One line each: Isolate passes on only the lines that name the file.
	oneLine := func(s string) string { return strings.Join(strings.Fields(s), " ") }
	t.Logf("N1.0: n2 BGP for site3: %s", oneLine(in(n2, "vtysh -c 'show bgp ipv4 unicast 10.3.0.0/24'")))
	t.Logf("N1.0: n1 BGP summary: %s", oneLine(in(n1, "vtysh -c 'show bgp summary'")))
	if !direct || !reached {
		dump()
	}
	// A NAT that keeps the source port (Linux's masquerade) maps each
	// tunnel's port to itself, so both sides already reach each other at
	// the configured endpoints: their packets cross and open both NATs.
	// A symmetric NAT gives every destination another port: that pair
	// goes through n1, which reaches both (transit, ADR 0048).
	// Until the direct session is up, transit carries the pair; then the
	// direct route takes over.
	via := "dev tm01c0s0"
	if !symmetric {
		via = "dev tm03c0s0"
	}
	route := ""
	routed := eventually("site2 routes to site3 "+via, 60*time.Second, func() bool {
		route = strings.TrimSpace(in(n2, "ip route get 10.3.0.1 from 10.2.0.1"))
		return strings.Contains(route, via)
	})
	if !reached || !routed || symmetric == direct {
		t.Errorf("%s NAT: direct tunnel=%v, site2 reaches site3=%v, route %s (want %s)", kind, direct, reached, route, via)
	}
	if kind == natRemap && direct && strings.HasSuffix(ep23, ":52002") {
		t.Errorf("remapping NAT: n2 shakes hands with n3 at the configured port %s, not a punched one", ep23)
	}
	if kind != natCone || n3NoAddr || t.Failed() {
		return
	}
	// The direct path dies (the internet drops it): transit takes over,
	// and steps aside again when the path comes back.
	sh(`nft add table ip cut; nft add chain ip cut block '{ type filter hook forward priority 0; }'; ` +
		`nft add rule ip cut block ip saddr 100.64.2.1 ip daddr 100.64.3.1 drop; nft add rule ip cut block ip saddr 100.64.3.1 ip daddr 100.64.2.1 drop`)
	moved := eventually("transit takes over", 60*time.Second, func() bool {
		return strings.Contains(in(n2, "ip route get 10.3.0.1 from 10.2.0.1"), "dev tm01c0s0") && reach(n2, "10.2.0.1", "10.3.0.1")
	})
	sh("nft delete table ip cut")
	back := eventually("the direct path comes back", 120*time.Second, func() bool {
		return strings.Contains(in(n2, "ip route get 10.3.0.1 from 10.2.0.1"), "dev tm03c0s0")
	})
	if !moved || !back {
		t.Errorf("failover: transit took over=%v, direct came back=%v", moved, back)
	}
}
