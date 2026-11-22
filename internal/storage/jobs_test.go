package storage

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/noahzmr/testudo/internal/jobs"
)

// Finished jobs come back after a restart, newest first, and no more than
// jobs.Keep of them are kept.
func TestJobsKept(t *testing.T) {
	s, err := Open(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	ctx := context.Background()
	t0 := time.Now().Add(-time.Hour)
	for i := 0; i < jobs.Keep+5; i++ {
		j := jobs.Job{ID: string(rune('a'+i%26)) + time.Duration(i).String(), Kind: "scan", Started: t0.Add(time.Duration(i) * time.Second), State: jobs.Done,
			Result: jobs.Result{Summary: "ok"}}
		if err := s.SaveJob(ctx, j); err != nil {
			t.Fatal(err)
		}
	}
	got, err := s.ListJobs(ctx, 1000)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != jobs.Keep || !got[0].Started.After(got[1].Started) || got[0].Result.Summary != "ok" {
		t.Fatalf("kept %d, first %+v", len(got), got[0])
	}
	r := jobs.New(s, nil)
	if n := len(r.List(jobs.Filter{})); n != jobs.Keep {
		t.Fatalf("runner loaded %d", n)
	}
}
