package svcstage

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/noahzmr/testudo/internal/confstore"
	"github.com/noahzmr/testudo/internal/netops"
	"github.com/noahzmr/testudo/internal/svcrender"
)

// TestRedactHidesSNMPPasswords: the plan shows the artifact through
// Redact, which must not carry an SNMPv3 user's passwords.
func TestRedactHidesSNMPPasswords(t *testing.T) {
	res := svcrender.Result{Files: map[string]string{
		svcrender.SNMPConf:   "createUser nms SHA-256 \"auth-secret-1\" AES \"priv-secret-1\"\nrouser nms priv -V all\n",
		svcrender.ChronyConf: "server pool.ntp.org iburst\n",
	}}
	raw, _ := json.Marshal(res)
	out := string((&Stage{}).Redact(raw))
	for _, secret := range []string{"auth-secret-1", "priv-secret-1"} {
		if strings.Contains(out, secret) {
			t.Fatalf("redacted artifact still holds %q:\n%s", secret, out)
		}
	}
	for _, kept := range []string{"createUser nms SHA-256", "rouser nms priv", "pool.ntp.org"} {
		if !strings.Contains(out, kept) {
			t.Errorf("redaction lost %q:\n%s", kept, out)
		}
	}
}

// TestNoServicesNeedNoWrites: with nothing to run and writes turned off,
// the stage has nothing to do and says so without an error.
func TestNoServicesNeedNoWrites(t *testing.T) {
	store, err := confstore.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	dir := t.TempDir()
	s := &Stage{Runner: &netops.Writer{AllowWrites: false}, Dir: dir, RunDir: dir}
	raw, err := s.Render(store.Current())
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if err := s.Check(ctx, raw); err != nil {
		t.Fatal(err)
	}
	if err := s.Apply(ctx, raw); err != nil {
		t.Fatalf("apply of no services with writes off: %v", err)
	}
	if err := s.Healthy(ctx); err != nil {
		t.Fatal(err)
	}
}
