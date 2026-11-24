//go:build linux

package fwstage

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/noahzmr/testudo/internal/confstore"
	"github.com/noahzmr/testudo/internal/model"
	"github.com/noahzmr/testudo/internal/netops"
	"github.com/noahzmr/testudo/internal/testnet"
)

func scaleN(small, large int) int {
	if os.Getenv("TESTUDO_SCALE") != "" {
		return large
	}
	return small
}

// TestScaleOnARealKernel: a ruleset with many rules and a large run-time
// set loads in one transaction, and a change of the set's content loads
// again in reasonable time. The timings are logged.
func TestScaleOnARealKernel(t *testing.T) {
	if testnet.Isolate(t) {
		return
	}
	if _, err := exec.LookPath("nft"); err != nil {
		t.Skip("nft is not installed")
	}
	rules, elements := scaleN(300, 3000), scaleN(50000, 500000)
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
		&model.FirewallPolicy{Meta: meta(40, "default"), DefaultDeny: true, AllowEstablished: true, FlowOffload: true},
		&model.Alias{Meta: meta(38, "feed"), Type: "intel", Entries: []string{"category:attacker"}},
	}
	for i := 0; i < rules; i++ {
		objs = append(objs, &model.FilterRule{Meta: meta(200000+i, fmt.Sprintf("rule-%d", i)), Sequence: i, Enabled: true, Action: "accept",
			Direction: "forward", Protocol: "tcp", SourceZone: zone(10), DestinationZone: zone(11),
			Destination: model.LiteralMatches(fmt.Sprintf("10.%d.%d.0/24", i/256, i%256)), Services: model.LiteralMatches(fmt.Sprint(1024 + i))})
	}
	objs = append(objs, &model.FilterRule{Meta: meta(199999, "drop-feed"), Sequence: 0, Enabled: true, Action: "drop", Direction: "forward",
		Protocol: "any", Destination: model.RefMatches(alias(38).ID)})
	start := time.Now()
	for _, e := range objs {
		if _, err := store.Create(context.Background(), "test", e); err != nil {
			t.Fatalf("create %s: %v", e.GetMeta().Name, err)
		}
	}
	t.Logf("%d objects stored in %v", len(objs), time.Since(start))
	set := func(offset int) []string {
		out := make([]string, elements)
		for i := range out {
			// Every other /24, so the kernel cannot merge them.
			j := 2 * (i + offset)
			out[i] = fmt.Sprintf("%d.%d.%d.0/24", 100+j/65536, (j/256)%256, j%256)
		}
		return out
	}
	content := set(0)
	nw := &netops.Writer{AllowWrites: true}
	stage := &Stage{Runner: nw, ProtectedTCPPorts: []int{22}, Locate: func(*confstore.State) (string, string) { return id(siteN), id(nodeN) },
		Elements: func(*confstore.State) map[string][]string { return map[string][]string{id(38): content} }}
	ctx := context.Background()
	start = time.Now()
	raw, err := stage.Render(store.Current())
	testnet.Must(t, err)
	rendered := time.Since(start)
	start = time.Now()
	testnet.Must(t, stage.Check(ctx, raw))
	checked := time.Since(start)
	start = time.Now()
	testnet.Must(t, stage.Apply(ctx, raw))
	applied := time.Since(start)
	testnet.Must(t, stage.Healthy(ctx))
	// A new version of the list: a tenth of it changes.
	content = set(elements / 10)
	start = time.Now()
	testnet.Must(t, stage.Refresh(store.Current()))
	refreshed := time.Since(start)
	out, _ := exec.Command("nft", "list", "table", "inet", "testudo").CombinedOutput()
	t.Logf("%d rules, %d set elements, %d KiB ruleset: render %v, check %v, load %v, reload after a list change %v",
		rules, elements, len(raw)>>10, rendered, checked, applied, refreshed)
	if !strings.Contains(string(out), id(200000+rules-1)) || !strings.Contains(string(out), content[len(content)-1]) {
		t.Error("the kernel does not hold the whole ruleset")
	}
	if applied > 2*time.Minute || refreshed > 2*time.Minute {
		t.Errorf("too slow: load %v, reload %v", applied, refreshed)
	}
}
