package engine

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/noahzmr/testudo/internal/model"
	"github.com/noahzmr/testudo/internal/storage"
)

// This node's enabled schedules are due when their last run is older
// than their interval; another node's are not this node's to run.
func TestDueSchedules(t *testing.T) {
	e := credEngine(t)
	defer e.conf.store.Close()
	e.cfg.NodeName = "fw1"
	st, err := storage.Open(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	e.store = st
	ctx := context.Background()
	id := func(n int) string {
		return "00000000-0000-4000-8000-00000000c" + string(rune('0'+n/10)) + string(rune('0'+n%10)) + "0"
	}
	site := &model.Site{Meta: model.Meta{ID: id(1), Name: "hq"}}
	fw1 := &model.ClusterNode{Meta: model.Meta{ID: id(2), Name: "fw1"}, Site: model.Ref[model.Site]{ID: site.ID}, Hostname: "fw1", Address: "10.0.0.1"}
	fw2 := &model.ClusterNode{Meta: model.Meta{ID: id(3), Name: "fw2"}, Site: model.Ref[model.Site]{ID: site.ID}, Hostname: "fw2", Address: "10.0.0.2"}
	on := func(n int, name, node string, enabled bool) *model.ScanSchedule {
		return &model.ScanSchedule{Meta: model.Meta{ID: id(n), Name: name, Scope: model.NodeScope(node)}, Enabled: enabled, Target: "10.1.0.0/24", Profile: "quick", Every: "24h"}
	}
	for _, o := range []model.Entity{site, fw1, fw2, on(4, "lan", fw1.ID, true), on(5, "off", fw1.ID, false), on(6, "theirs", fw2.ID, true), on(7, "recent", fw1.ID, true)} {
		if _, err := e.conf.store.Create(ctx, "test", o); err != nil {
			t.Fatal(err)
		}
	}
	now := time.Now()
	_ = st.SaveScan(ctx, storage.Scan{ID: "r", Started: now.Add(-time.Hour), Target: "10.1.0.0/24", Profile: "quick", Actor: scheduleActor("recent"), State: "done"})
	_ = st.SaveScan(ctx, storage.Scan{ID: "l", Started: now.Add(-25 * time.Hour), Target: "10.1.0.0/24", Profile: "quick", Actor: scheduleActor("lan"), State: "done"})
	due := e.dueSchedules(ctx, e.conf.store.Current(), now)
	if len(due) != 1 || due[0].Name != "lan" {
		var names []string
		for _, s := range due {
			names = append(names, s.Name)
		}
		t.Fatalf("due: %v", names)
	}
}

// A schedule runs at most once an hour; the ports profile needs ports.
func TestScheduleRules(t *testing.T) {
	m := model.Meta{ID: "00000000-0000-4000-8000-0000000000e9", Name: "s", Scope: model.NodeScope("00000000-0000-4000-8000-0000000000ea")}
	if err := model.Validate(&model.ScanSchedule{Meta: m, Target: "10.1.0.0/24", Profile: "quick", Every: "10m"}); err == nil {
		t.Error("every ten minutes passed")
	}
	if err := model.Validate(&model.ScanSchedule{Meta: m, Target: "10.1.0.0/24", Profile: "ports", Every: "24h"}); err == nil {
		t.Error("the ports profile without ports passed")
	}
	if err := model.Validate(&model.ScanSchedule{Meta: m, Target: "10.1.0.0/24", Profile: "quick", Every: "24h"}); err != nil {
		t.Error(err)
	}
}
