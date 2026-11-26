package engine

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/noahzmr/testudo/internal/discovery"
	"github.com/noahzmr/testudo/internal/events"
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

// A host that opened a port since the scan before, or whose hardware
// address answers elsewhere, raises a warning.
func TestDriftAlerts(t *testing.T) {
	e := credEngine(t)
	defer e.conf.store.Close()
	st, err := storage.Open(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	e.store = st
	e.bus = events.NewBus(16)
	sub := e.bus.SubscribeKinds(events.KindAnomaly)
	defer sub.Close()
	ctx := context.Background()
	web := &model.Host{Meta: model.Meta{ID: "00000000-0000-4000-8000-0000000000b2", Name: "web"}, Addresses: []string{"10.1.0.20"}, MAC: "52:54:00:00:00:01"}
	if _, err := e.conf.store.Create(ctx, "test", web); err != nil {
		t.Fatal(err)
	}
	t0 := time.Now().Add(-time.Hour)
	_ = st.SaveScan(ctx, storage.Scan{ID: "a", Started: t0, Target: "10.1.0.0/24", Profile: "quick", State: "done"})
	_ = st.SaveScanHosts(ctx, "a", []storage.ScanHost{{IP: "10.1.0.20", Ports: []uint16{443}}})
	_ = st.SaveScan(ctx, storage.Scan{ID: "b", Started: t0.Add(time.Minute), Target: "10.1.0.0/24", Profile: "quick", State: "done"})
	_ = st.SaveScanHosts(ctx, "b", []storage.ScanHost{{IP: "10.1.0.20", Ports: []uint16{443, 8443}}, {IP: "10.1.0.77", MAC: "52:54:00:00:00:01"}})
	res, err := e.ScanResult(ctx, "b")
	if err != nil {
		t.Fatal(err)
	}
	e.driftAlerts(res)
	var got []string
	for len(got) < 2 {
		select {
		case ev := <-sub.C():
			got = append(got, ev.Payload.(events.AnomalyPayload).Message)
		case <-time.After(time.Second):
			t.Fatalf("alerts: %q", got)
		}
	}
	if got[0] != "host web (10.1.0.20) has port 8443 open now, closed in the scan before" ||
		got[1] != "host web's hardware address 52:54:00:00:00:01 answers at 10.1.0.77, which is not one of its addresses" {
		t.Fatalf("%q", got)
	}
}

// Any two scans compare: the earlier of three against the last, and not
// a scan that has not finished.
func TestCompareAnyTwoScans(t *testing.T) {
	e := credEngine(t)
	defer e.conf.store.Close()
	st, err := storage.Open(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	e.store = st
	ctx := context.Background()
	t0 := time.Now().Add(-time.Hour)
	for i, hosts := range [][]storage.ScanHost{{{IP: "10.1.0.1"}}, {{IP: "10.1.0.1"}, {IP: "10.1.0.2"}}, {{IP: "10.1.0.2"}, {IP: "10.1.0.3"}}} {
		id := string(rune('a' + i))
		_ = st.SaveScan(ctx, storage.Scan{ID: id, Started: t0.Add(time.Duration(i) * time.Minute), Target: "10.1.0.0/24", Profile: "ping", State: "done"})
		_ = st.SaveScanHosts(ctx, id, hosts)
	}
	_ = st.SaveScan(ctx, storage.Scan{ID: "r", Started: t0.Add(time.Hour), Target: "10.1.0.0/24", Profile: "ping", State: "running"})

	before, _ := e.ScanResult(ctx, "c")
	if before.Previous != "b" || before.New != 1 || len(before.Gone) != 1 {
		t.Fatalf("against the scan before: %+v", before)
	}
	res, err := e.CompareScans(ctx, "c", "a")
	if err != nil {
		t.Fatal(err)
	}
	if res.Previous != "a" || res.New != 2 || len(res.Gone) != 1 || res.Gone[0].IP != "10.1.0.1" {
		t.Fatalf("against a: %+v", res)
	}
	for _, against := range []string{"c", "r"} {
		if _, err := e.CompareScans(ctx, "c", against); !errors.Is(err, ErrScanCompare) {
			t.Errorf("against %s: %v", against, err)
		}
	}
	if _, err := e.CompareScans(ctx, "c", "nope"); !errors.Is(err, storage.ErrNoScan) {
		t.Errorf("against a scan that is not: %v", err)
	}
}

// The comparison names service versions and operating systems that
// changed on a host found in both scans.
func TestCompareScansNamesVersionAndOSChanges(t *testing.T) {
	got := serviceChanges([]string{"22/tcp ssh OpenSSH 9.6", "80/tcp http nginx 1.24.0"}, []string{"22/tcp ssh OpenSSH 9.7", "80/tcp http nginx 1.24.0", "443/tcp https nginx 1.24.0"})
	if len(got) != 1 || got[0] != "22/tcp: ssh OpenSSH 9.6 → ssh OpenSSH 9.7" {
		t.Fatalf("%q", got)
	}
}
