package nac

import (
	"context"
	"errors"
	"reflect"
	"sync"
	"testing"
	"time"
)

type fakeDir struct {
	mu    sync.Mutex
	calls int
	ans   []string
	err   error
	block chan struct{} // nil: answer at once
}

func (f *fakeDir) lookup(ctx context.Context, user string) ([]string, error) {
	f.mu.Lock()
	f.calls++
	ans, err, block := f.ans, f.err, f.block
	f.mu.Unlock()
	if block != nil {
		select {
		case <-block:
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	return ans, err
}

func (f *fakeDir) count() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.calls
}

func (f *fakeDir) set(ans []string, err error) {
	f.mu.Lock()
	f.ans, f.err = ans, err
	f.mu.Unlock()
}

// TestDirCache: an answer is used while fresh, the last one while the
// directory fails (up to staleAfter), a slow first answer makes the
// request undecidable without blocking it past Wait, an unknown user is an
// answer.
func TestDirCache(t *testing.T) {
	var clockMu sync.Mutex
	t0 := time.Date(2026, 11, 25, 8, 0, 0, 0, time.UTC)
	advance := func(d time.Duration) { clockMu.Lock(); t0 = t0.Add(d); clockMu.Unlock() }
	f := &fakeDir{ans: []string{"staff", "CN=staff,DC=corp"}}
	c := &DirCache{Lookup: f.lookup, Wait: 200 * time.Millisecond, now: func() time.Time { clockMu.Lock(); defer clockMu.Unlock(); return t0 }}
	const day = 24 * time.Hour
	eq := func(got []string, stale bool, want []string, wantStale bool) {
		t.Helper()
		if !reflect.DeepEqual(got, want) || stale != wantStale {
			t.Fatalf("groups %v stale %v, want %v %v", got, stale, want, wantStale)
		}
	}
	gs, st := c.Groups("Alice", day)
	eq(gs, st, f.ans, false)
	gs, st = c.Groups("alice", day) // fresh: no second lookup
	eq(gs, st, []string{"staff", "CN=staff,DC=corp"}, false)
	if f.count() != 1 {
		t.Fatalf("%d lookups for a fresh answer", f.calls)
	}

	// Older than Refresh, the directory down: the last answer, a retry in
	// the background.
	f.set(nil, errors.New("connection refused"))
	advance(time.Hour)
	gs, st = c.Groups("alice", day)
	eq(gs, st, []string{"staff", "CN=staff,DC=corp"}, false)
	waitCalls(t, f, 2)
	// Older than staleAfter: undecidable.
	advance(day)
	gs, st = c.Groups("alice", day)
	eq(gs, st, []string{"staff", "CN=staff,DC=corp"}, true)
	// Within 30 s of a failure the directory is not asked again.
	n := f.count()
	c.Groups("alice", day)
	if f.count() != n {
		t.Fatal("asked again right after a failure")
	}
	// The directory is back: the new answer.
	f.set([]string{"contractors"}, nil)
	advance(time.Minute)
	gs, st = c.Groups("alice", day)
	eq(gs, st, []string{"contractors"}, false)

	// A user no directory knows: no groups, decidable.
	f.set(nil, ErrUnknownUser)
	gs, st = c.Groups("printer-svc", day)
	eq(gs, st, nil, false)

	// A slow first answer: the request is not held past Wait, the answer
	// is there for the next one.
	block := make(chan struct{})
	f.mu.Lock()
	f.ans, f.err, f.block = []string{"staff"}, nil, block
	f.mu.Unlock()
	start := time.Now()
	gs, st = c.Groups("bob", day)
	if took := time.Since(start); took > time.Second {
		t.Fatalf("held %v", took)
	}
	eq(gs, st, nil, true)
	close(block)
	deadline := time.Now().Add(2 * time.Second)
	for {
		if gs, st = c.Groups("bob", day); !st || time.Now().After(deadline) {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	eq(gs, st, []string{"staff"}, false)

	// Prefetch fills the cache before the decision asks.
	f.mu.Lock()
	f.block = nil
	f.mu.Unlock()
	before := f.count()
	c.Prefetch("carol")
	waitCalls(t, f, before+1)
	time.Sleep(20 * time.Millisecond)
	gs, st = c.Groups("carol", day)
	eq(gs, st, []string{"staff"}, false)

	// No directory: nothing, decidable.
	gs, st = (&DirCache{}).Groups("alice", day)
	eq(gs, st, nil, false)
}

func waitCalls(t *testing.T, f *fakeDir, n int) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if f.count() >= n {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("lookups: want %d", n)
}
