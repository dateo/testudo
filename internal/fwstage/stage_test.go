package fwstage

import (
	"context"
	"errors"
	"testing"

	"github.com/dateo/testudo/internal/confstore"
	"github.com/dateo/testudo/internal/fwrender"
	"github.com/dateo/testudo/internal/model"
)

// deniedRunner is a process without network privileges.
type deniedRunner struct{ writes bool }

var errDenied = errors.New("nft: netlink: Error: cache initialization failed: Operation not permitted")

func (r deniedRunner) WritesAllowed() bool                       { return r.writes }
func (deniedRunner) NftCheck(string) error                       { return errDenied }
func (deniedRunner) NftApply(string) error                       { return errDenied }
func (deniedRunner) NftListTable(string, string) ([]byte, error) { return nil, errDenied }

func render(t *testing.T, s *Stage, withPolicy bool) []byte {
	t.Helper()
	store, err := confstore.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	if withPolicy {
		if _, err := store.Create(context.Background(), "a", &model.FirewallPolicy{Meta: model.Meta{Name: "p"}, DefaultDeny: true}); err != nil {
			t.Fatal(err)
		}
	}
	raw, err := s.Render(store.Current())
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

// TestAModelWithoutPolicyNeedsNoPrivileges: a node that cannot reach
// nftables still takes a model that filters nothing (users, roles, the
// first administrator), and refuses one that has a firewall policy.
func TestAModelWithoutPolicyNeedsNoPrivileges(t *testing.T) {
	ctx := context.Background()
	for _, writes := range []bool{true, false} {
		s := &Stage{Runner: deniedRunner{writes: writes}}
		empty := render(t, s, false)
		if err := s.Check(ctx, empty); err != nil {
			t.Errorf("writes=%v: check of a model without policy: %v", writes, err)
		}
		if err := s.Apply(ctx, empty); err != nil {
			t.Errorf("writes=%v: apply of a model without policy: %v", writes, err)
		}
		if err := s.Healthy(ctx); err != nil {
			t.Errorf("writes=%v: health of a model without policy: %v", writes, err)
		}

		policy := render(t, s, true)
		if err := s.Check(ctx, policy); err == nil {
			t.Errorf("writes=%v: a firewall policy passed the check without nftables", writes)
		}
		if err := s.Apply(ctx, policy); err == nil {
			t.Errorf("writes=%v: a firewall policy was applied without nftables", writes)
		}
	}
}

// listingRunner holds one table whose generation set the test names.
type listingRunner struct{ gen string }

func (listingRunner) WritesAllowed() bool   { return true }
func (listingRunner) NftCheck(string) error { return nil }
func (listingRunner) NftApply(string) error { return nil }
func (r listingRunner) NftListTable(string, string) ([]byte, error) {
	return []byte(`{"nftables":[{"set":{"name":"` + r.gen + `"}}]}`), nil
}

// Without a firewall policy the stage loads a table that only tracks
// connections: that table is healthy, one that filters is not.
func TestAModelWithoutPolicyKeepsATrackOnlyTable(t *testing.T) {
	ctx := context.Background()
	track := fwrender.Generation(fwrender.Fragments{})
	for gen, healthy := range map[string]bool{track: true, "gen_0123456789abcdef": false} {
		s := &Stage{Runner: listingRunner{gen: gen}}
		empty := render(t, s, false)
		if err := s.Apply(ctx, empty); err != nil {
			t.Fatal(err)
		}
		if err := s.Healthy(ctx); (err == nil) != healthy {
			t.Errorf("table %s: health %v, want healthy %v", gen, err, healthy)
		}
	}
}
