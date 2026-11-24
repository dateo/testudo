package invsnap

import (
	"errors"
	"testing"
	"time"
)

func TestDiffNewGoneChanged(t *testing.T) {
	var a, b Snapshot
	a.At = time.Unix(1000, 0)
	a.Add("device", "aa:bb", Item{Label: "printer", Detail: "10.0.0.5"})
	a.Add("device", "cc:dd", Item{Label: "old-nas", Detail: "10.0.0.9"})
	a.Add("certificate", "c1", Item{Label: "vpn", Detail: "until Dec 1"})
	b.Add("device", "aa:bb", Item{Label: "printer", Detail: "10.0.0.6"})
	b.Add("device", "ee:ff", Item{Label: "laptop", Detail: "10.0.0.20"})
	b.Add("certificate", "c1", Item{Label: "vpn", Detail: "until Dec 1"})
	c := Diff(a, b)
	if len(c.New) != 1 || c.New[0].Label != "laptop" || len(c.Gone) != 1 || c.Gone[0].Label != "old-nas" {
		t.Fatalf("%+v", c)
	}
	if len(c.Changed) != 1 || c.Changed[0].Was != "10.0.0.5" || c.Changed[0].Detail != "10.0.0.6" || !c.Since.Equal(a.At) {
		t.Fatalf("%+v", c)
	}
}

func TestStoreAtPicksTheSnapshotBefore(t *testing.T) {
	st, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := st.At(time.Now()); !errors.Is(err, ErrNone) {
		t.Fatalf("want ErrNone, got %v", err)
	}
	base := time.Date(2026, 11, 23, 8, 0, 0, 0, time.UTC)
	for h := range 3 {
		s := Snapshot{At: base.Add(time.Duration(h) * time.Hour)}
		s.Add("device", "x", Item{Label: "x", Detail: string(rune('a' + h))})
		if err := st.Save(s); err != nil {
			t.Fatal(err)
		}
	}
	s, back, err := st.At(base.Add(90 * time.Minute))
	if err != nil || back || s.Items["device"]["x"].Detail != "b" {
		t.Fatalf("%+v %v %v", s, back, err)
	}
	// Before the first snapshot: the oldest, and the diff says so.
	s, back, _ = st.At(base.Add(-time.Hour))
	if !back || s.Items["device"]["x"].Detail != "a" {
		t.Fatalf("%+v %v", s, back)
	}
	// Thirty days on, the old ones are gone.
	far := Snapshot{At: base.Add(31 * 24 * time.Hour)}
	if err := st.Save(far); err != nil {
		t.Fatal(err)
	}
	if ts, _ := st.times(); len(ts) != 1 {
		t.Fatalf("kept %d snapshots", len(ts))
	}
}
