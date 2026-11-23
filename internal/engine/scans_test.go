package engine

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/noahzmr/testudo/internal/discovery"
	"github.com/noahzmr/testudo/internal/jobs"
	"github.com/noahzmr/testudo/internal/model"
	"github.com/noahzmr/testudo/internal/storage"
)

func scanEngine(t *testing.T) *Engine {
	t.Helper()
	if !discovery.NmapAvailable() {
		t.Skip("nmap is not installed")
	}
	e := credEngine(t)
	t.Cleanup(func() { e.conf.store.Close() })
	st, err := storage.Open(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	e.store, e.jobs = st, jobs.New(nil, nil)
	return e
}

func waitScan(t *testing.T, e *Engine, sc storage.Scan) ScanResultView {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	if _, err := e.jobs.Wait(ctx, sc.Job); err != nil {
		t.Fatal(err)
	}
	r, err := e.ScanResult(context.Background(), sc.ID)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

// A scan is a job whose result is kept; the next scan of the target is
// compared with it, and an address the model names is known.
func TestScanAndCompare(t *testing.T) {
	e := scanEngine(t)
	ctx := context.Background()
	h := &model.Host{Meta: model.Meta{ID: "00000000-0000-4000-8000-0000000000b1", Name: "me"}, Addresses: []string{"127.0.0.1"}}
	if _, err := e.conf.store.Create(ctx, "test", h); err != nil {
		t.Fatal(err)
	}
	sc, err := e.StartScan(ctx, "alice", ScanRequest{Target: "127.0.0.1", Profile: "ping"})
	if err != nil {
		t.Fatal(err)
	}
	r := waitScan(t, e, sc)
	if r.Scan.State != "done" || len(r.Hosts) != 1 || r.Hosts[0].HostName != "me" || r.Previous != "" || r.Unknown != 0 {
		t.Fatalf("first: %+v", r)
	}
	sc2, err := e.StartScan(ctx, "alice", ScanRequest{Target: "127.0.0.1", Profile: "ping"})
	if err != nil {
		t.Fatal(err)
	}
	r2 := waitScan(t, e, sc2)
	if r2.Previous != sc.ID || r2.Hosts[0].Status != "same" || r2.New != 0 {
		t.Fatalf("second: %+v", r2)
	}
	j, _ := e.jobs.Get(sc2.Job)
	if j.Kind != "scan" || j.Result.Link == "" {
		t.Fatalf("job: %+v", j)
	}
}

// One scan at a time, ten an hour per user; a stop ends it as cancelled.
func TestScanLimitsAndStop(t *testing.T) {
	e := scanEngine(t)
	ctx := context.Background()
	sc, err := e.StartScan(ctx, "bob", ScanRequest{Target: "127.0.0.0/24", Profile: "quick"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.StartScan(ctx, "carol", ScanRequest{Target: "127.0.0.1", Profile: "ping"}); !errors.Is(err, ErrScanBusy) {
		t.Fatalf("a second scan: %v", err)
	}
	if err := e.StopScan(ctx, sc.ID); err != nil {
		t.Fatal(err)
	}
	waitScan(t, e, sc)
	// The record is written when the job ends; give it a moment.
	deadline := time.Now().Add(5 * time.Second)
	for {
		got, _ := e.store.GetScan(ctx, sc.ID)
		if got.State == "cancelled" {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("after the stop: %+v", got)
		}
		time.Sleep(50 * time.Millisecond)
	}
	e.scans.mu.Lock()
	for i := 0; i < scansPerHour; i++ {
		e.scans.byUser["dave"] = append(e.scans.byUser["dave"], time.Now())
	}
	e.scans.mu.Unlock()
	var q QuotaError
	if _, err := e.StartScan(ctx, "dave", ScanRequest{Target: "127.0.0.1", Profile: "ping"}); !errors.As(err, &q) || q.RetryAfter <= 0 {
		t.Fatalf("over the quota: %v", err)
	}
	if _, err := e.StartScan(ctx, "dave", ScanRequest{Target: "10.0.0.0/8"}); err == nil {
		t.Fatal("a /8 passed")
	}
}
