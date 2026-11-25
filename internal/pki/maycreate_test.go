package pki

import (
	"errors"
	"os"
	"testing"
	"time"

	"github.com/noahzmr/testudo/internal/secrets"
)

// TestMayCreate: a member that may not make the authority (a cluster's
// follower) neither makes nor writes one and says so; it uses the one the
// leader made once it has arrived. The SCEP RA follows the same rule, and a
// follower keeps an RA that is due rather than making a new one.
func TestMayCreate(t *testing.T) {
	dir := t.TempDir()
	store := secrets.Store{Dir: dir}
	follower := CA{Secrets: store, Name: "nac", MayCreate: func() bool { return false }}

	if _, err := follower.Certificate(); !errors.Is(err, ErrNotYet) {
		t.Fatalf("a follower without the authority: %v, want ErrNotYet", err)
	}
	if _, _, err := follower.RA(); !errors.Is(err, ErrNotYet) {
		t.Fatalf("a follower without the RA: %v, want ErrNotYet", err)
	}
	if ents, _ := os.ReadDir(dir); len(ents) != 0 {
		t.Fatalf("a follower wrote %d entries", len(ents))
	}

	// The leader makes both; the follower now uses them.
	leader := CA{Secrets: store, Name: "nac", MayCreate: func() bool { return true }}
	want, err := leader.Certificate()
	if err != nil {
		t.Fatal(err)
	}
	ra, _, err := leader.RA()
	if err != nil {
		t.Fatal(err)
	}
	got, err := follower.Certificate()
	if err != nil || string(got) != string(want) {
		t.Fatalf("the follower's authority is not the leader's: %v", err)
	}

	// An RA due for renewal: the follower keeps it, the leader renews it.
	later := func() time.Time { return ra.NotAfter.Add(-10 * 24 * time.Hour) }
	follower.Now, leader.Now = later, later
	kept, _, err := follower.RA()
	if err != nil || !kept.Equal(ra) {
		t.Fatalf("the follower did not keep the due RA: %v", err)
	}
	renewed, _, err := leader.RA()
	if err != nil || renewed.Equal(ra) {
		t.Fatalf("the leader did not renew the due RA: %v", err)
	}
}
