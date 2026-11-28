package lbstage

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/noahzmr/testudo/internal/lbrender"
	"github.com/noahzmr/testudo/internal/netops"
)

type envFake struct {
	modes []netops.ProxyMode
	envs  []map[string]string
}

func (f *envFake) ProxyControl(mode netops.ProxyMode, _, _ string) error {
	f.modes = append(f.modes, mode)
	f.envs = append(f.envs, nil)
	return nil
}
func (f *envFake) ProxyControlEnv(mode netops.ProxyMode, _, _ string, env map[string]string) error {
	f.modes = append(f.modes, mode)
	f.envs = append(f.envs, env)
	return nil
}
func (f *envFake) ProxyState() (string, error) { return "running", nil }

// TestDNS01Environment: the proxy gets the DNS-01 provider's credential in
// its environment (ADR 0035, DD6), filled in by the stage; a new value
// restarts the proxy, an unchanged one does not; the artifact the stage
// applies never holds the value.
func TestDNS01Environment(t *testing.T) {
	run := &envFake{}
	secret := "tok-1"
	s := &Stage{Runner: run, Dir: t.TempDir(), SecretsDir: t.TempDir(),
		Credential: func(id string) (string, string, error) { return "key-name", secret, nil }}
	res := lbrender.Result{Static: "entryPoints: {}\n", Files: map[string]string{lbrender.StaticFile: "x", lbrender.DynamicFile: "y"},
		Env: []lbrender.EnvVar{{Name: "CF_DNS_API_TOKEN", Credential: "c1", Part: "value"}, {Name: "RFC2136_TSIG_KEY", Credential: "c2", Part: "username"}}}
	raw, _ := json.Marshal(res)
	if strings.Contains(string(raw), "tok-1") {
		t.Fatal("the artifact holds the secret")
	}
	apply := func() {
		t.Helper()
		if err := s.Apply(context.Background(), raw); err != nil {
			t.Fatal(err)
		}
	}
	apply()
	if run.modes[0] != netops.ProxyRestart || run.envs[0]["CF_DNS_API_TOKEN"] != "tok-1" || run.envs[0]["RFC2136_TSIG_KEY"] != "key-name" {
		t.Fatalf("%v %v", run.modes, run.envs)
	}
	apply()
	if run.modes[1] != netops.ProxyEnsure {
		t.Fatalf("an unchanged environment restarted: %v", run.modes)
	}
	secret = "tok-2"
	apply()
	if run.modes[2] != netops.ProxyRestart || run.envs[2]["CF_DNS_API_TOKEN"] != "tok-2" {
		t.Fatalf("a new value did not restart: %v", run.modes)
	}
	if strings.Contains(s.envSum, "tok") {
		t.Fatal("the digest holds the secret")
	}
	// The environment goes: the file is emptied once, then left alone.
	res.Env = nil
	raw, _ = json.Marshal(res)
	apply()
	if run.modes[3] != netops.ProxyRestart || run.envs[3] == nil || len(run.envs[3]) != 0 {
		t.Fatalf("the environment was not removed: %v %v", run.modes, run.envs)
	}
	apply()
	if run.envs[4] != nil {
		t.Fatalf("an empty environment is written again: %v", run.envs)
	}
}
