package jobs

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"
)

type memStore struct {
	mu   sync.Mutex
	jobs []Job
}

func (m *memStore) SaveJob(_ context.Context, j Job) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.jobs = append(m.jobs, j)
	return nil
}

func (m *memStore) ListJobs(_ context.Context, _ int) ([]Job, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]Job(nil), m.jobs...), nil
}

// A job outlives the request that started it, reports progress, and
// ends with its result, which the store keeps.
func TestJobRunsAndReports(t *testing.T) {
	st := &memStore{}
	r := New(st, nil)
	req, cancelReq := context.WithCancel(context.Background())
	step := make(chan struct{})
	j := r.Start(req, Spec{Kind: "scan", Title: "Scan 10.0.0.0/24", Actor: "alice", Cancellable: true}, func(ctx context.Context, h *Handle) (Result, error) {
		h.Progress(64, 256, "hosts", "ping sweep")
		<-step
		return Result{Summary: "57 hosts · 3 new", Link: "#/discovery"}, nil
	})
	cancelReq() // the request ends; the job does not
	time.Sleep(20 * time.Millisecond)
	got, _ := r.Get(j.ID)
	if got.State != Running || got.Progress.Percent != 25 || got.Progress.Step != "ping sweep" {
		t.Fatalf("while running: %+v", got)
	}
	close(step)
	got, err := r.Wait(context.Background(), j.ID)
	if err != nil || got.State != Done || got.Result.Summary != "57 hosts · 3 new" || got.Progress.Percent != 100 {
		t.Fatalf("after: %+v %v", got, err)
	}
	if len(st.jobs) != 1 || st.jobs[0].ID != j.ID {
		t.Fatalf("stored: %+v", st.jobs)
	}
}

// Cancel ends the job's context and marks it at once; a job that cannot
// stop halfway says so.
func TestCancel(t *testing.T) {
	r := New(nil, nil)
	j := r.Start(context.Background(), Spec{Kind: "scan", Title: "Scan", Actor: "alice", Cancellable: true}, func(ctx context.Context, h *Handle) (Result, error) {
		<-ctx.Done()
		return Result{}, ctx.Err()
	})
	if c, err := r.Cancel(j.ID); err != nil || c.State != Cancelled {
		t.Fatalf("cancel: %+v %v", c, err)
	}
	got, _ := r.Wait(context.Background(), j.ID)
	if got.State != Cancelled || got.Error != "" {
		t.Fatalf("after cancel: %+v", got)
	}
	if _, err := r.Cancel(j.ID); !errors.Is(err, ErrFinished) {
		t.Fatalf("second cancel: %v", err)
	}
	hold := make(chan struct{})
	k := r.Start(context.Background(), Spec{Kind: "apply", Title: "Apply", Actor: "bob", Cancellable: false}, func(ctx context.Context, h *Handle) (Result, error) {
		<-hold
		return Result{}, nil
	})
	if _, err := r.Cancel(k.ID); !errors.Is(err, ErrNotCancellable) {
		t.Fatalf("not cancellable: %v", err)
	}
	close(hold)
}

// A failure and a panic both end as failed, with a message.
func TestFailure(t *testing.T) {
	r := New(nil, nil)
	a := r.Start(context.Background(), Spec{Kind: "import", Title: "Import", Actor: "alice", Cancellable: false}, func(context.Context, *Handle) (Result, error) {
		return Result{}, errors.New("line 3: not an address")
	})
	b := r.Start(context.Background(), Spec{Kind: "import", Title: "Import", Actor: "alice", Cancellable: false}, func(context.Context, *Handle) (Result, error) {
		panic("boom")
	})
	for _, id := range []string{a.ID, b.ID} {
		got, _ := r.Wait(context.Background(), id)
		if got.State != Failed || got.Error == "" {
			t.Fatalf("%s: %+v", id, got)
		}
	}
}

// A job the last run left running is shown as failed after a restart,
// and List filters and orders newest first.
func TestRestartAndList(t *testing.T) {
	t0 := time.Now().Add(-time.Hour)
	st := &memStore{jobs: []Job{
		{ID: "a", Kind: "scan", Actor: "alice", Started: t0, State: Running},
		{ID: "b", Kind: "import", Actor: "bob", Started: t0.Add(time.Minute), Ended: t0.Add(2 * time.Minute), State: Done},
	}}
	r := New(st, nil)
	a, _ := r.Get("a")
	if a.State != Failed || a.Error == "" {
		t.Fatalf("left running: %+v", a)
	}
	if l := r.List(Filter{}); len(l) != 2 || l[0].ID != "b" {
		t.Fatalf("order: %+v", l)
	}
	if l := r.List(Filter{Actor: "alice"}); len(l) != 1 || l[0].ID != "a" {
		t.Fatalf("by actor: %+v", l)
	}
	if l := r.List(Filter{Since: t0.Add(90 * time.Second)}); len(l) != 1 || l[0].ID != "b" {
		t.Fatalf("since: %+v", l)
	}
}

// The runner remembers at most Keep finished jobs.
func TestKeep(t *testing.T) {
	r := New(nil, nil)
	for i := 0; i < Keep+20; i++ {
		j := r.Start(context.Background(), Spec{Kind: "x", Title: "x", Actor: "a", Cancellable: false}, func(context.Context, *Handle) (Result, error) { return Result{}, nil })
		_, _ = r.Wait(context.Background(), j.ID)
	}
	r.Start(context.Background(), Spec{Kind: "x", Title: "x", Actor: "a", Cancellable: false}, func(context.Context, *Handle) (Result, error) { return Result{}, nil })
	if n := len(r.List(Filter{})); n > Keep {
		t.Fatalf("kept %d", n)
	}
}
