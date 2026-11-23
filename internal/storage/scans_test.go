package storage

import (
	"context"
	"path/filepath"
	"testing"
	"time"
)

// A scan and its hosts come back, the scan before it of the same target
// is found, and old scans go.
func TestScans(t *testing.T) {
	s, err := Open(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	ctx := context.Background()
	t0 := time.Now().Add(-time.Hour)
	a := Scan{ID: "a", Started: t0, Target: "10.1.0.0/24", Profile: "quick", Actor: "alice", State: "running"}
	b := Scan{ID: "b", Started: t0.Add(30 * time.Minute), Target: "10.1.0.0/24", Profile: "quick", Actor: "alice", State: "running"}
	old := Scan{ID: "old", Started: t0.AddDate(0, 0, -40), Target: "10.9.0.0/24", Profile: "ping", State: "done"}
	for _, x := range []Scan{a, b, old} {
		if err := s.SaveScan(ctx, x); err != nil {
			t.Fatal(err)
		}
	}
	a.State, a.Ended, a.Hosts = "done", t0.Add(time.Minute), 2
	_ = s.SaveScan(ctx, a)
	if err := s.SaveScanHosts(ctx, "a", []ScanHost{{IP: "10.1.0.5", MAC: "52:54:00:12:34:56", Ports: []uint16{22, 443}, Services: []string{"22/tcp ssh OpenSSH 9.6"}}, {IP: "10.1.0.9"}}); err != nil {
		t.Fatal(err)
	}
	got, err := s.GetScan(ctx, "a")
	if err != nil || got.State != "done" || got.Hosts != 2 || got.Ended.IsZero() {
		t.Fatalf("%+v %v", got, err)
	}
	hosts, _ := s.ScanHosts(ctx, "a")
	if len(hosts) != 2 || len(hosts[0].Ports) != 2 || hosts[0].Services[0] != "22/tcp ssh OpenSSH 9.6" {
		t.Fatalf("%+v", hosts)
	}
	seen, what, err := s.ScansWithAddress(ctx, "10.1.0.5", 10)
	if err != nil || len(seen) != 1 || seen[0].ID != "a" || len(what[0].Ports) != 2 {
		t.Fatalf("by address: %+v %+v %v", seen, what, err)
	}
	prev, err := s.PreviousScan(ctx, b)
	if err != nil || prev.ID != "a" {
		t.Fatalf("previous: %+v %v", prev, err)
	}
	if err := s.PruneScans(ctx, time.Now().Add(-ScanRetention)); err != nil {
		t.Fatal(err)
	}
	if _, err := s.GetScan(ctx, "old"); err != ErrNoScan {
		t.Fatalf("an old scan stayed: %v", err)
	}
	list, _ := s.ListScans(ctx, 10)
	if len(list) != 2 || list[0].ID != "b" {
		t.Fatalf("%+v", list)
	}
}
