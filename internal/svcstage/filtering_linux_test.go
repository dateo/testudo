//go:build linux

package svcstage

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/noahzmr/testudo/internal/confstore"
	"github.com/noahzmr/testudo/internal/model"
	"github.com/noahzmr/testudo/internal/netops"
	"github.com/noahzmr/testudo/internal/svcrender"
	"github.com/noahzmr/testudo/internal/testnet"
)

// TestFilteringOnARealKernel: Unbound answers NXDOMAIN for a listed name
// and the names below it, lets an allowed name below it through, and
// follows a changed list without a restart.
func TestFilteringOnARealKernel(t *testing.T) {
	for _, bin := range []string{"unbound", "dig"} {
		if _, err := exec.LookPath(bin); err != nil {
			t.Skip(bin + " is not installed")
		}
	}
	if testnet.Isolate(t) {
		return
	}
	out, err := exec.Command("sh", "-ec", "ip link set lo up; ip link add dns0 type dummy; ip addr add 10.53.0.1/24 dev dns0; ip link set dns0 up").CombinedOutput()
	if err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	dir := t.TempDir()
	store, err := confstore.Open(filepath.Join(dir, "config"))
	testnet.Must(t, err)
	defer store.Close()
	atNode := func(m model.Meta) model.Meta { m.Scope = model.NodeScope(id(2)); return m }
	for _, e := range []model.Entity{
		&model.Site{Meta: meta(1, "hq")},
		&model.ClusterNode{Meta: meta(2, "fw1"), Site: model.Ref[model.Site]{ID: id(1)}, Hostname: "fw1", Address: "10.53.0.1"},
		&model.Interface{Meta: atNode(meta(10, "dns0")), Device: "dns0", Enabled: true, Addresses: []string{"10.53.0.1/24"}},
		&model.DNSResolver{Meta: atNode(meta(20, "resolver")), Enabled: true, Interfaces: model.IfaceNames("dns0"), Mode: "recursive",
			BlockCategories: []string{"malware"}, AllowDomains: []string{"good.evil.example"}},
		&model.DNSRecord{Meta: meta(40, "good"), Host: "www.good.evil.example", Type: "A", Value: "10.53.0.80"},
	} {
		if _, err := store.Create(context.Background(), "test", e); err != nil {
			t.Fatalf("create %s: %v", e.GetMeta().Name, err)
		}
	}
	var mu sync.Mutex
	listed := []string{"evil.example"}
	nw := &netops.Writer{AllowWrites: true}
	runDir := "/run/tfilter-" + fmt.Sprint(os.Getpid())
	s := &Stage{Runner: nw, Dir: filepath.Join(dir, "services"), RunDir: runDir,
		Locate: func(*confstore.State) (string, string) { return id(1), id(2) },
		Blocked: func(cats []string, _ int) []string {
			mu.Lock()
			defer mu.Unlock()
			if len(cats) != 1 || cats[0] != "malware" {
				t.Errorf("asked for %v", cats)
			}
			return append([]string(nil), listed...)
		}}
	t.Cleanup(func() {
		nw.DaemonControl(netops.DaemonRequest{Name: svcrender.DaemonUnbound, Mode: netops.DaemonStop, RunDir: runDir})
		os.RemoveAll(runDir)
	})
	raw, err := s.Render(store.Current())
	testnet.Must(t, err)
	ctx := context.Background()
	testnet.Must(t, s.Check(ctx, raw))
	testnet.Must(t, s.Apply(ctx, raw))
	status := func(q string) string {
		out, _ := exec.Command("dig", "+time=2", "+tries=1", "@10.53.0.1", q).CombinedOutput()
		for _, l := range strings.Split(string(out), "\n") {
			if i := strings.Index(l, "status: "); i >= 0 {
				return strings.TrimSuffix(strings.Fields(l[i+8:])[0], ",")
			}
		}
		return "no answer: " + string(out)
	}
	wait := func(q, want string) {
		t.Helper()
		var got string
		for deadline := time.Now().Add(15 * time.Second); time.Now().Before(deadline); time.Sleep(200 * time.Millisecond) {
			if got = status(q); got == want {
				return
			}
		}
		log, _ := os.ReadFile(filepath.Join(s.Dir, "unbound.log"))
		t.Fatalf("%s: %s, want %s\n%s", q, got, want, log)
	}
	wait("evil.example", "NXDOMAIN")
	wait("deep.down.evil.example", "NXDOMAIN")
	// Allowed below a blocked domain: the resolver answers from its records.
	wait("www.good.evil.example", "NOERROR")
	// The list changes: the zone is reloaded, the daemon keeps running.
	pidof := func() string {
		out, _ := exec.Command("pidof", "unbound").Output()
		return strings.TrimSpace(string(out))
	}
	pid := pidof()
	if pid == "" {
		t.Fatal("no unbound process")
	}
	mu.Lock()
	listed = append(listed, "worse.example")
	mu.Unlock()
	testnet.Must(t, s.RefreshBlocklist(ctx))
	wait("worse.example", "NXDOMAIN")
	if now := pidof(); now != pid {
		t.Errorf("unbound restarted for a list change (%s, then %s)", pid, now)
	}
}
