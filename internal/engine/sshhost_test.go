package engine

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/crypto/ssh"

	"github.com/noahzmr/testudo/internal/confstore"
	"github.com/noahzmr/testudo/internal/model"
	"github.com/noahzmr/testudo/internal/secrets"
	"github.com/noahzmr/testudo/internal/sshca"
	"github.com/noahzmr/testudo/internal/storage"
)

// TestSSHHostCert: an ssh resource's host key is signed for its names,
// virtual addresses and target address; the known_hosts line names all of
// them for the host CA; a resource without a host key gets none
// (docs/decisions/0036-access-by-name.md, DA6).
func TestSSHHostCert(t *testing.T) {
	dir := t.TempDir()
	store, err := confstore.Open(filepath.Join(dir, "config"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	pub, _, _ := ed25519.GenerateKey(rand.Reader)
	sshPub, _ := ssh.NewPublicKey(pub)
	hostKey := strings.TrimSpace(string(ssh.MarshalAuthorizedKey(sshPub))) + " root@db1"
	id := func(n int) string { return fmt.Sprintf("00000000-0000-4000-8000-%012d", n) }
	ctx := context.Background()
	for _, e := range []model.Entity{
		&model.AccessResource{Meta: model.Meta{ID: id(1), Name: "db"}, Type: "ssh", Target: "10.50.0.20", Names: []string{"DB1.corp.example"},
			Protocol: "tcp", Ports: "22", HostKey: hostKey},
		&model.AccessResource{Meta: model.Meta{ID: id(2), Name: "jump"}, Type: "ssh", Target: "10.50.0.21", Reach: model.ReachDirect, Protocol: "tcp", Ports: "22", HostKey: hostKey},
		&model.AccessResource{Meta: model.Meta{ID: id(3), Name: "nokey"}, Type: "ssh", Target: "10.50.0.22", Names: []string{"nokey.corp.example"}, Protocol: "tcp", Ports: "22"},
	} {
		if _, err := store.Create(ctx, "test", e); err != nil {
			t.Fatalf("create %s: %v", e.GetMeta().Name, err)
		}
	}
	e := &Engine{}
	e.cfg.StorageDir = dir
	e.conf.secrets = secrets.Store{Dir: filepath.Join(dir, "secrets")}
	e.conf.store = store
	db0, err := storage.Open(filepath.Join(dir, "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db0.Close() })
	e.store = db0
	db, _ := store.Current().Get(model.KindAccessResource, id(1))
	vip := db.(*model.AccessResource).VirtualAddresses

	cert, principals, _, err := e.IssueSSHHostCert(ctx, "admin", id(1))
	if err != nil {
		t.Fatal(err)
	}
	want := append(append([]string{"db1.corp.example"}, vip...), "10.50.0.20")
	if strings.Join(principals, ",") != strings.Join(want, ",") {
		t.Fatalf("principals %v, want %v", principals, want)
	}
	c, err := sshca.Parse(cert)
	if err != nil || c.CertType != ssh.HostCert || string(c.Key.Marshal()) != string(sshPub.Marshal()) {
		t.Fatalf("certificate: %v %+v", err, c)
	}
	// Kept: the resource's state is ok; the other with a host key has none yet (issue #13).
	states := map[string]string{}
	for _, st := range e.HostCertStatuses(ctx) {
		states[st.Name] = st.State
	}
	if states["db"] != HostCertOK || states["jump"] != HostCertNone || len(states) != 2 {
		t.Fatalf("states after issuing: %v", states)
	}
	// Another member (its own database, the same replicated secret store)
	// sees what this one issued (issue #21).
	other := &Engine{}
	other.cfg.StorageDir = t.TempDir()
	other.conf.store = store
	other.conf.secrets = e.conf.secrets
	for _, st := range other.HostCertStatuses(ctx) {
		if st.Name == "db" && st.State != HostCertOK {
			t.Fatalf("the other member: %+v", st)
		}
	}
	if oca, err := other.SSHCA(); err != nil || oca.HostPublicKey() != func() string { c, _ := e.SSHCA(); return c.HostPublicKey() }() {
		t.Fatalf("the other member signs with another host CA: %v", err)
	}
	if _, _, _, err := e.IssueSSHHostCert(ctx, "admin", id(3)); err == nil {
		t.Fatal("signed for a resource without a host key")
	}
	ca, _ := e.SSHCA()
	line := e.SSHKnownHosts()
	for _, p := range append(want, "10.50.0.21") {
		if !strings.Contains(line, p) {
			t.Errorf("known_hosts lacks %s: %s", p, line)
		}
	}
	if !strings.HasPrefix(line, "@cert-authority ") || !strings.HasSuffix(line, ca.HostPublicKey()) || strings.Contains(line, "nokey") {
		t.Fatalf("known_hosts: %s", line)
	}
}
