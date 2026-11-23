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
	if err := st.PruneInfra(ctx, now.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	if _, err := st.InfraDevice(ctx, d.ID); err != ErrNoInfraDevice {
		t.Errorf("pruned device: %v", err)
	}
}
