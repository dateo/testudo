//go:build linux

package hastage

import (
	"context"
	"fmt"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/noahzmr/testudo/internal/confstore"
	"github.com/noahzmr/testudo/internal/model"
	"github.com/noahzmr/testudo/internal/netops"
	"github.com/noahzmr/testudo/internal/testnet"
)

// TestFencingOnARealKernel: the preferred router loses its way to the
// witness while its links stay up and the partner still hears it. It gives
// the virtual address up, and the partner, which reaches the witness, takes
// it over.
//
//	r1 / r2 (VIP 10.0.0.1) --br-lan-- ... --br-wan-- witness 192.0.2.10
func TestFencingOnARealKernel(t *testing.T) {
	for _, bin := range []string{"keepalived", "conntrackd", "ping"} {
		if _, err := exec.LookPath(bin); err != nil {
			t.Skip(bin + " is not installed")
		}
	}
	if testnet.Isolate(t) {
		return
	}
	sh := func(script string) {
		t.Helper()
		if out, err := exec.Command("sh", "-ec", script).CombinedOutput(); err != nil {
			t.Fatalf("%s: %v\n%s", script, err, out)
		}
	}
	in := func(ns *testnet.NS, script string) {
		t.Helper()
		testnet.Must(t, ns.Do(func() error {
			if out, err := exec.Command("sh", "-ec", script).CombinedOutput(); err != nil {
				return fmt.Errorf("%s: %v\n%s", script, err, out)
			}
			return nil
		}))
	}
	witness := testnet.NewNS(t, "witness")
	r1, r2 := testnet.NewNS(t, "r1"), testnet.NewNS(t, "r2")
	sh("ip link add fb-lan type bridge && ip link add fb-wan type bridge && ip link add fb-sync type bridge && ip link set fb-lan up && ip link set fb-wan up && ip link set fb-sync up")
	t.Cleanup(func() { exec.Command("sh", "-c", "ip link del fb-lan; ip link del fb-wan; ip link del fb-sync").Run() })
	attach := func(root string, ns *testnet.NS, name, bridge string) {
		testnet.Veth(t, root, ns, name)
		sh("ip link set " + root + " master " + bridge)
	}
	attach("fw0", witness, "eth0", "fb-wan")
	for i, r := range []*testnet.NS{r1, r2} {
		attach(fmt.Sprintf("f%dl", i+1), r, "lan", "fb-lan")
		attach(fmt.Sprintf("f%dw", i+1), r, "wan", "fb-wan")
		attach(fmt.Sprintf("f%ds", i+1), r, "sync0", "fb-sync")
		in(r, fmt.Sprintf("ip addr add 10.0.0.%d/24 dev lan && ip addr add 192.0.2.%d/24 dev wan && ip addr add 10.9.9.%d/30 dev sync0 && ip link set sync0 up",
			i+2, i+2, i+1))
	}
	in(witness, "ip addr add 192.0.2.10/24 dev eth0")

	dir := t.TempDir()
	store, err := confstore.Open(filepath.Join(dir, "config"))
	testnet.Must(t, err)
	defer store.Close()
	pair := &model.HAPair{Meta: meta(10, "edge"), Enabled: true, SyncInterface: model.Ref[model.Interface]{ID: "sync0"}, AdvertMs: 500,
		Nodes:     []model.Ref[model.ClusterNode]{{ID: id(2)}, {ID: id(3)}},
		Instances: []model.VRRPInstance{{Interface: model.Ref[model.Interface]{ID: "lan"}, VRID: 61, VirtualIPs: []string{"10.0.0.1/24"}}},
		Witnesses: []string{"192.0.2.10"}}
	pair.Scope = model.SiteScope(id(1))
	for _, e := range []model.Entity{
		&model.Site{Meta: meta(1, "hq")},
		&model.ClusterNode{Meta: meta(2, "r1"), Site: model.Ref[model.Site]{ID: id(1)}, Hostname: "r1", Address: "10.0.0.2", SyncAddress: "10.9.9.1"},
		&model.ClusterNode{Meta: meta(3, "r2"), Site: model.Ref[model.Site]{ID: id(1)}, Hostname: "r2", Address: "10.0.0.3", SyncAddress: "10.9.9.2"},
		pair,
	} {
		if _, err := store.Create(context.Background(), "test", e); err != nil {
			t.Fatal(err)
		}
	}
	nw := &netops.Writer{AllowWrites: true}
	// The fence command: one ping to the witness ($2 after --witness).
	fence := []string{"/bin/sh", "-c", `exec ping -c1 -W1 "$2" >/dev/null 2>&1`, "fence"}
	for i, r := range []*testnet.NS{r1, r2} {
		node := id(i + 2)
		s := &Stage{Runner: nw, Dir: filepath.Join(dir, fmt.Sprintf("ha-r%d", i+1)), RunDir: fmt.Sprintf("/run/tfence-r%d", i+1), Fence: fence,
			Locate: func(*confstore.State) (string, string) { return id(1), node }}
		raw, err := s.Render(store.Current())
		testnet.Must(t, err)
		testnet.Must(t, s.Check(context.Background(), raw))
		testnet.Must(t, r.Do(func() error { return s.Apply(context.Background(), raw) }))
		t.Cleanup(func() {
			r.Do(func() error {
				for _, d := range []string{"keepalived", "conntrackd"} {
					nw.DaemonControl(netops.DaemonRequest{Name: d, Mode: netops.DaemonStop, RunDir: s.RunDir})
				}
				return nil
			})
		})
	}
	active := func(r *testnet.NS) bool {
		var ok bool
		r.Do(func() error { ok, _ = Active([]string{"10.0.0.1/24"}); return nil })
		return ok
	}
	eventually := func(what string, cond func() bool) {
		t.Helper()
		for deadline := time.Now().Add(20 * time.Second); time.Now().Before(deadline); time.Sleep(200 * time.Millisecond) {
			if cond() {
				return
			}
		}
		t.Fatalf("never: %s", what)
	}
	eventually("r1 holds the address", func() bool { return active(r1) && !active(r2) })
	// r1 loses the witness, nothing else.
	in(r1, "ip route add blackhole 192.0.2.10/32")
	eventually("r1 gives the address up and r2 takes it", func() bool { return !active(r1) && active(r2) })
	// The witness comes back: r1 may hold addresses again, but without
	// preemption r2 keeps them.
	in(r1, "ip route del blackhole 192.0.2.10/32")
	time.Sleep(4 * time.Second)
	if active(r1) || !active(r2) {
		t.Errorf("after the witness came back: r1 %v, r2 %v", active(r1), active(r2))
	}
}
