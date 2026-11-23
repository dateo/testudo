package logstore

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"testing"
	"time"
)

func open(t *testing.T) *Store {
	t.Helper()
	s, err := Open(t.TempDir(), Options{Every: 10 * time.Millisecond})
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// settle closes and opens the store again, so what was added is written.
func settle(t *testing.T, s *Store) *Store {
	t.Helper()
	dir := s.dir
	s.Close()
	s2, err := Open(dir, Options{Every: 10 * time.Millisecond})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s2.Close() })
	return s2
}

func TestFindByTerms(t *testing.T) {
	s := open(t)
	now := time.Now()
	add := func(ago time.Duration, action, src, dst string, dport int, rule, msg string) {
		s.Add(Record{Time: now.Add(-ago), Category: "traffic", Source: "nflog", Action: action, Src: src, Dst: dst, DPort: dport, Proto: "tcp", Rule: rule, Message: msg})
	}
	add(time.Minute, "drop", "203.0.113.9", "10.1.2.3", 22, "default drop", "")
	add(2*time.Minute, "accept", "10.1.0.5", "198.51.100.7", 443, "lan-out", "")
	add(3*time.Minute, "drop", "203.0.113.10", "10.2.0.1", 3389, "default drop", "")
	add(4*time.Minute, "reject", "2001:db8::7", "2001:db8:1::1", 25, "no-mail", "spam relay attempt")
	add(30*time.Hour, "drop", "203.0.113.9", "10.1.2.3", 22, "default drop", "") // yesterday's file
	s = settle(t, s)
	ctx := context.Background()
	count := func(q string, from time.Time) int {
		t.Helper()
		rs, _, err := s.Find(ctx, Query{Category: "traffic", Q: q, From: from, To: now})
		if err != nil {
			t.Fatalf("%q: %v", q, err)
		}
		return len(rs)
	}
	day := now.Add(-24 * time.Hour)
	for q, want := range map[string]int{
		"":                            4,
		"action:drop":                 2,
		"action:drop dst:10.1.0.0/16": 1,
		"-action:drop":                2,
		"src:2001:db8::/32":           1,
		"addr:10.1.0.5":               1,
		"dport:20-30":                 2,
		"port:443":                    1,
		"action:drop,reject":          3,
		"relay":                       1,
		"rule:lan-out":                1,
	} {
		if got := count(q, day); got != want {
			t.Errorf("%q: %d, want %d", q, got, want)
		}
	}
	if got := count("action:drop", now.Add(-48*time.Hour)); got != 3 {
		t.Errorf("over two days: %d", got)
	}
	if _, _, err := s.Find(ctx, Query{Category: "traffic", Q: "colour:blue"}); err == nil {
		t.Error("an unknown field passed")
	}
	// Paging: newest first, a cursor to the rest.
	page, next, _ := s.Find(ctx, Query{Category: "traffic", From: now.Add(-48 * time.Hour), To: now, Limit: 2})
	if len(page) != 2 || next == "" || !page[0].Time.After(page[1].Time) {
		t.Fatalf("page: %+v %q", page, next)
	}
	rest, next2, _ := s.Find(ctx, Query{Category: "traffic", From: now.Add(-48 * time.Hour), To: now, Limit: 10, Before: next})
	if len(rest) != 3 || next2 != "" {
		t.Fatalf("rest: %d %q", len(rest), next2)
	}
}

func TestHistogramAndPrune(t *testing.T) {
	s := open(t)
	now := time.Date(2026, 11, 23, 12, 0, 0, 0, time.UTC)
	for i := 0; i < 60; i++ {
		a := "accept"
		if i%3 == 0 {
			a = "drop"
		}
		s.Add(Record{Time: now.Add(-time.Duration(i) * time.Minute), Category: "traffic", Action: a})
	}
	for d := 1; d <= 5; d++ {
		s.Add(Record{Time: now.AddDate(0, 0, -d), Category: "traffic", Action: "drop"})
	}
	s = settle(t, s)
	h, err := s.Histogram(context.Background(), Query{Category: "traffic", From: now.Add(-time.Hour), To: now}, 10*time.Minute, "action")
	if err != nil {
		t.Fatal(err)
	}
	drops, accepts := 0, 0
	for _, b := range h {
		drops += b.Counts["drop"]
		accepts += b.Counts["accept"]
	}
	if len(h) < 6 || drops != 20 || accepts != 40 {
		t.Fatalf("%d buckets, %d drops, %d accepts", len(h), drops, accepts)
	}
	n, err := s.Prune("traffic", 3*24*time.Hour, 0, now)
	if err != nil || n != 2 {
		t.Fatalf("pruned %d: %v", n, err)
	}
	st := s.Stats()[0]
	if st.Category != "traffic" || st.Days != 4 {
		t.Fatalf("%+v", st)
	}
}

// A full queue drops its oldest and counts it; adding never blocks.
func TestAddNeverBlocks(t *testing.T) {
	s, err := Open(t.TempDir(), Options{Queue: 10, Every: time.Hour, Batch: 1 << 20})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	done := make(chan struct{})
	go func() {
		for i := 0; i < 1000; i++ {
			s.Add(Record{Category: "system", Message: strconv.Itoa(i)})
		}
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("Add blocked")
	}
	var dropped uint64
	for _, st := range s.Stats() {
		dropped += st.Dropped
	}
	if dropped == 0 {
		t.Fatal("nothing was counted as dropped")
	}
}

// The benchmark gate of ADR 0011: 1,000,000 traffic records over a day,
// "action:drop dst:10.1.0.0/16" with a limit of 200 and its histogram
// each under a second, and ingest of at least 5,000 records a second.
// Run with TESTUDO_LOGBENCH=1.
func TestBenchmarkGate(t *testing.T) {
	if os.Getenv("TESTUDO_LOGBENCH") == "" {
		t.Skip("set TESTUDO_LOGBENCH=1 to run the benchmark gate")
	}
	n := 1_000_000
	if v, err := strconv.Atoi(os.Getenv("TESTUDO_LOGBENCH")); err == nil && v > 1 {
		n = v
	}
	dir := t.TempDir()
	s, err := Open(dir, Options{})
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().Truncate(time.Hour)
	actions := []string{"accept", "accept", "accept", "drop", "reject"}
	t0 := time.Now()
	for i := 0; i < n; i++ {
		s.Add(Record{Time: now.Add(-time.Duration(i) * 24 * time.Hour / time.Duration(n)), Category: "traffic", Source: "nflog",
			Action: actions[i%len(actions)], Src: fmt.Sprintf("203.0.%d.%d", i%256, (i/256)%256), Dst: fmt.Sprintf("10.%d.%d.%d", i%4, (i/4)%256, i%251),
			SPort: 1024 + i%60000, DPort: []int{22, 80, 443, 3389, 53}[i%5], Proto: "tcp", Rule: "default drop", InIface: "wan0"})
		// The writer drains while we add; pace to see the real rate.
		for len(s.cats["traffic"].in) > s.opts.Queue-1000 {
			time.Sleep(time.Millisecond)
		}
	}
	s.Close()
	ingest := time.Since(t0)
	rate := float64(n) / ingest.Seconds()
	s, err = Open(dir, Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if d := s.Stats()[0]; d.Dropped != 0 {
		t.Fatalf("dropped %d of %d", d.Dropped, n)
	}
	ctx := context.Background()
	q := Query{Category: "traffic", Q: "action:drop dst:10.1.0.0/16", From: now.Add(-24 * time.Hour), To: now, Limit: 200}
	t1 := time.Now()
	rs, _, err := s.Find(ctx, q)
	find := time.Since(t1)
	if err != nil || len(rs) != 200 {
		t.Fatalf("find: %d %v", len(rs), err)
	}
	t2 := time.Now()
	h, err := s.Histogram(ctx, q, 10*time.Minute, "action")
	hist := time.Since(t2)
	if err != nil || len(h) == 0 {
		t.Fatalf("histogram: %v", err)
	}
	st := s.Stats()[0]
	t.Logf("%d records: ingest %s (%.0f/s), find %s, histogram %s, %d MB on disk", n, ingest.Round(time.Millisecond), rate, find, hist, st.Bytes>>20)
	if rate < 5000 || find > time.Second || hist > time.Second {
		t.Fatalf("the gate is not met")
	}
}

func TestTop(t *testing.T) {
	s := open(t)
	now := time.Now()
	for i, src := range []string{"203.0.113.9", "203.0.113.9", "203.0.113.9", "198.51.100.1", "198.51.100.1", "192.0.2.5"} {
		s.Add(Record{Time: now.Add(-time.Duration(i) * time.Minute), Category: "traffic", Action: "drop", Src: src, DPort: 22 + i%2})
	}
	s.Add(Record{Time: now, Category: "traffic", Action: "accept", Src: "10.0.0.1", DPort: 443})
	s = settle(t, s)
	top, err := s.Top(context.Background(), Query{Category: "traffic", Q: "action:drop", From: now.Add(-time.Hour), To: now.Add(time.Minute)}, "src", 2)
	if err != nil || len(top) != 2 || top[0].Value != "203.0.113.9" || top[0].Count != 3 || top[1].Count != 2 {
		t.Fatalf("%+v %v", top, err)
	}
	ports, _ := s.Top(context.Background(), Query{Category: "traffic", Q: "action:drop", From: now.Add(-time.Hour), To: now.Add(time.Minute)}, "dport", 5)
	if len(ports) != 2 || ports[0].Value != "22" {
		t.Fatalf("%+v", ports)
	}
}
