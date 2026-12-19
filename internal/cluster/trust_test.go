package cluster

import (
	"crypto/x509"
	"encoding/pem"
	"path/filepath"
	"testing"
	"time"

	"github.com/dateo/testudo/internal/model"
	"github.com/dateo/testudo/internal/pki"
	"github.com/dateo/testudo/internal/secrets"
)

// signedBy signs a certificate for member id, with a key of its own, by the
// authority whose key and certificate are in store under name.
func signedBy(t *testing.T, store secrets.Store, name, id string) [][]byte {
	t.Helper()
	_, csr, err := pki.NewRequest(id, nil)
	if err != nil {
		t.Fatal(err)
	}
	chain, _, err := (pki.CA{Secrets: store, Name: name, MayCreate: func() bool { return false }}).SignRequest(csr, id, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	var raw [][]byte
	for rest := chain; ; {
		var b *pem.Block
		if b, rest = pem.Decode(rest); b == nil {
			return raw
		}
		raw = append(raw, b.Bytes)
	}
}

// copyEntries copies a member's secret entries, as a copy of the store would.
func copyEntries(t *testing.T, from secrets.Store, names ...string) secrets.Store {
	t.Helper()
	to := secrets.Store{Dir: filepath.Join(t.TempDir(), "copy")}
	for _, n := range names {
		v, err := from.Get(n)
		if err != nil {
			t.Fatalf("%s: %v", n, err)
		}
		if err := to.Put(n, v); err != nil {
			t.Fatal(err)
		}
	}
	return to
}

// moved reports whether a member sees the cluster on the voters'
// authorities: keys pinned, no first authority, one active authority per
// voter, every member's certificate from one of them.
func moved(b *box, voters ...string) bool {
	st := b.mgr.Node().State()
	if !st.Pinned {
		return false
	}
	active := map[string]bool{}
	for id, a := range st.Authorities {
		if a.State == AuthorityLegacy || a.State == AuthorityRetiring {
			return false
		}
		active[id] = true
	}
	for _, v := range voters {
		if activeOf(st, v) == "" {
			return false
		}
	}
	for _, mem := range st.Members {
		if !active[mem.Issuer] {
			return false
		}
	}
	return len(active) == len(voters)
}

// A cluster moves off the authority it was made with, which every member
// held: afterwards no member has its key, and a certificate made with a
// copy of it is refused. A voter that is removed takes its authority with
// it (GHSA-4qfh-9xfh-w53m, ADR 0050).
func TestTheClusterMovesToVoterAuthorities(t *testing.T) {
	a := newBox(t, "a")
	if err := a.mgr.Init(ctx); err != nil {
		t.Fatal(err)
	}
	copied := copyEntries(t, a.sec, entryCAKey, entryCACert)
	b, c := newBox(t, "b"), newBox(t, "c")
	for _, n := range []*box{b, c} {
		tok, err := a.mgr.NewToken(time.Minute, true)
		if err != nil {
			t.Fatal(err)
		}
		if err := n.mgr.Join(ctx, tok); err != nil {
			t.Fatalf("join %s: %v", n.id, err)
		}
	}
	wait(t, "three voters", func() bool { return voters(a) == 3 })
	all := []*box{a, b, c}
	for _, n := range all {
		n := n
		wait(t, n.id+" sees the move done", func() bool { return moved(n, "a", "b", "c") })
	}
	for _, n := range all {
		n := n
		wait(t, n.id+" without the first authority's key", func() bool {
			_, err := n.sec.Get(entryCAKey)
			_, cerr := n.sec.Get(entryCACert)
			return err != nil && cerr != nil
		})
	}
	l := leaderOf(t, all...)
	if _, err := l.mgr.verifyPeer(signedBy(t, copied, caName, "b"), x509.ExtKeyUsageClientAuth); err == nil {
		t.Error("a certificate from a copy of the first authority's key was accepted")
	}
	// The first authority is never taken back, as anyone's.
	legacyCert, _ := copied.Get(entryCACert)
	lc := parseCerts(legacyCert)[0]
	var f *box
	for _, n := range all {
		if n != l {
			f = n
			break
		}
	}
	if err := l.mgr.memberTrust(l.mgr.Node(), f.id, TrustOp{Add: &Authority{ID: certID(lc.Raw), Member: f.id, Cert: legacyCert, State: AuthorityActive}}); err == nil {
		t.Error("a voter added the first authority as its own")
	}
	if err := f.mgr.proposeTrust(ctx, TrustOp{Add: &Authority{ID: certID(lc.Raw), Member: f.id, Cert: legacyCert, State: AuthorityActive}}); err == nil {
		t.Error("the leader took a voter's proposal of the first authority as its own")
	}
	// A voter's authority makes no certificate for another member that the
	// leader's routes take.
	other := ""
	for _, n := range all {
		if n != l && n != f {
			other = n.id
		}
	}
	fname := caName + "-v-" + f.id
	minted := signedBy(t, copyEntries(t, f.sec, fname+"-ca-key", fname+"-ca-cert"), fname, other)
	if _, err := l.mgr.checkKey(minted); err == nil {
		t.Errorf("a certificate %s's authority made for %s carries %s's key", f.id, other, other)
	}
	// A member that kept or got back the first authority's key loses it.
	if err := f.sec.Local().Put(entryCAKey, []byte("left over")); err != nil {
		t.Fatal(err)
	}
	wait(t, f.id+" deletes a left-over first authority key", func() bool { return !f.sec.Local().Has(entryCAKey) })
	// A member that restarts takes the leader again.
	f.down()
	f.up(t)
	if _, err := l.store.Create(ctx, "a", &model.Site{Meta: model.Meta{Name: "after-restart"}}); err != nil {
		t.Fatal(err)
	}
	want0 := l.store.Current().Index()
	wait(t, f.id+" caught up after a restart", func() bool { return f.store.Current().Index() >= want0 })
	// The cluster still works, and takes a new member.
	if _, err := l.store.Create(ctx, "a", &model.Site{Meta: model.Meta{Name: "after-move"}}); err != nil {
		t.Fatalf("write after the move: %v", err)
	}
	d := newBox(t, "d")
	tok, err := l.mgr.NewToken(time.Minute, true)
	if err != nil {
		t.Fatal(err)
	}
	if err := d.mgr.Join(ctx, tok); err != nil {
		t.Fatalf("join after the move: %v", err)
	}
	wait(t, "four voters", func() bool { return voters(l) == 4 })
	all = append(all, d)
	wait(t, "d's authority in use", func() bool { return moved(l, "a", "b", "c", "d") })

	// A voter that is not the leader leaves: its authority retires and
	// goes, and a certificate made with a copy of its key is refused.
	var gone *box
	for _, n := range all {
		if n != l {
			gone = n
			break
		}
	}
	ownName := caName + "-v-" + gone.id
	theirs := copyEntries(t, gone.sec, ownName+"-ca-key", ownName+"-ca-cert")
	goneID := activeOf(l.mgr.Node().State(), gone.id)
	goneMem := l.mgr.Node().State().Members[gone.id]
	if err := l.mgr.Remove(gone.id); err != nil {
		t.Fatal(err)
	}
	for _, serial := range []string{goneMem.Serial, goneMem.PrevSerial} {
		if _, revoked := l.mgr.Node().State().Revoked[serial]; serial != "" && !revoked {
			t.Errorf("the removed member's certificate %s is not revoked", serial)
		}
	}
	gone.down()
	var rest []*box
	var restIDs []string
	for _, n := range all {
		if n != gone {
			rest, restIDs = append(rest, n), append(restIDs, n.id)
		}
	}
	for _, n := range rest {
		n := n
		wait(t, n.id+" without "+gone.id+"'s authority", func() bool {
			_, in := n.mgr.Node().State().Authorities[goneID]
			return !in && moved(n, restIDs...)
		})
	}
	for _, as := range restIDs {
		if _, err := l.mgr.verifyPeer(signedBy(t, theirs, ownName, as), x509.ExtKeyUsageClientAuth); err == nil {
			t.Errorf("a certificate for %s from the removed voter's authority was accepted", as)
		}
	}
	if _, err := l.store.Create(ctx, "a", &model.Site{Meta: model.Meta{Name: "after-removal"}}); err != nil {
		t.Fatalf("write after the removal: %v", err)
	}
	for _, n := range rest {
		n := n
		want := l.store.Current().Index()
		wait(t, n.id+" caught up", func() bool { return n.store.Current().Index() >= want })
	}
}

// Keys are pinned: before the first authority goes, a certificate from a
// copy of its key for a member, with another key, is refused; and one for
// a node that is no member is refused too.
func TestPinnedKeys(t *testing.T) {
	a, b, c := trio(t)
	copied := copyEntries(t, a.sec, entryCAKey, entryCACert)
	l := leaderOf(t, a, b, c)
	wait(t, "keys pinned", func() bool { return l.mgr.Node().State().Pinned })
	for _, id := range []string{"b", "outsider"} {
		if _, err := l.mgr.checkKey(signedBy(t, copied, caName, id)); err == nil {
			t.Errorf("a certificate for %s with a key of its own passed the key check", id)
		}
	}
	// A member's own certificate passes.
	leaf, _, err := b.mgr.ownCert()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := l.mgr.checkKey([][]byte{leaf.Raw}); err != nil {
		t.Errorf("b's own certificate: %v", err)
	}
}

// A cluster of an older build moves once every member runs the new one,
// upgraded one at a time, and never before.
func TestTheMoveWaitsForEveryMember(t *testing.T) {
	a, b, c := trio(t, func(cfg *Config) { cfg.beforeTrust = true })
	all := []*box{a, b, c}
	time.Sleep(5 * time.Second)
	if n := len(a.mgr.Node().State().Authorities); n != 0 {
		t.Fatalf("an older cluster has %d authorities", n)
	}
	for i, n := range all {
		n.down()
		n.cfg.beforeTrust = false
		n.up(t)
		l := leaderOf(t, all...)
		if _, err := l.store.Create(ctx, "a", &model.Site{Meta: model.Meta{Name: "upgrade-" + n.id}}); err != nil {
			t.Fatalf("write after upgrading %s: %v", n.id, err)
		}
		want := l.store.Current().Index()
		for _, m := range all {
			m := m
			wait(t, m.id+" caught up", func() bool { return m.store.Current().Index() >= want })
		}
		if i < len(all)-1 {
			time.Sleep(3 * time.Second)
			if len(l.mgr.Node().State().Authorities) != 0 {
				t.Fatalf("the move started with %d of %d members upgraded", i+1, len(all))
			}
		}
	}
	for _, n := range all {
		n := n
		wait(t, n.id+" sees the move done", func() bool { return moved(n, "a", "b", "c") })
	}
}
