package confapi

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/noahzmr/testudo/internal/jobs"
)

// The one who started a job and readers of its area see it; others do
// not. Writers of the area may stop it, readers may not.
func TestJobsBySight(t *testing.T) {
	r := newRig(t)
	r.api.Jobs = jobs.New(nil, nil)
	hold := make(chan struct{})
	defer close(hold)
	j := r.api.Jobs.Start(context.Background(), jobs.Spec{Kind: "scan", Title: "Scan 10.0.0.0/24", Actor: "operator", Area: "routing", Cancellable: true},
		func(ctx context.Context, h *jobs.Handle) (jobs.Result, error) {
			select {
			case <-hold:
			case <-ctx.Done():
			}
			return jobs.Result{}, ctx.Err()
		})
	count := func(user string) int {
		var out []any
		if err := json.Unmarshal(r.do(user, "GET", "/api/v1/jobs", nil).body, &out); err != nil {
			t.Fatal(err)
		}
		return len(out)
	}
	if n := count("viewer"); n != 1 {
		t.Fatalf("a reader of the area: %d", n)
	}
	if n := count("fwonly"); n != 0 {
		t.Fatalf("not a reader of the area: %d", n)
	}
	if res := r.do("fwonly", "GET", "/api/v1/jobs/"+j.ID, nil); res.status != 404 {
		t.Fatalf("one job as fwonly: %d", res.status)
	}
	if res := r.do("viewer", "DELETE", "/api/v1/jobs/"+j.ID, nil); res.status != 403 {
		t.Fatalf("a reader stops it: %d", res.status)
	}
	if res := r.do("admin", "DELETE", "/api/v1/jobs/"+j.ID, nil); res.status != 200 {
		t.Fatalf("a writer stops it: %d", res.status)
	}
	if res := r.do("admin", "DELETE", "/api/v1/jobs/"+j.ID, nil); res.status != 409 {
		t.Fatalf("stopped twice: %d", res.status)
	}
}
