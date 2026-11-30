package storage

import (
	"context"
	"path/filepath"
	"testing"
	"time"
)

func TestLookupPairs(t *testing.T) {
	st, err := Open(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	ctx := context.Background()
	now := time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)
	if err := st.SaveLookupPairs(ctx, []LookupPair{
		{ResourceID: "svc", UserID: "alice", Peer: "10.8.0.2", Addr: "198.51.100.7", Until: now.Add(time.Minute)},
		{ResourceID: "svc", UserID: "alice", Peer: "10.8.0.2", Addr: "198.51.100.8", Until: now.Add(-time.Second)},
	}); err != nil {
		t.Fatal(err)
	}
	got, err := st.LookupPairs(ctx, now)
	if err != nil || len(got) != 1 || got[0].Addr != "198.51.100.7" || !got[0].Until.Equal(now.Add(time.Minute)) {
		t.Fatalf("%v %+v", err, got)
	}
	// A save replaces what was kept.
	if err := st.SaveLookupPairs(ctx, nil); err != nil {
		t.Fatal(err)
	}
	if got, _ := st.LookupPairs(ctx, now); len(got) != 0 {
		t.Fatalf("after an empty save: %+v", got)
	}
}
