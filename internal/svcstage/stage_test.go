package svcstage

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"

	"github.com/dateo/testudo/internal/confstore"
	"github.com/dateo/testudo/internal/netops"
	"github.com/dateo/testudo/internal/svcrender"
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

type modes struct {
	got  []netops.DaemonMode
	name string // the daemon recorded; empty is unbound
}

func (m *modes) DaemonControl(r netops.DaemonRequest) error {
	if name := m.name; r.Name == name || name == "" && r.Name == svcrender.DaemonUnbound {
		m.got = append(m.got, r.Mode)
	}
	return nil
}
func (m *modes) DaemonState(string, string) (string, error) { return "running", nil }

// unbound binds its addresses only at a start: a configuration that
// listens on a new address restarts it, any other change reloads it (a
// reload with a new interface: "cannot update ACL on non-configured
// interface", and unbound exits).
func TestUnboundRestartsForNewAddresses(t *testing.T) {
	dir := t.TempDir()
	m := &modes{}
	s := &Stage{Runner: m, Dir: dir, RunDir: dir}
	conf := func(extra string, addrs ...string) string {
		b := "server:\n"
		for _, a := range addrs {
			b += "  interface: " + a + "\n  interface-action: " + a + " allow\n"
		}
		return b + extra
	}
	apply := func(body string) {
		t.Helper()
		raw, _ := json.Marshal(svcrender.Result{Daemons: []string{svcrender.DaemonUnbound}, Files: map[string]string{svcrender.ConfOf[svcrender.DaemonUnbound]: body}})
		if err := s.Apply(context.Background(), raw); err != nil {
			t.Fatal(err)
		}
	}
	apply(conf("", "192.168.1.1", "127.0.0.1"))
	apply(conf("  local-data: \"nas.lan. A 192.168.1.10\"\n", "192.168.1.1", "127.0.0.1"))
	apply(conf("  local-data: \"nas.lan. A 192.168.1.10\"\n", "192.168.1.1", "127.0.0.1"))
	apply(conf("  local-data: \"nas.lan. A 192.168.1.10\"\n", "192.168.1.1", "192.168.50.1", "127.0.0.1"))
	want := []netops.DaemonMode{netops.DaemonRestart, netops.DaemonReload, netops.DaemonEnsure, netops.DaemonRestart}
	if len(m.got) != len(want) {
		t.Fatalf("modes %v, want %v", m.got, want)
	}
	for i := range want {
		if m.got[i] != want[i] {
			t.Fatalf("modes %v, want %v", m.got, want)
		}
	}
	if listensChanged("  interface: a\n  interface: b\n", "  interface: b\n  interface: a\n") {
		t.Fatal("the order of the addresses is no change")
	}
}

// Kea looks for its interfaces only at a start: a scope on a bridge made
// in the same change restarts it; a change of the scopes alone reloads it
// (the box test of the guest network: the reload refused br-guest as "not
// present in the system" and Kea served the old configuration).
func TestKeaRestartsForNewInterfaces(t *testing.T) {
	dir := t.TempDir()
	m := &modes{name: svcrender.DaemonKea4}
	s := &Stage{Runner: m, Dir: dir, RunDir: dir}
	conf := func(lease int, ifaces ...string) string {
		b, _ := json.Marshal(map[string]any{"Dhcp4": map[string]any{"valid-lifetime": lease,
			"interfaces-config": map[string]any{"interfaces": ifaces}}})
		return string(b)
	}
	apply := func(body string) {
		t.Helper()
		raw, _ := json.Marshal(svcrender.Result{Daemons: []string{svcrender.DaemonKea4}, Files: map[string]string{svcrender.ConfOf[svcrender.DaemonKea4]: body}})
		if err := s.Apply(context.Background(), raw); err != nil {
			t.Fatal(err)
		}
	}
	apply(conf(3600, "port2", "wlp7s0"))
	apply(conf(7200, "wlp7s0", "port2"))
	apply(conf(7200, "port2", "wlp7s0", "br-guest"))
	want := []netops.DaemonMode{netops.DaemonRestart, netops.DaemonReload, netops.DaemonRestart}
	if fmt.Sprint(m.got) != fmt.Sprint(want) {
		t.Fatalf("modes %v, want %v", m.got, want)
	}
	if !keaIfacesChanged("not json", conf(1, "a")) {
		t.Fatal("an unreadable file is no change")
	}
}
