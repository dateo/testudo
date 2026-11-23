package confapi

import (
	"context"
	"testing"

	"github.com/noahzmr/testudo/internal/discovery"
)

type fakeScans struct{ err error }

type quota struct{}

func (quota) Error() string          { return "over" }
func (quota) RetryAfterSeconds() int { return 120 }

func (f fakeScans) StartScan(_ context.Context, actor, target, profile, ports string) (any, error) {
	return map[string]string{"actor": actor, "target": target}, f.err
}
func (f fakeScans) StopScan(context.Context, string) error { return ErrNoScan }
func (f fakeScans) ScanResult(context.Context, string, string) (any, error) {
	return nil, ErrNoScan
}
func (f fakeScans) Scans(context.Context, int) (any, error) { return []any{}, nil }
func (f fakeScans) ScansSeeing(context.Context, string) (any, error) {
	return []any{}, nil
}

// Writers of discovery start scans; the engine's refusals become 409,
// 429 with Retry-After and 503 naming nmap.
func TestDiscoveryAPI(t *testing.T) {
	r := newRig(t)
	body := map[string]any{"target": "10.1.0.0/24", "profile": "quick"}
	r.api.Scanner = fakeScans{}
	if res := r.do("viewer", "POST", "/api/v1/scans", body); res.status != 403 {
		t.Fatalf("a reader: %d", res.status)
	}
	if res := r.do("admin", "POST", "/api/v1/scans", body); res.status != 202 {
		t.Fatalf("a writer: %d %s", res.status, res.body)
	}
	for err, want := range map[error]int{ErrScanBusy: 409, quota{}: 429, discovery.ErrNoNmap: 503} {
		r.api.Scanner = fakeScans{err: err}
		res := r.do("admin", "POST", "/api/v1/scans", body)
		if res.status != want {
			t.Errorf("%v: %d, want %d", err, res.status, want)
		}
		if want == 429 && res.header.Get("Retry-After") != "120" {
			t.Errorf("Retry-After %q", res.header.Get("Retry-After"))
		}
	}
	if res := r.do("viewer", "GET", "/api/v1/scans/x", nil); res.status != 404 {
		t.Fatalf("an unknown scan: %d", res.status)
	}
}
