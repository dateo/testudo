package ipsstage

import (
	"context"
	"encoding/json"
	"fmt"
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
		&model.AppRule{Meta: mk(5, "no-ssh"), Enabled: true, Action: "drop", Applications: []string{"ssh"}, Source: ref(3)},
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
	if _, err := store.Create(ctx, "test", &model.AppRule{Meta: mk(8, "from-feed"), Enabled: true, Action: "drop",
		Applications: []string{"ssh"}, Source: ref(4)}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Render(store.Current()); err == nil || !strings.Contains(err.Error(), "host and network aliases") {
		t.Errorf("a run-time alias: %v", err)
	}
}
