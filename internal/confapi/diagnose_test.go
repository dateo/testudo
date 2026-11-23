package confapi

import (
	"context"
	"testing"

	"github.com/noahzmr/testudo/internal/diagnose"
)

// Diagnosing reads the rule base: firewall:read is enough, and the query
// goes to the node as sent.
func TestDiagnoseAsksTheNode(t *testing.T) {
	r := newRig(t)
	var got diagnose.Query
	r.api.Diagnose = func(_ context.Context, q diagnose.Query) (diagnose.Report, error) {
		got = q
		return diagnose.Report{Verdict: diagnose.Pass}, nil
	}
	res := r.do("fwonly", "POST", "/api/v1/diagnose", map[string]any{"src": "10.1.0.20", "dst": "203.0.113.9", "port": 443, "iif": "lan0"})
	if res.status != 200 || got.Dst != "203.0.113.9" || got.Port != 443 || got.Iif != "lan0" {
		t.Fatalf("%d %+v", res.status, got)
	}
	if res := r.do("fwonly", "POST", "/api/v1/diagnose", "not an object"); res.status != 400 {
		t.Fatalf("a bad body: %d", res.status)
	}
}
