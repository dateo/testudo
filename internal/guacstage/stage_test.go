package guacstage

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/dateo/testudo/internal/confstore"
	"github.com/dateo/testudo/internal/model"
	"github.com/dateo/testudo/internal/netops"
)

type fakeRunner struct {
	calls []string
	state string
}

func (f *fakeRunner) DaemonControl(req netops.DaemonRequest) error {
	f.calls = append(f.calls, string(req.Mode)+" "+strings.Join(req.Options, ","))
	switch req.Mode {
	case netops.DaemonStop:
		f.state = "stopped"
	default:
		f.state = "running"
	}
	return nil
}

func (f *fakeRunner) DaemonStateOf(netops.DaemonRequest) (string, error) { return f.state, nil }

const (
	gw1 = "11111111-1111-4111-8111-111111111111"
	gw2 = "22222222-2222-4222-8222-222222222222"
)

func commit(t *testing.T, store *confstore.Store, ops ...confstore.Op) {
	t.Helper()
	if _, err := store.Commit(context.Background(), "t", "test", ops); err != nil {
		t.Fatal(err)
	}
}

func gwOp(typ confstore.OpType, g *model.RemoteGateway) confstore.Op {
	b, _ := json.Marshal(g)
	return confstore.Op{Type: typ, Kind: model.KindRemoteGateway, ID: g.ID, Object: b, IfMatch: g.Version}
}

// TestGuacdFollowsTheModel: a managed gateway starts guacd on its address,
// a change of the address restarts it, an external one or none stops it.
func TestGuacdFollowsTheModel(t *testing.T) {
	defer syscall.Umask(syscall.Umask(0o077))
	store, err := confstore.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	run := &fakeRunner{state: "stopped"}
	s := &Stage{Runner: run, Dir: t.TempDir(), Dial: func(context.Context, string) error { return nil }}
	ctx := context.Background()
	apply := func() Result {
		t.Helper()
		raw, err := s.Render(store.Current())
		if err != nil {
			t.Fatal(err)
		}
		if err := s.Check(ctx, raw); err != nil {
			t.Fatal(err)
		}
		if err := s.Apply(ctx, raw); err != nil {
			t.Fatal(err)
		}
		if err := s.Healthy(ctx); err != nil {
			t.Fatal(err)
		}
		return *s.Applied()
	}

	if r := apply(); r.Gateway != "" || len(run.calls) != 0 {
		t.Fatalf("without a gateway: %+v %v", r, run.calls)
	}
	g := &model.RemoteGateway{Meta: model.Meta{ID: gw1, Name: "local", Scope: model.ScopeGlobal}, Enabled: true, Mode: model.GatewayManaged}
	commit(t, store, gwOp(confstore.OpCreate, g))
	r := apply()
	if r.Gateway != gw1 || r.Listen != "127.0.0.1:4822" || !strings.Contains(r.Conf, "bind_host = 127.0.0.1\nbind_port = 4822") {
		t.Fatalf("managed: %+v", r)
	}
	if strings.Join(run.calls, ";") != "ensure listen:127.0.0.1:4822" {
		t.Fatalf("calls: %v", run.calls)
	}
	conf, _ := os.ReadFile(filepath.Join(s.Dir, ConfFile))
	if string(conf) != r.Conf {
		t.Fatalf("guacd.conf: %q", conf)
	}
	// guacd (another user) reads it, whatever Testudo's umask: its unit
	// sets 0077, the test process sets it below.
	if fi, err := os.Stat(filepath.Join(s.Dir, ConfFile)); err != nil || fi.Mode().Perm() != 0o644 {
		t.Fatalf("guacd.conf mode: %v %v", fi.Mode(), err)
	}
	// Again, unchanged: ensure only.
	apply()
	if run.calls[len(run.calls)-1] != "ensure listen:127.0.0.1:4822" {
		t.Fatalf("calls: %v", run.calls)
	}
	// Another address restarts it.
	cur, _ := store.Current().Get(model.KindRemoteGateway, gw1)
	g = cur.(*model.RemoteGateway)
	g.Listen = "127.0.0.1:5822"
	commit(t, store, gwOp(confstore.OpUpdate, g))
	apply()
	if run.calls[len(run.calls)-1] != "restart listen:127.0.0.1:5822" {
		t.Fatalf("calls: %v", run.calls)
	}
	// A node-scoped external gateway is narrower: guacd stops.
	node := "33333333-3333-4333-8333-333333333333"
	s.Locate = func(*confstore.State) (string, string) { return "", node }
	ext := &model.RemoteGateway{Meta: model.Meta{ID: gw2, Name: "corp", Scope: model.NodeScope(node)}, Mode: model.GatewayExternal,
		Enabled: true, URL: "https://guac.example", APIUser: "api", APICredential: model.Ref[model.Credential]{ID: "44444444-4444-4444-8444-444444444444"}}
	site := "55555555-5555-4555-8555-555555555555"
	sb, _ := json.Marshal(&model.Site{Meta: model.Meta{ID: site, Name: "hq", Scope: model.ScopeGlobal}})
	nb, _ := json.Marshal(&model.ClusterNode{Meta: model.Meta{ID: node, Name: "fw1", Scope: model.ScopeGlobal},
		Site: model.Ref[model.Site]{ID: site}, Hostname: "fw1", Address: "10.1.0.1"})
	commit(t, store, confstore.Op{Type: confstore.OpCreate, Kind: model.KindSite, ID: site, Object: sb},
		confstore.Op{Type: confstore.OpCreate, Kind: model.KindClusterNode, ID: node, Object: nb})
	b, _ := json.Marshal(&model.Credential{Meta: model.Meta{ID: ext.APICredential.ID, Name: "api", Scope: model.ScopeGlobal}, Type: "password"})
	commit(t, store, confstore.Op{Type: confstore.OpCreate, Kind: model.KindCredential, ID: ext.APICredential.ID, Object: b}, gwOp(confstore.OpCreate, ext))
	if r := apply(); r.Gateway != "" || run.calls[len(run.calls)-1] != "stop " || run.state != "stopped" {
		t.Fatalf("external: %+v %v", r, run.calls)
	}
	if _, err := os.Stat(filepath.Join(s.Dir, ConfFile)); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("guacd.conf left behind")
	}
	// Stopped already: nothing to do.
	n := len(run.calls)
	apply()
	if len(run.calls) != n {
		t.Fatalf("calls: %v", run.calls)
	}
}

func TestCheckWantsGuacd(t *testing.T) {
	raw, _ := json.Marshal(Result{Gateway: gw1, Listen: "127.0.0.1:4822"})
	s := &Stage{Runner: &fakeRunner{state: "missing"}, Dir: t.TempDir()}
	if err := s.Check(context.Background(), raw); err == nil || !strings.Contains(err.Error(), "not installed") {
		t.Fatalf("missing guacd: %v", err)
	}
	s = &Stage{Dir: t.TempDir()}
	if err := s.Check(context.Background(), raw); err == nil {
		t.Fatal("no privileges passed")
	}
}

func TestHealthyWantsAnAnswer(t *testing.T) {
	settle, poll = 50*time.Millisecond, 10*time.Millisecond
	defer func() { settle, poll = 10*time.Second, 250*time.Millisecond }()
	s := &Stage{Runner: &fakeRunner{state: "running"}, Dir: t.TempDir(),
		Dial: func(context.Context, string) error { return errors.New("refused") }}
	s.applied = &Result{Gateway: gw1, Listen: "127.0.0.1:4822"}
	if err := s.Healthy(context.Background()); err == nil || !strings.Contains(err.Error(), "does not answer") {
		t.Fatalf("healthy: %v", err)
	}
	s.Runner = &fakeRunner{state: "stopped"}
	if err := s.Healthy(context.Background()); err == nil || !strings.Contains(err.Error(), "not running") {
		t.Fatalf("healthy: %v", err)
	}
}

func TestPrune(t *testing.T) {
	dir := t.TempDir()
	now := time.Now()
	mk := func(name string, age time.Duration, size int) {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, make([]byte, size), 0o640); err != nil {
			t.Fatal(err)
		}
		_ = os.Chtimes(p, now.Add(-age), now.Add(-age))
	}
	mk("old", 40*24*time.Hour, 10)
	mk("mid", 2*24*time.Hour, 1<<20)
	mk("new", time.Hour, 1<<20)
	if n, err := Prune(dir, 30, 0, now); err != nil || n != 1 {
		t.Fatalf("days: %d %v", n, err)
	}
	if n, err := Prune(dir, 30, 1, now); err != nil || n != 1 {
		t.Fatalf("size: %d %v", n, err)
	}
	left, _ := os.ReadDir(dir)
	if len(left) != 1 || left[0].Name() != "new" {
		t.Fatalf("left: %v", left)
	}
	if n, err := Prune(filepath.Join(dir, "none"), 1, 1, now); err != nil || n != 0 {
		t.Fatalf("missing dir: %d %v", n, err)
	}
}
