package web

import (
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/dateo/testudo/internal/config"
	"github.com/dateo/testudo/internal/engine"
	"github.com/dateo/testudo/internal/identity"
	"github.com/dateo/testudo/internal/model"
	"github.com/dateo/testudo/internal/storage"
)

func freeAddr(t *testing.T) string {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	return l.Addr().String()
}

// TestImportOnUninitialisedMember: a node started with a cluster's
// addresses but no cluster yet (a seed before cluster/init) answers an
// import, the question whether it is pending and its confirmation at once,
// and the confirmation keeps it (#124).
func TestImportOnUninitialisedMember(t *testing.T) {
	dir := t.TempDir()
	db, err := storage.Open(filepath.Join(dir, "testudo.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	cfg := config.Default()
	cfg.StorageDir = dir
	cfg.ClusterRaft, cfg.ClusterAPI = freeAddr(t), freeAddr(t)
	eng := engine.New(cfg, db, config.NewSettingsStore(filepath.Join(dir, "settings.json")), nil)
	if eng.ConfigStore() == nil {
		t.Skip("the model store did not open")
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	if err := eng.Start(ctx); err != nil {
		t.Fatal(err)
	}
	defer eng.Stop(context.Background())
	if _, forward := eng.ClusterWritable(); forward {
		t.Fatal("an uninitialised member forwards changes")
	}
	s := New(eng, "127.0.0.1:0")
	if err := s.buildMux(); err != nil {
		t.Fatal(err)
	}
	st := eng.ConfigStore()
	role, err := st.Create(ctx, "test", &model.Role{Meta: model.Meta{Name: "seeders"}, Permissions: []string{"*:write", "*:read"}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.Create(ctx, "test", &model.User{Meta: model.Meta{Name: "seed"}, Username: "seed", Source: "local",
		Roles: []model.Ref[model.Role]{{ID: role.GetMeta().ID}}}); err != nil {
		t.Fatal(err)
	}
	call := func(method, path, body string) (int, string) {
		t.Helper()
		login := identity.Login{Source: "local", Username: "seed"}
		p, err := identity.Resolve(s.modelState(), login)
		if err != nil {
			t.Fatal(err)
		}
		w := httptest.NewRecorder()
		s.beginSession(w, &sessionRecord{user: p.Name, role: p.LegacyRole(), principal: p, login: &login, expiresAt: time.Now().Add(time.Hour)})
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		for _, c := range w.Result().Cookies() {
			r.AddCookie(c)
		}
		r.Header.Set("Origin", "http://"+r.Host)
		r.Header.Set("Content-Type", "application/json")
		rw := httptest.NewRecorder()
		done := make(chan struct{})
		go func() { s.mux.ServeHTTP(rw, r); close(done) }()
		select {
		case <-done:
		case <-time.After(10 * time.Second):
			t.Fatalf("%s %s: no answer in 10 s", method, path)
		}
		b, _ := io.ReadAll(rw.Result().Body)
		return rw.Code, string(b)
	}

	code, snapshot := call("GET", "/api/v1/export", "")
	if code != 200 {
		t.Fatalf("export: %d %s", code, snapshot)
	}
	// The import takes this user away again: a change of access, which
	// waits for confirmation.
	if _, err := st.Create(ctx, "test", &model.User{Meta: model.Meta{Name: "carol"}, Username: "carol", Source: "local"}); err != nil {
		t.Fatal(err)
	}
	code, body := call("POST", "/api/v1/import", snapshot)
	var imp struct {
		Pending struct {
			Index    int64     `json:"index"`
			Deadline time.Time `json:"deadline"`
		} `json:"pending"`
	}
	if code != 200 || json.Unmarshal([]byte(body), &imp) != nil || imp.Pending.Index == 0 {
		t.Fatalf("import: %d %s", code, body)
	}
	if left := time.Until(imp.Pending.Deadline); left < 50*time.Second {
		t.Fatalf("the import's answer leaves %v to confirm", left)
	}
	if code, body := call("GET", "/api/v1/apply", ""); code != 200 || !strings.Contains(body, `"index":`) || strings.Contains(body, `"pending":null`) {
		t.Fatalf("apply status: %d %s", code, body)
	}
	if code, body := call("POST", "/api/v1/apply/confirm", ""); code != 204 {
		t.Fatalf("confirm: %d %s", code, body)
	}
	if _, pending := eng.ConfigApply().Pending(); pending {
		t.Fatal("still pending after the confirmation")
	}
}
