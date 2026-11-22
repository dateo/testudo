package ipsstage

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/noahzmr/testudo/internal/ips"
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
