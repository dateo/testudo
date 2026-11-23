package confapply

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/noahzmr/testudo/internal/confstore"
	"github.com/noahzmr/testudo/internal/model"
)

func createOp(t *testing.T, e model.Entity) []confstore.Op {
	t.Helper()
	raw, err := json.Marshal(e)
	if err != nil {
		t.Fatal(err)
	}
	return []confstore.Op{{Type: confstore.OpCreate, Kind: e.Kind(), ID: e.GetMeta().ID, Object: raw}}
}

// ADR 0017, option A: a change that alters nothing a stage runs applies
// at once, with nothing to confirm; a change a stage renders differently
// waits, and so does any change of an access kind whatever it renders.
func TestConfirmationByImpact(t *testing.T) {
	r := newRig(t, time.Hour)
	zone := &model.Zone{Meta: model.Meta{ID: "00000000-0000-4000-8000-00000000d001", Name: "lan", Scope: model.ScopeGlobal}, DefaultAction: "accept"}
	im, err := r.eng.Impact(ctx, "alice", createOp(t, zone))
	if err != nil || im.Confirm || len(im.Stages) != 0 {
		t.Fatalf("impact of a zone the stages do not read: %+v %v", im, err)
	}
	p, err := r.eng.Apply(ctx, "alice", "a zone", createOp(t, zone))
	if err != nil || !p.Direct || !p.Deadline.IsZero() {
		t.Fatalf("direct: %+v %v", p, err)
	}
	if _, pending := r.eng.Pending(); pending {
		t.Fatal("a direct change waits for confirmation")
	}
	if strings.Contains(strings.Join(r.log, " "), "apply") {
		t.Fatalf("a stage applied for a direct change: %v", r.log)
	}

	im, _ = r.eng.Impact(ctx, "alice", addAlias("web"))
	if !im.Confirm || strings.Join(im.Stages, ",") != "filter,routing" {
		t.Fatalf("impact of an alias: %+v", im)
	}
	if p, err := r.eng.Apply(ctx, "alice", "an alias", addAlias("web")); err != nil || p.Direct {
		t.Fatalf("an alias: %+v %v", p, err)
	}
	if err := r.eng.Confirm("alice"); err != nil {
		t.Fatal(err)
	}

	user := &model.User{Meta: model.Meta{ID: "00000000-0000-4000-8000-00000000d002", Name: "carol", Scope: model.ScopeGlobal}, Username: "carol", Source: "local"}
	im, _ = r.eng.Impact(ctx, "alice", createOp(t, user))
	if !im.Confirm || len(im.Stages) != 0 || strings.Join(im.Access, ",") != "user" {
		t.Fatalf("impact of a user: %+v", im)
	}
	if p, err := r.eng.ApplyConfirmed(ctx, "system", "a user", createOp(t, user)); err != nil || p.Direct {
		t.Fatalf("a user: %+v %v", p, err)
	}
	if _, pending := r.eng.Pending(); pending {
		t.Fatal("ApplyConfirmed left the change waiting")
	}
}
