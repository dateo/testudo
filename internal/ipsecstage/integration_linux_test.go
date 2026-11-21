package ipsecstage

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/vishvananda/netlink"

	"github.com/noahzmr/testudo/internal/confstore"
	"github.com/noahzmr/testudo/internal/model"
	"github.com/noahzmr/testudo/internal/netops"
	"github.com/noahzmr/testudo/internal/testnet"
)

const psk = "a-long-pre-shared-key-for-the-test"

// TestIPsecOnARealKernel: a route-based tunnel of the model to a partner's
// policy-based strongSwan. The tunnel comes up, a ping between the two
// LANs goes through it, and it goes down when the model drops it.
//
//	lan 10.10.0.1 [node] wan 198.18.0.1 ── 198.18.0.2 eth0 [peer] lan 10.20.0.1
func TestIPsecOnARealKernel(t *testing.T) {
	if _, err := os.Stat("/usr/lib/ipsec/charon"); err != nil {
		t.Skip("strongSwan is not installed")
	}
	if testnet.Isolate(t) {
		return
	}
	run := func(script string) {
		t.Helper()
		if out, err := exec.Command("sh", "-ec", script).CombinedOutput(); err != nil {
			t.Fatalf("%s: %v\n%s", script, err, out)
		}
	}
	peer := testnet.NewNS(t, "peer")
	testnet.Veth(t, "wan", peer, "eth0")
	run(`ip link set lo up && ip addr add 198.18.0.1/24 dev wan
ip link add lan type dummy && ip addr add 10.10.0.1/24 dev lan && ip link set lan up
ip link add ipsec0 type xfrm if_id 1 && ip link set ipsec0 up && ip route add 10.20.0.0/24 dev ipsec0`)

	// The partner: its own charon with its own /run, configured the way a
	// partner would, with swanctl.
	pdir := t.TempDir()
	testnet.Must(t, os.WriteFile(filepath.Join(pdir, "strongswan.conf"), []byte(fmt.Sprintf(`include /etc/strongswan.d/*.conf
charon {
	load_modular = yes
	plugins {
		include /etc/strongswan.d/charon/*.conf
		vici { socket = unix://%s/charon.vici }
		stroke { load = no }
	}
	filelog { stderr { default = 2 } }
}
`, pdir)), 0o644))
	testnet.Must(t, os.WriteFile(filepath.Join(pdir, "swanctl.conf"), []byte(`connections {
	node {
		version = 2
		local_addrs = 198.18.0.2
		remote_addrs = 198.18.0.1
		proposals = aes256gcm16-prfsha384-ecp384
		local { auth = psk
			id = 198.18.0.2 }
		remote { auth = psk
			id = 198.18.0.1 }
		children { net {
			local_ts = 10.20.0.0/24
			remote_ts = 10.10.0.0/24
			esp_proposals = aes256gcm16-ecp384
		} }
	}
}
secrets { ike-node { id = 198.18.0.1
	secret = "`+psk+`" } }
`), 0o600))
	var charon *exec.Cmd
	testnet.Must(t, peer.Do(func() error {
		if out, err := exec.Command("sh", "-ec", `ip link set lo up && ip addr add 198.18.0.2/24 dev eth0
ip link add lan type dummy && ip addr add 10.20.0.1/24 dev lan && ip link set lan up
ip route add 10.10.0.0/24 via 198.18.0.1`).CombinedOutput(); err != nil {
			return fmt.Errorf("%v: %s", err, out)
		}
		charon = exec.Command("unshare", "-m", "--propagation", "private", "sh", "-c",
			"mount -t tmpfs tmpfs /run && exec /usr/lib/ipsec/charon")
		charon.Env = append(os.Environ(), "STRONGSWAN_CONF="+filepath.Join(pdir, "strongswan.conf"))
		log, _ := os.Create(filepath.Join(pdir, "charon.log"))
		charon.Stdout, charon.Stderr = log, log
		return charon.Start()
	}))
	t.Cleanup(func() { _ = charon.Process.Kill(); _ = charon.Wait() })
	var loaded bool
	for deadline := time.Now().Add(10 * time.Second); time.Now().Before(deadline) && !loaded; time.Sleep(200 * time.Millisecond) {
		loaded = exec.Command("swanctl", "--load-all", "--file", filepath.Join(pdir, "swanctl.conf"),
			"--uri", "unix://"+filepath.Join(pdir, "charon.vici")).Run() == nil
	}
	if !loaded {
		b, _ := os.ReadFile(filepath.Join(pdir, "charon.log"))
		t.Fatalf("the partner's charon did not take its configuration\n%s", b)
	}

	// The node, from the model.
	dir := t.TempDir()
	store, err := confstore.Open(filepath.Join(dir, "config"))
	testnet.Must(t, err)
	defer store.Close()
	ctx := context.Background()
	site, err := store.Create(ctx, "t", &model.Site{Meta: model.Meta{Name: "hq"}})
	testnet.Must(t, err)
	node, err := store.Create(ctx, "t", &model.ClusterNode{Meta: model.Meta{Name: "fw1"},
		Site: model.Ref[model.Site]{ID: site.GetMeta().ID}, Hostname: "fw1", Address: "198.18.0.1"})
	testnet.Must(t, err)
	tun, err := store.Create(ctx, "t", &model.IPsecTunnel{Meta: model.Meta{Name: "partner", Scope: model.NodeScope(node.GetMeta().ID)},
		Enabled: true, Device: "ipsec0", InterfaceID: 1, LocalAddress: "198.18.0.1", RemoteAddress: "198.18.0.2", PSK: psk,
		LocalNetworks: []string{"10.10.0.0/24"}, RemoteNetworks: []string{"10.20.0.0/24"}})
	testnet.Must(t, err)
	nw := &netops.Writer{AllowWrites: true}
	s := &Stage{Runner: nw, Dir: filepath.Join(dir, "ipsec"), RunDir: "/run/tipsec-" + fmt.Sprint(os.Getpid()),
		Locate: func(*confstore.State) (string, string) { return site.GetMeta().ID, node.GetMeta().ID }}
	t.Cleanup(func() { _ = nw.DaemonControl(s.request(netops.DaemonStop)) })
	apply := func() {
		t.Helper()
		raw, err := s.Render(store.Current())
		testnet.Must(t, err)
		testnet.Must(t, s.Check(ctx, raw))
		if err := s.Apply(ctx, raw); err != nil {
			b, _ := os.ReadFile(filepath.Join(s.Dir, "charon.log"))
			t.Fatalf("apply: %v\n%s", err, b)
		}
		testnet.Must(t, s.Healthy(ctx))
	}
	apply()
	if b, _ := os.ReadFile(filepath.Join(s.Dir, "strongswan.conf")); strings.Contains(string(b), psk) {
		t.Error("the key is in strongswan.conf")
	}
	up := false
	for deadline := time.Now().Add(20 * time.Second); time.Now().Before(deadline) && !up; time.Sleep(300 * time.Millisecond) {
		sas, err := s.Status()
		up = err == nil && len(sas) == 1 && sas[0].State == "ESTABLISHED" && sas[0].ChildUp
	}
	if !up {
		var logs strings.Builder
		for _, f := range []string{filepath.Join(s.Dir, "charon.log"), filepath.Join(s.Dir, "charon.out"), filepath.Join(pdir, "charon.log")} {
			b, _ := os.ReadFile(f)
			fmt.Fprintf(&logs, "== %s\n%s\n", f, b)
		}
		for _, uri := range []string{s.socket(), filepath.Join(pdir, "charon.vici")} {
			out, _ := exec.Command("swanctl", "--list-conns", "--uri", "unix://"+uri).CombinedOutput()
			fmt.Fprintf(&logs, "== conns at %s\n%s\n", uri, out)
		}
		sas, err := s.Status()
		t.Fatalf("the tunnel did not come up: %+v %v\n%s", sas, err, logs.String())
	}
	if out, err := exec.Command("ping", "-c", "2", "-W", "2", "-I", "10.10.0.1", "10.20.0.1").CombinedOutput(); err != nil {
		t.Fatalf("ping through the tunnel: %v\n%s", err, out)
	}
	if l, _ := netlink.LinkByName("ipsec0"); l == nil || l.Attrs().Statistics == nil || l.Attrs().Statistics.TxPackets == 0 {
		t.Error("the ping did not go through ipsec0")
	}

	// Out of the model: the connection goes, and charon with it.
	testnet.Must(t, store.Delete(ctx, "t", model.KindIPsecTunnel, tun.GetMeta().ID, tun.GetMeta().Version))
	apply()
	if st, _ := nw.DaemonState("charon", s.RunDir); st == "running" {
		t.Error("charon still runs without tunnels")
	}
	if out, err := exec.Command("ping", "-c", "1", "-W", "1", "-I", "10.10.0.1", "10.20.0.1").CombinedOutput(); err == nil {
		t.Errorf("the ping still goes through:\n%s", out)
	}
}
