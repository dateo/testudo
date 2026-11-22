package engine

import (
	"context"
	"net"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"layeh.com/radius"

	"github.com/noahzmr/testudo/internal/confstore"
	"github.com/noahzmr/testudo/internal/events"
	"github.com/noahzmr/testudo/internal/model"
	"github.com/noahzmr/testudo/internal/secrets"
)

func credEngine(t *testing.T) *Engine {
	t.Helper()
	dir := t.TempDir()
	store, err := confstore.Open(filepath.Join(dir, "config"))
	if err != nil {
		t.Fatal(err)
	}
	e := &Engine{}
	e.conf.store, e.conf.secrets = store, secrets.Store{Dir: filepath.Join(dir, "secrets")}
	return e
}

// A RADIUS server's credential is tried by asking the server: only the
// right secret gets an answer.
func TestTestCredentialRADIUS(t *testing.T) {
	pc, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	srv := radius.PacketServer{SecretSource: radius.StaticSecretSource([]byte("shared")),
		Handler: radius.HandlerFunc(func(w radius.ResponseWriter, r *radius.Request) {
			w.Write(r.Response(radius.CodeAccessReject))
		})}
	go srv.Serve(pc)
	defer srv.Shutdown(context.Background())

	e := credEngine(t)
	user := func() model.Entity {
		return &model.RADIUSServer{Meta: model.Meta{Name: "nps"}, Enabled: true, Servers: []string{pc.LocalAddr().String()},
			Credential: model.Ref[model.Credential]{ID: "c1"}}
	}
	if err := e.TestCredential(context.Background(), "c1", user()); err == nil || !strings.Contains(err.Error(), "no value") {
		t.Fatalf("without a value: %v", err)
	}
	if _, err := e.ReplaceCredential("c1", []byte("shared")); err != nil {
		t.Fatal(err)
	}
	if err := e.TestCredential(context.Background(), "c1", user()); err != nil {
		t.Fatalf("the right secret: %v", err)
	}
	if _, err := e.ReplaceCredential("c1", []byte("other")); err != nil {
		t.Fatal(err)
	}
	if err := e.TestCredential(context.Background(), "c1", user()); err == nil {
		t.Fatal("a wrong secret passed")
	}
}

// A secret only a peer checks is not tried, and the answer says where to
// look instead.
func TestTestCredentialSaysWhereToLook(t *testing.T) {
	e := credEngine(t)
	if _, err := e.ReplaceCredential("c1", []byte("s3cret")); err != nil {
		t.Fatal(err)
	}
	b := &model.BGPNeighbor{Meta: model.Meta{Name: "upstream"}, SessionCredential: model.Ref[model.Credential]{ID: "c1"}}
	err := e.TestCredential(context.Background(), "c1", b)
	if err == nil || !strings.Contains(err.Error(), "session comes up") {
		t.Fatalf("BGP: %v", err)
	}
	if strings.Contains(err.Error(), "s3cret") {
		t.Fatal("the value is in the answer")
	}
}

// A credential in use that expires soon raises an alert once a day: WARN
// two weeks ahead, ERROR from the day before.
func TestCredentialExpiryAlerts(t *testing.T) {
	e := credEngine(t)
	defer e.conf.store.Close()
	e.bus = events.NewBus(16)
	sub := e.bus.SubscribeKinds(events.KindAnomaly)
	defer sub.Close()
	now := time.Date(2026, 11, 22, 10, 0, 0, 0, time.Local)
	ctx := context.Background()
	c := &model.Credential{Meta: model.Meta{ID: "00000000-0000-4000-8000-0000000000c1", Name: "feed-key"}, Type: "bearer", Expires: "2026-11-27"}
	unused := &model.Credential{Meta: model.Meta{ID: "00000000-0000-4000-8000-0000000000c2", Name: "spare"}, Type: "bearer", Expires: "2026-11-23"}
	src := &model.IntelSource{Meta: model.Meta{ID: "00000000-0000-4000-8000-0000000000a1", Name: "feed"}, URL: "https://feed.example/list.txt",
		Importer: "addresses", Credential: model.Ref[model.Credential]{ID: c.ID}}
	for _, o := range []model.Entity{c, unused, src} {
		if _, err := e.conf.store.Create(ctx, "test", o); err != nil {
			t.Fatal(err)
		}
	}
	next := func() string {
		select {
		case ev := <-sub.C():
			p := ev.Payload.(events.AnomalyPayload)
			return p.Severity + " " + p.Message
		case <-time.After(200 * time.Millisecond):
			return ""
		}
	}
	e.credentialExpiry(e.conf.store.Current(), now)
	if got := next(); got != "WARN credential feed-key expires in 5 days (2026-11-27); used by feed" {
		t.Fatalf("five days ahead: %q", got)
	}
	if got := next(); got != "" {
		t.Fatalf("an unused credential or a second alert: %q", got)
	}
	e.credentialExpiry(e.conf.store.Current(), now.Add(time.Hour))
	if got := next(); got != "" {
		t.Fatalf("the same day again: %q", got)
	}
	e.credentialExpiry(e.conf.store.Current(), now.AddDate(0, 0, 4))
	if got := next(); !strings.HasPrefix(got, "ERROR credential feed-key expires tomorrow") {
		t.Fatalf("the day before: %q", got)
	}
	e.credentialExpiry(e.conf.store.Current(), now.AddDate(0, 0, 6))
	if got := next(); !strings.HasPrefix(got, "ERROR credential feed-key expired on 2026-11-27") {
		t.Fatalf("after: %q", got)
	}
}

// Handing a value to a renderer counts as a use; a test does not.
func TestCredentialLastUsed(t *testing.T) {
	e := credEngine(t)
	if _, err := e.ReplaceCredential("c1", []byte("v")); err != nil {
		t.Fatal(err)
	}
	b := &model.BGPNeighbor{Meta: model.Meta{Name: "upstream"}, SessionCredential: model.Ref[model.Credential]{ID: "c1"}}
	_ = e.TestCredential(context.Background(), "c1", b)
	if _, ok := e.credentialRuntime()["c1"]; ok {
		t.Fatal("a test counted as a use")
	}
	if _, err := e.credentialBytes("c1"); err != nil {
		t.Fatal(err)
	}
	if _, ok := e.credentialRuntime()["c1"]; !ok {
		t.Fatal("a use was not noted")
	}
}
