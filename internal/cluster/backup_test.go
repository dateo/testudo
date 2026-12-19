package cluster

import (
	"bytes"
	"path/filepath"
	"testing"
	"time"

	"github.com/dateo/testudo/internal/backup"
	"github.com/dateo/testudo/internal/confstore"
	"github.com/dateo/testudo/internal/secrets"
)

// TestBackupBringsALostClusterBack: a member's backup holds the consensus
// state. Every member is lost; the backup is restored on a new machine with
// its consensus state, recovered as a cluster of one with the same
// identity and replicated state, and a new member joins it.
func TestBackupBringsALostClusterBack(t *testing.T) {
	a, b, c := trio(t)
	l := leaderOf(t, a, b, c)
	// On the voters' authorities (ADR 0050): the recovered member signs
	// with its own.
	for _, n := range []*box{a, b, c} {
		n := n
		wait(t, n.id+" sees the move done", func() bool { return moved(n, "a", "b", "c") })
	}
	for _, n := range []string{"one", "two", "three"} {
		if _, err := l.store.Create(ctx, "alice", alias(n)); err != nil {
			t.Fatal(err)
		}
	}
	want := l.store.Current().Index()
	var follower *box
	for _, n := range []*box{a, b, c} {
		if n != l {
			follower = n
			break
		}
	}
	wait(t, "the follower has the changes", func() bool { return follower.store.Current().Index() == want })
	// The backup is made on a follower, while it runs.
	if err := follower.mgr.Snapshot(); err != nil {
		t.Fatal(err)
	}
	pass := []byte("a long backup passphrase")
	var archive bytes.Buffer
	m, err := backup.Create(&archive, follower.dir, pass)
	if err != nil {
		t.Fatal(err)
	}
	if m.Snapshot == "" || m.ModelIndex != want {
		t.Fatalf("manifest %+v", m)
	}
	// Everything is lost.
	for _, n := range []*box{a, b, c} {
		n.down()
	}
	// Without --cluster the archive restores the node only.
	plain := t.TempDir()
	if _, err := backup.Restore(bytes.NewReader(archive.Bytes()), plain, pass, backup.RestoreOptions{}); err != nil {
		t.Fatal(err)
	}
	if matches, _ := filepath.Glob(filepath.Join(plain, "cluster", "*")); len(matches) != 0 {
		t.Errorf("a plain restore wrote %v", matches)
	}
	// With it, the member comes back as a cluster of one.
	dir := t.TempDir()
	if _, err := backup.Restore(bytes.NewReader(archive.Bytes()), dir, pass, backup.RestoreOptions{Cluster: true}); err != nil {
		t.Fatal(err)
	}
	r := &box{id: follower.id, dir: dir}
	r.cfg = follower.cfg
	r.cfg.Dir, r.cfg.RaftBind, r.cfg.APIBind = filepath.Join(dir, "cluster"), freeAddr(t), freeAddr(t)
	r.cfg.RaftAdvertise, r.cfg.APIAdvertise = "", ""
	// testudo cluster recover, with the daemon stopped.
	store, err := confstore.Open(filepath.Join(dir, "config"))
	if err != nil {
		t.Fatal(err)
	}
	rec, err := NewManager(Config{ID: r.id, Dir: r.cfg.Dir, RaftBind: r.cfg.RaftBind, APIBind: r.cfg.APIBind, Store: store,
		Secrets: secrets.Store{Dir: filepath.Join(dir, "secrets")}})
	if err != nil {
		t.Fatal(err)
	}
	if err := rec.RecoverAlone(); err != nil {
		t.Fatalf("recover: %v", err)
	}
	store.Close()
	r.up(t)
	wait(t, "the recovered member leads", func() bool { return r.mgr.Node() != nil && r.mgr.Node().IsLeader() })
	if got := r.store.Current().Index(); got != want {
		t.Errorf("model record %d, want %d", got, want)
	}
	// The same cluster: its authority admits a new member.
	tok, err := r.mgr.NewToken(time.Minute, true)
	if err != nil {
		t.Fatal(err)
	}
	d := newBox(t, "d")
	if err := d.mgr.Join(ctx, tok); err != nil {
		t.Fatalf("join: %v", err)
	}
	wait(t, "the new member has the model", func() bool { return d.store.Current().Index() == want })
}

// TestRecoveredMemberThatNeverAnnounced: a member recovered alone whose
// record was made on its behalf when it joined (no commands of its own,
// as in a backup taken right after the join) announces itself and takes
// changes again, instead of refusing its own announcement.
func TestRecoveredMemberThatNeverAnnounced(t *testing.T) {
	a := newBox(t, "a")
	if err := a.mgr.Init(ctx); err != nil {
		t.Fatal(err)
	}
	wait(t, "a announced", func() bool { return a.mgr.Node().State().Members["a"].Commands != nil })
	// Its record as a join leaves it: no commands.
	me := a.mgr.Node().State().Members["a"]
	me.Commands, me.Schema = nil, 0
	c, err := command(CmdMember, "", me)
	if err != nil {
		t.Fatal(err)
	}
	if err := a.mgr.Node().propose(c); err != nil {
		t.Fatal(err)
	}
	wait(t, "a announces itself again and takes a token", func() bool {
		_, err := a.mgr.NewToken(time.Minute, true)
		return err == nil
	})
}
