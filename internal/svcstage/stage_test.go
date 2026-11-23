package svcstage

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"syscall"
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

// A dry run of a VLAN and its scope in one change: the VLAN does not
// exist yet, and Kea's check would refuse the scope on it.
func TestKeaCheckWithoutMissingDevices(t *testing.T) {
	conf := []byte(`{"Dhcp4": {"interfaces-config": {"interfaces": ["lan", "ens3.82"]},
		"subnet4": [{"id": 1, "subnet": "10.66.80.0/24", "interface": "lan"}, {"id": 2, "subnet": "10.66.82.0/24", "interface": "ens3.82"}]}}`)
	out := string(keaWithoutMissing(conf, func(n string) bool { return n == "lan" }))
	for _, want := range []string{`"interfaces": [
        "lan"
      ]`, `"interface": "lan"`} {
		if !strings.Contains(out, want) {
			t.Errorf("lacks %s:\n%s", want, out)
		}
	}
	if strings.Contains(out, "ens3.82") {
		t.Errorf("keeps the missing device:\n%s", out)
	}
}

// A file is written with its mode whatever the umask: the unit's
// UMask=0077 made unbound.conf 0600, and Unbound, running as its own user,
// could not read it again on SIGHUP.
func TestWriteFileIgnoresUmask(t *testing.T) {
	old := syscall.Umask(0o077)
	defer syscall.Umask(old)
	p := filepath.Join(t.TempDir(), "unbound.conf")
	if err := writeFile(p, []byte("server:\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if fi, err := os.Stat(p); err != nil || fi.Mode().Perm() != 0o644 {
		t.Fatalf("mode %v %v", fi.Mode().Perm(), err)
	}
}
