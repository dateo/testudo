package storage

import (
	"context"
	"github.com/noahzmr/testudo/internal/bindings"
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

func TestDevicesRoundTrip(t *testing.T) {
	s, err := Open(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	ctx := context.Background()
	t0 := time.Date(2026, 11, 26, 12, 0, 0, 0, time.UTC)
	a := DeviceRecord{ID: "a", FirstSeen: t0, LastSeen: t0.Add(time.Hour), Aliases: []string{"x", "y"}, Evidence: []EvidenceRow{
		{Attr: "address", Value: "10.0.0.1", Source: "arp", First: t0, Last: t0.Add(time.Hour), Confidence: 100},
		{Attr: "name", Value: "old", Source: "dhcp", Reporter: "fw1", First: t0, Last: t0, Until: t0.Add(time.Minute), Confidence: 100},
	}}
	b := DeviceRecord{ID: "b", FirstSeen: t0, LastSeen: t0.Add(-48 * time.Hour)}
	if err := s.SaveDevices(ctx, []DeviceRecord{a, b}, nil); err != nil {
		t.Fatal(err)
	}
	// Saving a device again replaces it.
	a.Evidence = a.Evidence[:1]
	if err := s.SaveDevices(ctx, []DeviceRecord{a}, nil); err != nil {
		t.Fatal(err)
	}
	got, err := s.LoadDevices(ctx, t0.Add(-time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || !reflect.DeepEqual(got[0], a) {
		t.Fatalf("load:\n%+v\nwant\n%+v", got, a)
	}
	if n, err := s.PruneDevices(ctx, t0.Add(-time.Hour)); err != nil || n != 1 {
		t.Fatalf("prune: %d %v", n, err)
	}
	if err := s.SaveDevices(ctx, nil, []string{"a"}); err != nil {
		t.Fatal(err)
	}
	if got, _ := s.LoadDevices(ctx, time.Time{}); len(got) != 0 {
		t.Fatalf("after removing: %+v", got)
	}
}

func TestBindingsRoundTrip(t *testing.T) {
	s, err := Open(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	ctx := context.Background()
	t0 := time.Date(2026, 11, 26, 8, 0, 0, 0, time.UTC)
	in := map[string][]bindings.Binding{"10.0.0.1": {
		{Address: "10.0.0.1", Source: "dhcp", DeviceID: "A", MAC: "aa", From: t0, Until: t0.Add(time.Hour)},
		{Address: "10.0.0.1", Source: "dhcp", DeviceID: "B", MAC: "bb", From: t0.Add(time.Hour)},
	}}
	if err := s.SaveBindings(ctx, in); err != nil {
		t.Fatal(err)
	}
	got, err := s.LoadBindings(ctx, t0.Add(-time.Hour))
	if err != nil || !reflect.DeepEqual(got, in["10.0.0.1"]) {
		t.Fatalf("%v\n%+v", err, got)
	}
	// Ended before the window: not loaded.
	if got, _ := s.LoadBindings(ctx, t0.Add(2*time.Hour)); len(got) != 1 || got[0].DeviceID != "B" {
		t.Fatalf("window: %+v", got)
	}
	if err := s.SaveBindings(ctx, map[string][]bindings.Binding{"10.0.0.1": nil}); err != nil {
		t.Fatal(err)
	}
	if got, _ := s.LoadBindings(ctx, time.Time{}); len(got) != 0 {
		t.Fatalf("cleared: %+v", got)
	}
}
