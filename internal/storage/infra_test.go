package storage

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/noahzmr/testudo/internal/infra"
)

func TestInfraDevicesAndChanges(t *testing.T) {
	st, err := Open(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Millisecond)
	d := infra.Device{ID: "02:00:00:00:00:ff", Address: "10.66.80.4", PolledAt: now, System: infra.System{Name: "swtdo"},
		Ports: []infra.Port{{IfIndex: 2, Name: "eth1", Oper: "up"}}}
	if prev, err := st.SaveInfraDevice(ctx, d); err != nil || prev != nil {
		t.Fatalf("first save: %v %v", prev, err)
	}
	d.Ports[0].Oper = "down"
	prev, err := st.SaveInfraDevice(ctx, d)
	if err != nil || prev == nil || prev.Ports[0].Oper != "up" {
		t.Fatalf("second save: %+v %v", prev, err)
	}
	if all, _ := st.InfraDevices(ctx); len(all) != 1 || all[0].Ports[0].Oper != "down" {
		t.Errorf("devices: %+v", all)
	}
	if err := st.AddInfraChanges(ctx, infra.Diff(*prev, d)); err != nil {
		t.Fatal(err)
	}
	ch, err := st.InfraChanges(ctx, now.Add(-time.Hour), "", 0)
	if err != nil || len(ch) != 1 || ch[0].Detail != "eth1 went down (was up)" || ch[0].Name != "swtdo" {
		t.Errorf("changes: %+v %v", ch, err)
	}
	if err := st.PruneInfra(ctx, now.Add(InfraRetention+time.Hour)); err != nil {
		t.Fatal(err)
	}
	if _, err := st.InfraDevice(ctx, d.ID); err != ErrNoInfraDevice {
		t.Errorf("pruned device: %v", err)
	}
}

// TestMACHistory (network devices ADR N5): first and last seen per device,
// MAC and VLAN; a MAC on another port is a move; the switch's own MACs
// are not kept; a MAC unseen for 30 days goes.
func TestMACHistory(t *testing.T) {
	st, err := Open(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	ctx := context.Background()
	t0 := time.Date(2026, 11, 24, 7, 0, 0, 0, time.UTC)
	fdb := []infra.FDBEntry{{MAC: "3c:7c:3f:12:9a:01", VLAN: 20, IfIndex: 14, Status: "learned"}, {MAC: "02:00:00:00:00:01", VLAN: 1, IfIndex: 1, Status: "self"}}
	if moves, err := st.SeeMACs(ctx, "sw1", fdb, t0); err != nil || len(moves) != 0 {
		t.Fatalf("first: %v %v", moves, err)
	}
	if moves, _ := st.SeeMACs(ctx, "sw1", fdb, t0.Add(5*time.Minute)); len(moves) != 0 {
		t.Errorf("an unmoved MAC moved: %v", moves)
	}
	ms, _ := st.MACs(ctx, "sw1", "")
	if len(ms) != 1 || !ms[0].FirstSeen.Equal(t0) || !ms[0].LastSeen.Equal(t0.Add(5*time.Minute)) {
		t.Fatalf("seen: %+v", ms)
	}
	fdb[0].IfIndex = 21
	moves, _ := st.SeeMACs(ctx, "sw1", fdb, t0.Add(10*time.Minute))
	if len(moves) != 1 || moves[0] != (MACMove{MAC: "3c:7c:3f:12:9a:01", VLAN: 20, FromPort: 14, ToPort: 21}) {
		t.Errorf("move: %+v", moves)
	}
	if ms, _ := st.MACs(ctx, "", "3c:7c:3f:12:9a:01"); len(ms) != 1 || ms[0].Port != 21 || !ms[0].FirstSeen.Equal(t0.Add(10*time.Minute)) {
		t.Errorf("after the move: %+v", ms)
	}
	if err := st.PruneInfra(ctx, t0.Add(InfraDeviceRetention+time.Hour)); err != nil {
		t.Fatal(err)
	}
	if ms, _ := st.MACs(ctx, "sw1", ""); len(ms) != 0 {
		t.Errorf("an old MAC stayed: %+v", ms)
	}
}
