package infra

import (
	"context"
	"testing"
	"time"
)

// TestConfigSnapshots: an unchanged device keeps one snapshot a day; a
// change of an access VLAN and a new VLAN are kept at once and listed as
// rows with before and after; old snapshots go after the retention.
func TestConfigSnapshots(t *testing.T) {
	d, err := Poll(context.Background(), swtdo(), "10.66.80.4", "lab")
	if err != nil {
		t.Fatal(err)
	}
	st := SnapshotStore{Dir: t.TempDir(), Retention: 48 * time.Hour}
	t0 := time.Date(2026, 11, 20, 9, 0, 0, 0, time.UTC)
	if rows, kept, err := st.Keep(SnapshotOf(d, t0)); err != nil || !kept || rows != nil {
		t.Fatalf("first: %v %v %v", rows, kept, err)
	}
	// Ten minutes on, the same configuration (the uptime moved): nothing.
	d.System.Uptime = "1h"
	if _, kept, _ := st.Keep(SnapshotOf(d, t0.Add(10*time.Minute))); kept {
		t.Error("an unchanged device was snapshotted again")
	}
	// The access port moves from VLAN 80 to 81, a VLAN appears.
	d.Port(3).PVID, d.Port(3).Untagged = 81, []int{81}
	d.VLANs = append(d.VLANs, VLAN{ID: 90, Name: "lab"})
	rows, kept, err := st.Keep(SnapshotOf(d, t0.Add(20*time.Minute)))
	if err != nil || !kept {
		t.Fatalf("change not kept: %v", err)
	}
	want := map[string][2]string{"eth2 · access VLAN": {"80", "81"}, "VLAN 90": {"", "lab"}}
	if len(rows) != len(want) {
		t.Fatalf("rows: %+v", rows)
	}
	for _, r := range rows {
		if w, ok := want[r.Path]; !ok || w[0] != r.Before || w[1] != r.After {
			t.Errorf("row %+v, want %v", r, want[r.Path])
		}
	}
	if rows[0].Port != 3 {
		t.Errorf("the VLAN change names port %d", rows[0].Port)
	}
	// A day later, unchanged: the daily snapshot. Three days on: the first
	// two are past the retention.
	if _, kept, _ := st.Keep(SnapshotOf(d, t0.Add(25*time.Hour))); !kept {
		t.Error("no daily snapshot")
	}
	if _, kept, _ := st.Keep(SnapshotOf(d, t0.Add(73*time.Hour))); !kept {
		t.Error("no daily snapshot on day three")
	}
	ts, _ := st.Times(d.ID)
	if len(ts) != 2 {
		t.Errorf("snapshots kept: %v", ts)
	}
	got, err := st.Load(d.ID, ts[1])
	if err != nil || got.Port(3).PVID != 81 {
		t.Errorf("load: %v %+v", err, got)
	}
}

// Port is a snapshot's port by ifIndex (for tests).
func (s ConfigSnapshot) Port(ifIndex int) *PortConfig {
	for i := range s.Ports {
		if s.Ports[i].IfIndex == ifIndex {
			return &s.Ports[i]
		}
	}
	return &PortConfig{}
}
