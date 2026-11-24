package ipsstage

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/noahzmr/testudo/internal/confstore"
	"github.com/noahzmr/testudo/internal/ips"
	"github.com/noahzmr/testudo/internal/model"
	"github.com/noahzmr/testudo/internal/netops"
)

type fakeRunner struct {
	state string
	modes []netops.DaemonMode
}

func (f *fakeRunner) DaemonControl(r netops.DaemonRequest) error {
	f.modes = append(f.modes, r.Mode)
	f.state = "running"
	if r.Mode == netops.DaemonStop {
		f.state = "stopped"
	}
	return nil
}

func (f *fakeRunner) DaemonState(string, string) (string, error) { return f.state, nil }

// TestARunningSuricataIsAdopted: after Testudo restarted, a Suricata that
// ran on (its own unit) with the same configuration is kept, and only what
// changed while Testudo was away is loaded into it.
func TestARunningSuricataIsAdopted(t *testing.T) {
	dir := t.TempDir()
	domains := []string{"a.example", "b.example"}
	stage := func(r *fakeRunner) *Stage {
		return &Stage{Runner: r, Dir: dir, Wait: time.Millisecond, Domains: func(string) []string { return domains }}
	}
	raw, _ := json.Marshal(artifact{Enabled: true, Config: ips.Config{IPS: true, Threads: 1, FailOpen: true, Categories: []string{"malware"}}})

	r := &fakeRunner{state: "stopped"}
	if err := stage(r).Apply(context.Background(), raw); err != nil {
		t.Fatal(err)
	}
	if len(r.modes) != 1 || r.modes[0] != netops.DaemonRestart {
		t.Fatalf("first start: %v", r.modes)
	}

	// Testudo restarts; Suricata runs on with the same files.
	r.modes = nil
	if err := stage(r).Apply(context.Background(), raw); err != nil {
		t.Fatalf("adopting: %v", err)
	}
	if len(r.modes) != 1 || r.modes[0] != netops.DaemonEnsure {
		t.Errorf("adopting a running Suricata: %v", r.modes)
	}

	// A domain came while Testudo was away: it is loaded over the socket
	// (which this test has none of), the running Suricata kept.
	domains = append(domains, "c.example")
	r.modes = nil
	err := stage(r).Apply(context.Background(), raw)
	if err == nil || !strings.Contains(err.Error(), "control socket") {
		t.Errorf("a changed dataset was not loaded into the running Suricata: %v", err)
	}
	if len(r.modes) != 1 || r.modes[0] != netops.DaemonEnsure {
		t.Errorf("modes: %v", r.modes)
	}
}

// TestAppRulesRender: application rules go with the node's IPS policy,
// their aliases resolved (nested ones too); an alias filled at run time is
// refused.
func TestAppRulesRender(t *testing.T) {
	store, err := confstore.Open(filepath.Join(t.TempDir(), "config"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	ctx := context.Background()
	mk := func(n int, name string) model.Meta {
		return model.Meta{ID: fmt.Sprintf("00000000-0000-4000-8000-%012d", n), Name: name}
	}
	ref := func(n int) []model.Ref[model.Alias] {
		return []model.Ref[model.Alias]{{ID: mk(n, "").ID}}
	}
	for _, e := range []model.Entity{
		&model.Zone{Meta: mk(1, "lan"), DefaultAction: "drop"},
		&model.Alias{Meta: mk(2, "inner"), Type: "network", Entries: []string{"10.9.0.0/16"}},
		&model.Alias{Meta: mk(3, "outer"), Type: "network", Entries: []string{"10.1.0.2"}, Members: ref(2)},
		&model.Alias{Meta: mk(4, "feed"), Type: "url_table", URL: "https://lists.example/x.txt"},
		&model.AppRule{Meta: mk(5, "no-ssh"), Enabled: true, Action: "drop", Applications: []string{"ssh"}, Source: model.AliasObjs(ref(3))},
		&model.AppRule{Meta: mk(6, "off"), Action: "drop", Applications: []string{"rdp"}},
	} {
		if _, err := store.Create(ctx, "test", e); err != nil {
			t.Fatalf("create %s: %v", e.GetMeta().Name, err)
		}
	}
	s := &Stage{Dir: t.TempDir()}
	render := func() artifact {
		t.Helper()
		raw, err := s.Render(store.Current())
		if err != nil {
			t.Fatal(err)
		}
		a, _ := decode(raw)
		return a
	}
	if a := render(); a.Enabled || len(a.Apps) != 0 {
		t.Errorf("application rules without an IPS policy: %+v", a)
	}
	if _, err := store.Create(ctx, "test", &model.IPSPolicy{Meta: mk(7, "ips"), Enabled: true, Mode: "ips",
		Zones: []model.Ref[model.Zone]{{ID: mk(1, "").ID}}}); err != nil {
		t.Fatal(err)
	}
	a := render()
	if len(a.Apps) != 1 || a.Apps[0].Name != "no-ssh" || strings.Join(a.Apps[0].Source, ",") != "10.1.0.2,10.9.0.0/16" {
		t.Errorf("application rules: %+v", a.Apps)
	}
	// A run-time alias: the side becomes an address set, its content read
	// when the files are written.
	if _, err := store.Create(ctx, "test", &model.AppRule{Meta: mk(8, "from-feed"), Enabled: true, Action: "drop",
		Applications: []string{"ssh"}, Source: model.AliasObjs(ref(4)), SourceNets: []string{"192.0.2.1"}}); err != nil {
		t.Fatal(err)
	}
	a = render()
	if len(a.AppSets) != 1 || a.AppSets[0].Name != "set1" || a.AppSets[0].Aliases[0] != mk(4, "").ID ||
		strings.Join(a.AppSets[0].Static, ",") != "192.0.2.1" || !a.Config.Reputation {
		t.Fatalf("address sets: %+v", a.AppSets)
	}
	if a.Apps[0].Name != "from-feed" || a.Apps[0].SourceSet != "set1" || len(a.Apps[0].Source) != 0 {
		t.Errorf("rule over a set: %+v", a.Apps[0])
	}
	s.Elements = func() map[string][]string { return map[string][]string{mk(4, "").ID: {"198.51.100.0/24"}} }
	if _, rules, err := s.files(a, s.Dir); err != nil || !rules {
		t.Fatalf("files: %v %v", rules, err)
	}
	rep, _ := os.ReadFile(filepath.Join(s.Dir, ips.ReputationFile))
	if string(rep) != "192.0.2.1,1,1\n198.51.100.0/24,1,1\n" {
		t.Errorf("reputation:\n%s", rep)
	}
	// New content of the alias: the rules are loaded again.
	s.Elements = func() map[string][]string { return map[string][]string{mk(4, "").ID: {"203.0.113.0/24"}} }
	if _, rules, _ := s.files(a, s.Dir); !rules {
		t.Error("new content of a run-time alias was not taken for a change of the rules")
	}
	// Port aliases are no addresses.
	if _, err := store.Create(ctx, "test", &model.Alias{Meta: mk(9, "ports"), Type: "port", Entries: []string{"22"}}); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Create(ctx, "test", &model.AppRule{Meta: mk(10, "by-port"), Enabled: true, Action: "drop",
		Applications: []string{"ssh"}, Destination: model.AliasObjs(ref(9))}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Render(store.Current()); err == nil || !strings.Contains(err.Error(), "is a port alias") {
		t.Errorf("a port alias: %v", err)
	}
}

// TestAnUnchangedConfigurationIsNotCheckedAgain: a change of the model the
// IPS does not read (a host, a user) leaves Suricata's configuration as it
// is; Check then does not run "suricata -T", which with a full rule set
// takes as long as a start (some 100 seconds on the scan lab's nodes, on
// every member, for every change). A changed configuration is checked.
func TestAnUnchangedConfigurationIsNotCheckedAgain(t *testing.T) {
	r := &fakeRunner{state: "stopped"}
	s := &Stage{Runner: r, Dir: t.TempDir(), Wait: time.Millisecond}
	raw, _ := json.Marshal(artifact{Enabled: true, Config: ips.Config{IPS: true, Threads: 1, FailOpen: true}})
	if err := s.Apply(context.Background(), raw); err != nil {
		t.Fatal(err)
	}
	// Running with these files: nothing to check, and no Suricata here to
	// check it with either.
	if err := s.Check(context.Background(), raw); err != nil {
		t.Errorf("the configuration that runs was checked again: %v", err)
	}
	if _, err := exec.LookPath(suricataBin()); err == nil {
		t.Skip("Suricata is installed here: a changed configuration would pass its check")
	}
	changed, _ := json.Marshal(artifact{Enabled: true, Config: ips.Config{IPS: true, Threads: 1, FailOpen: true, HomeNet: []string{"10.1.0.0/16"}}})
	if err := s.Check(context.Background(), changed); err == nil {
		t.Error("a changed configuration was not checked")
	}
	// Stopped, the same files are checked again before Suricata starts.
	r.state = "stopped"
	if err := s.Check(context.Background(), raw); err == nil {
		t.Error("the configuration of a stopped Suricata was not checked")
	}
}
