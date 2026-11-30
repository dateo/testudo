package sshca

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/noahzmr/testudo/internal/secrets"
)

// TestSharedCA: the CA's keys are entries of the (replicated) secret
// store. Only who may make them does; the others wait. The member that
// makes them takes its own keys of before, so what trusted them keeps
// working; another member's keys of before are listed as previous
// (issue #21).
func TestSharedCA(t *testing.T) {
	shared := secrets.Store{Dir: t.TempDir()}
	leaderOld, followerOld := t.TempDir(), t.TempDir()
	for _, dir := range []string{leaderOld, followerOld} {
		if _, err := OpenDir(dir); err != nil { // each member's keys from before
			t.Fatal(err)
		}
		// From before the shared store, the files were named so.
		for entry, file := range map[string]string{UserKeyEntry: legacyUserFile, HostKeyEntry: legacyHostFile} {
			if err := os.Rename(filepath.Join(dir, entry), filepath.Join(dir, file)); err != nil {
				t.Fatal(err)
			}
		}
	}
	old, _ := Open(Options{Secrets: secrets.Store{Dir: t.TempDir()}, LegacyDir: leaderOld})
	oldUser := old.PublicKey()

	// A follower first: it may not make them.
	if _, err := Open(Options{Secrets: shared, MayCreate: func() bool { return false }, LegacyDir: followerOld}); !errors.Is(err, ErrNotYet) {
		t.Fatalf("a follower made the CA: %v", err)
	}
	leader, err := Open(Options{Secrets: shared, MayCreate: func() bool { return true }, LegacyDir: leaderOld})
	if err != nil {
		t.Fatal(err)
	}
	if leader.PublicKey() != oldUser {
		t.Fatal("the leader's key of before did not become the cluster's")
	}
	if u, h := leader.Previous(); u != "" || h != "" {
		t.Fatalf("the leader lists its own key as previous: %q %q", u, h)
	}
	follower, err := Open(Options{Secrets: shared, MayCreate: func() bool { return false }, LegacyDir: followerOld})
	if err != nil {
		t.Fatal(err)
	}
	if follower.PublicKey() != leader.PublicKey() || follower.HostPublicKey() != leader.HostPublicKey() {
		t.Fatal("the members sign with different keys")
	}
	if u, h := follower.Previous(); u == "" || h == "" || u == leader.PublicKey() {
		t.Fatalf("the follower's keys of before: %q %q", u, h)
	}
}
