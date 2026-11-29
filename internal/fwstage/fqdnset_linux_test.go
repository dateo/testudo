//go:build linux

package fwstage

import (
	"encoding/json"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/noahzmr/testudo/internal/confapply"
	"github.com/noahzmr/testudo/internal/confstore"
	"github.com/noahzmr/testudo/internal/model"
	"github.com/noahzmr/testudo/internal/netops"
	"github.com/noahzmr/testudo/internal/testnet"
)

// TestNetnsFQDNSetUpdatedInPlace: a rule naming an fqdn alias (ADR 0035,
// DD5) matches what the name resolves to; when the answer changes, the
// alias's set is filled again in place: the rules keep their handles and
// counters, nothing is reloaded and nothing waits for a confirmation.
func TestNetnsFQDNSetUpdatedInPlace(t *testing.T) {
	if testnet.Isolate(t) {
		return
	}
	if _, err := exec.LookPath("nft"); err != nil {
		t.Skip("nft is not installed")
	}
	dir := t.TempDir()
	nw := &netops.Writer{AllowWrites: true}
	if !nw.NftAvailable() {
		t.Fatal("nft cannot load rulesets here")
	}
	resolved := []string{"198.51.100.7", "2001:db8::7"}
	stage := &Stage{Runner: nw, ProtectedTCPPorts: []int{22}, Locate: func(*confstore.State) (string, string) { return id(siteN), id(nodeN) }}
	stage.Elements = func(*confstore.State) map[string][]string { return map[string][]string{id(33): resolved} }
	store, err := confstore.Open(filepath.Join(dir, "config"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	eng, err := confapply.New(store, confapply.Options{Dir: dir, Window: 700 * time.Millisecond}, stage)
	if err != nil {
		t.Fatal(err)
	}
	if err := eng.Start(ctx); err != nil {
		t.Fatal(err)
	}
	var ops []confstore.Op
	for _, e := range []model.Entity{
		&model.Site{Meta: meta(siteN, "hq")},
		&model.ClusterNode{Meta: meta(nodeN, "fw1"), Site: model.Ref[model.Site]{ID: id(siteN)}, Hostname: "fw1", Address: "10.0.0.1"},
		&model.FirewallPolicy{Meta: meta(40, "default"), DefaultDeny: true, AllowEstablished: true},
		&model.Alias{Meta: meta(33, "my-phone"), Type: "fqdn", Entries: []string{"phone.example.org"}},
		&model.FilterRule{Meta: meta(50, "ssh-from-phone"), Sequence: 10, Enabled: true, Action: "accept",
			ToZones: []model.Ref[model.Zone]{{ID: model.ThisFirewall}}, Protocol: "tcp", FromAddresses: model.RefMatches(id(33)), Services: model.LiteralMatches("2222")},
	} {
		obj, _ := json.Marshal(e)
		ops = append(ops, confstore.Op{Type: confstore.OpCreate, Kind: e.Kind(), ID: e.GetMeta().ID, Object: obj})
	}
	if _, err := eng.Apply(ctx, "test", "fqdn", ops); err != nil {
		t.Fatal(err)
	}
	if err := eng.Confirm("test"); err != nil {
		t.Fatal(err)
	}
	nft := func(args ...string) string {
		out, _ := exec.Command("nft", args...).CombinedOutput()
		return string(out)
	}
	// The rule's handles only: a reload gives it new ones; counters may
	// move on their own.
	handles := regexp.MustCompile(`comment "` + id(50) + `" # handle \d+`)
	before := handles.FindAllString(nft("-a", "list", "table", "inet", "testudo"), -1)
	if len(before) != 2 {
		t.Fatalf("the rule is not in the table:\n%s", nft("-a", "list", "table", "inet", "testudo"))
	}
	sets := nft("list", "sets", "inet")
	if !strings.Contains(sets, "198.51.100.7") || !strings.Contains(sets, "2001:db8::7") {
		t.Fatalf("the set lacks the name's addresses:\n%s", sets)
	}

	// The name moves.
	resolved = []string{"198.51.100.9"}
	if err := stage.Refresh(store.Current()); err != nil {
		t.Fatal(err)
	}
	if _, pending := eng.Pending(); pending {
		t.Error("a new answer waits for a confirmation")
	}
	sets = nft("list", "sets", "inet")
	if strings.Contains(sets, "198.51.100.7") || !strings.Contains(sets, "198.51.100.9") || strings.Contains(sets, "2001:db8::7") {
		t.Fatalf("the set was not filled again:\n%s", sets)
	}
	after := handles.FindAllString(nft("-a", "list", "table", "inet", "testudo"), -1)
	if strings.Join(before, "\n") != strings.Join(after, "\n") {
		t.Errorf("the rules were loaded again:\n%s\n---\n%s", strings.Join(before, "\n"), strings.Join(after, "\n"))
	}
}
