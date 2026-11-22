package engine

import (
	"context"
	"net"
	"path/filepath"
	"strings"
	"testing"

	"layeh.com/radius"

	"github.com/noahzmr/testudo/internal/confstore"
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
