package storage

import (
	"context"
	"path/filepath"
	"testing"
)

func TestDynamicDNSState(t *testing.T) {
	s, err := Open(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	ctx := context.Background()
	if err := s.SaveDynamicDNSState(ctx, "e1", []byte(`{"published":"1.2.3.4"}`)); err != nil {
		t.Fatal(err)
	}
	if err := s.SaveDynamicDNSState(ctx, "e1", []byte(`{"published":"1.2.3.5"}`)); err != nil {
		t.Fatal(err)
	}
	m, err := s.DynamicDNSStates(ctx)
	if err != nil || string(m["e1"]) != `{"published":"1.2.3.5"}` || len(m) != 1 {
		t.Fatalf("%v %v", m, err)
	}
	if err := s.DeleteDynamicDNSState(ctx, "e1"); err != nil {
		t.Fatal(err)
	}
	if m, _ := s.DynamicDNSStates(ctx); len(m) != 0 {
		t.Fatal(m)
	}
}
