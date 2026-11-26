package engine

import (
	"context"
	"testing"

	"github.com/noahzmr/testudo/internal/confstore"
	"github.com/noahzmr/testudo/internal/model"
	"github.com/noahzmr/testudo/internal/netcheck"
)

// A record that copies a host's address is a finding whose fix links it to
// the host, and the fix commits.
func TestConsistencyFixCommits(t *testing.T) {
	ctx := context.Background()
	s, err := confstore.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	h, _ := s.Create(ctx, "t", &model.Host{Meta: model.Meta{Name: "nas"}, Addresses: []string{"10.0.0.10"}})
	r, err := s.Create(ctx, "t", &model.DNSRecord{Meta: model.Meta{Name: "nas-a"}, Host: "nas.lan", Type: "A", Value: "10.0.0.10"})
	if err != nil {
		t.Fatal(err)
	}
	in := consistencyInput(s.Current())
	var fix *netcheck.Write
	for _, f := range netcheck.Consistency(in) {
		if f.Check == netcheck.CopyOfHost {
			for _, a := range f.Actions {
				if a.Kind == "fix" {
					fix = a.Write
				}
			}
		}
	}
	if fix == nil || fix.ID != r.GetMeta().ID {
		t.Fatalf("no fix for the copy: %+v", netcheck.Consistency(in))
	}
	if _, err := s.Commit(ctx, "t", "link", []confstore.Op{{Type: confstore.OpUpdate, Kind: model.KindDNSRecord, ID: fix.ID, Object: fix.Object, IfMatch: fix.Version}}); err != nil {
		t.Fatalf("the fix does not commit: %v", err)
	}
	got, _ := s.Current().Get(model.KindDNSRecord, r.GetMeta().ID)
	if got.(*model.DNSRecord).Target.ID != h.GetMeta().ID {
		t.Fatalf("not linked: %+v", got)
	}
	for _, f := range netcheck.Consistency(consistencyInput(s.Current())) {
		if f.Check == netcheck.CopyOfHost {
			t.Fatalf("still a copy after the fix: %+v", f)
		}
	}
}
