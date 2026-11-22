package confapply

import (
	"testing"
	"time"

	"github.com/noahzmr/testudo/internal/model"
)

// kindStage is a fake stage that says what it reads.
type kindStage struct{ *fakeStage }

func (kindStage) Kinds() []model.Kind { return []model.Kind{model.KindAlias} }

func TestStatusReportsKindsSyncAndFailures(t *testing.T) {
	r := newRig(t, time.Hour)
	r.eng.Apply(ctx, "alice", "", addAlias("web"))
	r.eng.Confirm("alice")
	r.store.Close()

	// After a reboot the filter stage refuses the model it should run.
	r.a.failApply = "web"
	r.open(t, time.Hour)
	eng, err := New(r.store, Options{Dir: t.TempDir(), Window: time.Hour}, kindStage{r.a}, r.b)
	if err != nil {
		t.Fatal(err)
	}
	if err := eng.Start(ctx); err == nil {
		t.Fatal("the start should fail")
	}
	st := eng.Status()
	f := st["filter"]
	if len(f.Kinds) != 1 || f.Kinds[0] != model.KindAlias {
		t.Errorf("kinds of filter: %v", f.Kinds)
	}
	if f.InSync || f.Failure == nil || f.Failure.Phase != "apply" {
		t.Errorf("filter after a failed start: %+v", f)
	}
	if st["routing"].InSync || st["routing"].Failure != nil {
		t.Errorf("routing never applied, without a failure of its own: %+v", st["routing"])
	}

	// Once the stage takes the model, the failure is gone.
	r.a.failApply = ""
	if err := eng.Start(ctx); err != nil {
		t.Fatal(err)
	}
	for name, s := range eng.Status() {
		if !s.InSync || s.Failure != nil {
			t.Errorf("%s after a good start: %+v", name, s)
		}
	}
}
