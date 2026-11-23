package engine

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/noahzmr/testudo/internal/events"
	"github.com/noahzmr/testudo/internal/logstore"
	"github.com/noahzmr/testudo/internal/model"
)

// Logged packets, alerts, changes of the model and the program's log
// lines each land in their category.
func TestLogsAreFed(t *testing.T) {
	e := credEngine(t)
	defer e.conf.store.Close()
	dir := t.TempDir()
	var err error
	e.logs, err = logstore.Open(dir, logstore.Options{Every: 10 * time.Millisecond})
	if err != nil {
		t.Fatal(err)
	}
	e.bus = events.NewBus(64)
	ctx, cancel := context.WithCancel(context.Background())
	e.startLogs(ctx)
	time.Sleep(20 * time.Millisecond) // subscribed
	now := time.Now()
	e.bus.Publish(events.Event{Kind: events.KindFirewallLog, Time: now, Source: "firewall",
		Payload: events.FirewallLogPayload{Rule: "default drop", Action: "drop", Src: "203.0.113.9", Dst: "10.1.2.3", DstPort: 22, Proto: "tcp"}})
	e.bus.Publish(events.Event{Kind: events.KindAnomaly, Time: now, Source: "dns", Payload: events.AnomalyPayload{Severity: "WARN", Message: "slow DNS"}})
	z := &model.Zone{Meta: model.Meta{ID: "00000000-0000-4000-8000-0000000000f2", Name: "lan"}, DefaultAction: "accept"}
	if _, err := e.conf.store.Create(ctx, "alice", z); err != nil {
		t.Fatal(err)
	}
	fmt.Fprintf(e.LogWriter(), "2026/11/23 07:22:02 default data: 15 sources made\nno source here\n")
	time.Sleep(200 * time.Millisecond)
	cancel()
	e.wg.Wait()
	e.logs.Close()
	s, _ := logstore.Open(dir, logstore.Options{})
	defer s.Close()
	find := func(cat, q string) []logstore.Record {
		rs, _, err := s.Find(context.Background(), logstore.Query{Category: cat, Q: q, From: now.Add(-time.Hour), To: time.Now().Add(time.Minute)})
		if err != nil {
			t.Fatal(err)
		}
		return rs
	}
	if rs := find("traffic", "action:drop dst:10.1.0.0/16"); len(rs) != 1 || rs[0].Rule != "default drop" {
		t.Fatalf("traffic: %+v", rs)
	}
	if rs := find("alert", "severity:WARN"); len(rs) != 1 || rs[0].Message != "slow DNS" {
		t.Fatalf("alert: %+v", rs)
	}
	if rs := find("audit", "source:config"); len(rs) != 1 || rs[0].Extra["actor"] != "alice" {
		t.Fatalf("audit: %+v", rs)
	}
	sys := find("system", "")
	if len(sys) != 2 {
		t.Fatalf("system: %+v", sys)
	}
	for _, r := range sys {
		if r.Message == "15 sources made" && r.Source != "default data" {
			t.Fatalf("a line's source: %+v", r)
		}
	}
}
