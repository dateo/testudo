//go:build linux

package fwstage

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/noahzmr/testudo/internal/confstore"
	"github.com/noahzmr/testudo/internal/fwrender"
	"github.com/noahzmr/testudo/internal/model"
	"github.com/noahzmr/testudo/internal/netops"
	"github.com/noahzmr/testudo/internal/testnet"
)

// kernelMemory is the kernel memory charged to this cgroup (nf_tables
// accounts its sets to the cgroup of the process that loads them) and,
// beside it, the machine's slab and vmalloc use, in bytes. A counter the
// kernel does not offer is -1.
func kernelMemory() (cgroup, machine int64) {
	cgroup, machine = -1, -1
	if f, err := os.Open("/sys/fs/cgroup/memory.stat"); err == nil {
		defer f.Close()
		sc := bufio.NewScanner(f)
		for sc.Scan() { // a short read leaves the counter as found so far
			k, v, _ := strings.Cut(sc.Text(), " ")
			if k == "kernel" {
				cgroup, _ = strconv.ParseInt(v, 10, 64)
			}
		}
	}
	if f, err := os.Open("/proc/meminfo"); err == nil {
		defer f.Close()
		sc := bufio.NewScanner(f)
		var sum int64
		for sc.Scan() {
			fs := strings.Fields(sc.Text())
			if len(fs) >= 2 && (fs[0] == "Slab:" || fs[0] == "VmallocUsed:") {
				n, _ := strconv.ParseInt(fs[1], 10, 64)
				sum += n << 10
			}
		}
		machine = sum
	}
	return cgroup, machine
}

// TestNetworkKindSetsMemory (ADR 0032, E10): the shared hosting and cloud
// sets a rule leaves out load at the size the external data gives them,
// and the kernel memory they take is logged per element. The ruleset is
// loaded first with the sets empty, so the difference is theirs.
func TestNetworkKindSetsMemory(t *testing.T) {
	if testnet.Isolate(t) {
		return
	}
	if _, err := exec.LookPath("nft"); err != nil {
		t.Skip("nft is not installed")
	}
	v4, v6 := scaleN(5000, 100000), scaleN(2000, 50000)
	for _, dev := range []string{"lan0", "wan0"} {
		if out, err := exec.Command("ip", "link", "add", dev, "type", "dummy").CombinedOutput(); err != nil {
			t.Fatalf("%v %s", err, out)
		}
	}
	dir := t.TempDir()
	store, err := confstore.Open(filepath.Join(dir, "config"))
	testnet.Must(t, err)
	defer store.Close()
	atNode := func(m model.Meta) model.Meta { m.Scope = model.NodeScope(id(nodeN)); return m }
	objs := []model.Entity{
		&model.Site{Meta: meta(siteN, "hq")},
		&model.ClusterNode{Meta: meta(nodeN, "fw1"), Site: model.Ref[model.Site]{ID: id(siteN)}, Hostname: "fw1", Address: "10.0.0.1"},
		&model.Zone{Meta: meta(10, "lan"), DefaultAction: "drop"},
		&model.Zone{Meta: meta(11, "wan"), DefaultAction: "drop"},
		&model.Interface{Meta: atNode(meta(20, "lan0")), Device: "lan0", Zone: zone(10), Enabled: true},
		&model.Interface{Meta: atNode(meta(21, "wan0")), Device: "wan0", Zone: zone(11), Enabled: true},
		&model.FirewallPolicy{Meta: meta(40, "default"), DefaultDeny: true, AllowEstablished: true},
		&model.FilterRule{Meta: meta(300, "web-not-from-servers"), Sequence: 1, Enabled: true, Action: "accept",
			FromZones: []model.Ref[model.Zone]{zone(11)}, ToZones: []model.Ref[model.Zone]{zone(10)}, Protocol: "tcp",
			Services: model.LiteralMatches("443"), FromLocations: &model.Locations{Mode: "exclude", Countries: []string{"KP"},
				ExcludeNetworkKinds: []string{"hosting", "cloud"}}},
	}
	for _, e := range objs {
		if _, err := store.Create(context.Background(), "test", e); err != nil {
			t.Fatalf("create %s: %v", e.GetMeta().Name, err)
		}
	}
	// Networks that do not touch, so the kernel cannot merge them: every
	// other /24 and every other /48, a different block per kind.
	kind := func(block int) []string {
		out := make([]string, 0, v4+v6)
		for i := range v4 {
			j := 2 * i
			out = append(out, fmt.Sprintf("%d.%d.%d.0/24", block+j/65536, (j/256)%256, j%256))
		}
		for i := range v6 {
			j := 2 * i
			out = append(out, fmt.Sprintf("2%03x:%x:%x::/48", block, j>>16, j&0xffff))
		}
		return out
	}
	var content map[string][]string
	nw := &netops.Writer{AllowWrites: true}
	stage := &Stage{Runner: nw, ProtectedTCPPorts: []int{22}, Locate: func(*confstore.State) (string, string) { return id(siteN), id(nodeN) },
		Elements: func(*confstore.State) map[string][]string { return content }}
	ctx := context.Background()
	raw, err := stage.Render(store.Current())
	testnet.Must(t, err)
	testnet.Must(t, stage.Check(ctx, raw))
	testnet.Must(t, stage.Apply(ctx, raw))
	testnet.Must(t, stage.Healthy(ctx))
	cg0, m0 := kernelMemory()

	content = map[string][]string{fwrender.NetworkKindKey("hosting"): kind(60), fwrender.NetworkKindKey("cloud"): kind(120)}
	start := time.Now()
	testnet.Must(t, stage.Refresh(store.Current()))
	loaded := time.Since(start)
	cg1, m1 := kernelMemory()
	out, _ := exec.Command("nft", "list", "set", "inet", "testudo", "nk6_cloud").CombinedOutput()
	if !strings.Contains(string(out), fmt.Sprintf("2%03x:%x:%x::/48", 120, (2*(v6-1))>>16, (2*(v6-1))&0xffff)) {
		t.Fatalf("the cloud set is not filled:\n%.400s", out)
	}
	n := int64(2 * (v4 + v6))
	per := func(a, b int64) string {
		if a < 0 || b < 0 {
			return "not offered"
		}
		return fmt.Sprintf("%d KiB (%d B per network)", (b-a)>>10, (b-a)/n)
	}
	t.Logf("network kinds: 2 kinds, %d IPv4 and %d IPv6 networks each (%d networks): loaded in %v; kernel memory of this cgroup %s, machine slab+vmalloc %s",
		v4, v6, n, loaded, per(cg0, cg1), per(m0, m1))
	if cg0 >= 0 && cg1-cg0 > 512<<20 {
		t.Errorf("the kind sets take %d MiB of kernel memory", (cg1-cg0)>>20)
	}
	if loaded > 2*time.Minute {
		t.Errorf("too slow: %v", loaded)
	}
}
