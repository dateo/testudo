package radstage

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/dateo/testudo/internal/confstore"
	"github.com/dateo/testudo/internal/model"
	"github.com/dateo/testudo/internal/netops"
	"github.com/dateo/testudo/internal/radrender"
	v3 "github.com/dateo/testudo/internal/radrender/v3"
)

func id(n int) string { return fmt.Sprintf("00000000-0000-4000-8000-%012d", n) }

func meta(n int, name string, scope model.Scope) model.Meta {
	if scope == "" {
		scope = model.ScopeGlobal
	}
	return model.Meta{ID: id(n), Name: name, Scope: scope}
}

type fakeRunner struct {
	mu    sync.Mutex
	modes []netops.DaemonMode
}

func (f *fakeRunner) WritesAllowed() bool { return true }
func (f *fakeRunner) DaemonControl(r netops.DaemonRequest) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.modes = append(f.modes, r.Mode)
	return nil
}
func (f *fakeRunner) DaemonStateOf(netops.DaemonRequest) (string, error) { return "running", nil }
func (f *fakeRunner) count(m netops.DaemonMode) int {
	f.mu.Lock()
	defer f.mu.Unlock()
	n := 0
	for _, x := range f.modes {
		if x == m {
			n++
		}
	}
	return n
}

func (f *fakeRunner) last() netops.DaemonMode {
	f.mu.Lock()
	defer f.mu.Unlock()
	if len(f.modes) == 0 {
		return ""
	}
	return f.modes[len(f.modes)-1]
}

// model builds a site with one node, zone Clients on VLAN 20, a VOSS
// switch, settings for MAB with the fallback, a role and a scope.
func testStore(t *testing.T) *confstore.Store {
	t.Helper()
	store, err := confstore.Open(filepath.Join(t.TempDir(), "config"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	node := model.NodeScope(id(2))
	objs := []model.Entity{
		&model.Site{Meta: meta(1, "fra", "")},
		&model.ClusterNode{Meta: meta(2, "fw-fra-01", ""), Site: model.Ref[model.Site]{ID: id(1)}, Hostname: "fw-fra-01", Address: "10.255.0.1"},
		&model.Zone{Meta: meta(10, "clients", ""), DefaultAction: "drop"},
		&model.Zone{Meta: meta(11, "registration", ""), DefaultAction: "drop"},
		&model.Interface{Meta: meta(20, "lan", node), Device: "eth1"},
		&model.Interface{Meta: meta(21, "lan20", node), Device: "eth1.20", Zone: model.Ref[model.Zone]{ID: id(10)}},
		&model.Interface{Meta: meta(22, "lan900", node), Device: "eth1.900", Zone: model.Ref[model.Zone]{ID: id(11)}},
		&model.VLAN{Meta: meta(23, "v20", node), Enabled: true, Device: "eth1.20", Parent: model.Ref[model.Interface]{ID: id(20)}, VID: 20},
		&model.VLAN{Meta: meta(24, "v900", node), Enabled: true, Device: "eth1.900", Parent: model.Ref[model.Interface]{ID: id(20)}, VID: 900},
		&model.Credential{Meta: meta(30, "sw-secret", ""), Type: "password", ValueSet: true},
		&model.RADIUSClient{Meta: meta(40, "sw-voss", ""), Enabled: true, Addresses: []string{"10.66.20.12"},
			Secret: model.Ref[model.Credential]{ID: id(30)}, Vendor: "voss"},
		&model.NACSettings{Meta: meta(50, "fra", ""), Enabled: true, MAB: true},
		&model.NACRole{Meta: meta(60, "Corporate", ""), Zone: model.Ref[model.Zone]{ID: id(10)}, Identity: true},
		&model.NACRole{Meta: meta(61, "Registration", ""), Zone: model.Ref[model.Zone]{ID: id(11)}, Builtin: "registration"},
		&model.NACScope{Meta: meta(70, "voss", ""), Applies: "switch", Mode: "enforce",
			Client: model.Ref[model.RADIUSClient]{ID: id(40)}, Default: model.Ref[model.NACRole]{ID: id(60)}},
	}
	var ops []confstore.Op
	for _, e := range objs {
		raw, _ := json.Marshal(e)
		ops = append(ops, confstore.Op{Type: confstore.OpCreate, Kind: e.Kind(), ID: e.GetMeta().ID, Object: raw})
	}
	if _, err := store.Commit(context.Background(), "test", "nac", ops); err != nil {
		t.Fatal(err)
	}
	return store
}

func newStage(t *testing.T, run *fakeRunner) *Stage {
	dir := t.TempDir()
	s := &Stage{Runner: run, Dir: dir, LogDir: filepath.Join(dir, "log"),
		Locate: func(*confstore.State) (string, string) { return id(1), id(2) },
		Listen: func(*confstore.State) []string { return []string{"10.66.1.18"} },
		Secret: func(string) (string, error) { return "voss-secret-1", nil },
		Verify: func() error { return nil },
	}
	if image := os.Getenv("TESTUDO_FREERADIUS_IMAGE"); image != "" {
		// The real check: radiusd -XC of Testudo's build on the directory.
		s.CheckConfig = func(ctx context.Context, conf string) error {
			out, err := exec.CommandContext(ctx, "docker", "run", "--rm", "--network", "none",
				"-v", s.dir()+":"+s.dir()+":ro", "--tmpfs", RunDir,
				image, "/usr/lib/testudo/freeradius/sbin/radiusd", "-XC", "-d", conf).CombinedOutput()
			if err != nil {
				return fmt.Errorf("%v: %s", err, lastLines(string(out), 8))
			}
			return nil
		}
	} else {
		s.CheckConfig = func(context.Context, string) error { return nil }
	}
	return s
}

func TestRenderCheckApplyRefresh(t *testing.T) {
	store := testStore(t)
	run := &fakeRunner{}
	s := newStage(t, run)
	ctx := context.Background()
	raw, err := s.Render(store.Current())
	if err != nil {
		t.Fatal(err)
	}
	var a artifact
	json.Unmarshal(raw, &a)
	if !a.Enabled || a.Generation == "" || a.Digest == "" {
		t.Fatalf("artifact: %+v", a)
	}
	if _, ok := a.Files["fallback/quarantine"]; ok {
		t.Error("the quarantine list is a run-time file, not part of the artifact")
	}
	// The VLAN of the role comes from the zone (R3a), per vendor.
	pol := a.Files["policy.d/testudo"].Data
	if !strings.Contains(pol, `&Tunnel-Private-Group-Id += "20"`) || !strings.Contains(pol, `&Tunnel-Private-Group-Id += "900"`) {
		t.Errorf("roles not resolved to VLANs 20 and 900:\n%s", pol)
	}
	if !strings.Contains(string(s.Redact(raw)), "(secret:") || strings.Contains(string(s.Redact(raw)), "voss-secret-1") {
		t.Error("Redact shows the shared secret")
	}
	if err := s.Check(ctx, raw); err != nil {
		t.Fatalf("check: %v", err)
	}
	if err := s.Apply(ctx, raw); err != nil {
		t.Fatal(err)
	}
	if run.last() != netops.DaemonRestart {
		t.Errorf("first apply: %s, want restart", run.last())
	}
	link, _ := os.Readlink(filepath.Join(s.dir(), "active"))
	if link != "conf-"+a.Generation {
		t.Errorf("active -> %s", link)
	}
	fi, err := os.Stat(filepath.Join(s.dir(), link, "clients.conf"))
	if err != nil || fi.Mode().Perm() != 0o640 {
		t.Errorf("clients.conf: %v %v", fi.Mode(), err)
	}
	// The same model again: same generation, the daemon is only ensured.
	raw2, _ := s.Render(store.Current())
	if string(raw2) != string(raw) {
		t.Error("rendering is not deterministic")
	}
	s.Apply(ctx, raw2)
	if run.last() != netops.DaemonEnsure {
		t.Errorf("unchanged apply: %s, want ensure", run.last())
	}

	// Quarantine is a run-time change: Refresh writes the list and reloads.
	ep := &model.NACEndpoint{Meta: meta(80, "laptop", ""), MAC: "B8:27:EB:44:10:C2", Quarantined: true}
	obj, _ := json.Marshal(ep)
	if _, err := store.Commit(ctx, "test", "quarantine", []confstore.Op{{Type: confstore.OpCreate, Kind: ep.Kind(), ID: ep.ID, Object: obj}}); err != nil {
		t.Fatal(err)
	}
	raw3, _ := s.Render(store.Current())
	if string(raw3) != string(raw) {
		t.Error("a quarantine changed the artifact: it would start a countdown")
	}
	confPath := filepath.Join(s.dir(), "active", "radiusd.conf")
	before, _ := os.Stat(confPath)
	if err := s.Refresh(ctx, store.Current()); err != nil {
		t.Fatal(err)
	}
	q, _ := os.ReadFile(filepath.Join(s.dir(), "active", "fallback", "quarantine"))
	if !strings.Contains(string(q), `"b8:27:eb:44:10:c2"`) {
		t.Errorf("refresh: %s", q)
	}
	// The apply restarted FreeRADIUS just now: the reload waits out the
	// time in which FreeRADIUS ignores a HUP, and a second refresh in that
	// time is the same reload.
	if run.last() == netops.DaemonReload {
		t.Error("reloaded right after the restart: FreeRADIUS ignores that")
	}
	s.reload()
	deadline := time.Now().Add(hupGap + 3*time.Second)
	for run.last() != netops.DaemonReload && time.Now().Before(deadline) {
		time.Sleep(50 * time.Millisecond)
	}
	if run.last() != netops.DaemonReload {
		t.Fatalf("no reload after the gap: last %s", run.last())
	}
	if n := run.count(netops.DaemonReload); n != 1 {
		t.Errorf("%d reloads for two refreshes within the gap", n)
	}
	// FreeRADIUS acts on a HUP only when a file its parser read changed.
	if after, _ := os.Stat(confPath); !after.ModTime().After(before.ModTime()) {
		t.Error("radiusd.conf was not touched before the HUP")
	}

	// A mode change is a change of the stage (ADR 0017).
	sc, _ := store.Current().Get(model.KindNACScope, id(70))
	scope := sc.(*model.NACScope)
	scope.Mode = "monitor"
	obj, _ = json.Marshal(scope)
	if _, err := store.Commit(ctx, "test", "monitor", []confstore.Op{{Type: confstore.OpUpdate, Kind: scope.Kind(), ID: scope.ID, Object: obj, IfMatch: scope.Version}}); err != nil {
		t.Fatal(err)
	}
	raw4, _ := s.Render(store.Current())
	var b artifact
	json.Unmarshal(raw4, &b)
	if b.Digest == a.Digest {
		t.Error("a mode change did not change the digest")
	}
	if err := s.Check(ctx, raw4); err != nil {
		t.Fatalf("check after the mode change: %v", err)
	}
	s.Apply(ctx, raw4)
	time.Sleep(10 * time.Millisecond)
	// Two generations are kept: the active one and the one before.
	ents, _ := os.ReadDir(s.dir())
	n := 0
	for _, e := range ents {
		if strings.HasPrefix(e.Name(), "conf-") {
			n++
		}
	}
	if n != 2 {
		t.Errorf("%d generations kept, want 2", n)
	}
}

// TestBuildRefused: a node whose FreeRADIUS is not Testudo's build does not
// enable network access, and says why.
func TestBuildRefused(t *testing.T) {
	store := testStore(t)
	s := newStage(t, &fakeRunner{})
	s.Verify = func() error {
		return fmt.Errorf("FreeRADIUS is not the build shipped with Testudo: sbin/radiusd differs")
	}
	raw, _ := s.Render(store.Current())
	if err := s.Check(context.Background(), raw); err == nil || !strings.Contains(err.Error(), "differs") {
		t.Fatalf("check: %v", err)
	}
}

// TestDisabledStops: without RADIUS clients the daemon is stopped and the
// active configuration removed.
func TestDisabledStops(t *testing.T) {
	store := testStore(t)
	run := &fakeRunner{}
	s := newStage(t, run)
	ctx := context.Background()
	raw, _ := s.Render(store.Current())
	s.Apply(ctx, raw)
	off, _ := json.Marshal(artifact{Enabled: false})
	if err := s.Apply(ctx, off); err != nil {
		t.Fatal(err)
	}
	if run.last() != netops.DaemonStop {
		t.Errorf("disabled: %s", run.last())
	}
	if _, err := os.Lstat(filepath.Join(s.dir(), "active")); err == nil {
		t.Error("active is still there")
	}
}

// otherRendering renders like the real renderer but one file differently,
// as a newer Testudo would for the same model.
type otherRendering struct{ radrender.Renderer }

func (o otherRendering) Render(in radrender.Input) (radrender.Files, error) {
	f, err := o.Renderer.Render(in)
	if err == nil {
		c := f["clients.conf"]
		c.Data = append(append([]byte(nil), c.Data...), "# changed\n"...)
		f["clients.conf"] = c
	}
	return f, err
}

// TestGenerationFollowsTheFiles: the same model rendered differently is a
// new generation, so an upgrade never keeps the old directory's files.
func TestGenerationFollowsTheFiles(t *testing.T) {
	store := testStore(t)
	s := newStage(t, &fakeRunner{})
	gen := func() string {
		raw, err := s.Render(store.Current())
		if err != nil {
			t.Fatal(err)
		}
		var a artifact
		json.Unmarshal(raw, &a)
		return a.Generation
	}
	before := gen()
	s.Renderer = otherRendering{v3.New()}
	if after := gen(); after == before {
		t.Errorf("the generation %s stayed with different files", after)
	}
}
