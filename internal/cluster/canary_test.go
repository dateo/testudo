package cluster

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/noahzmr/testudo/internal/confapply"
	"github.com/noahzmr/testudo/internal/confstore"
)

// follower returns a member that does not lead.
func (f *fleet) follower() *site {
	l := f.lead()
	for _, s := range f.sites {
		if s != l {
			return s
		}
	}
	return nil
}

// canary makes every member choose id as the canary and allow maxFailed
// failures (the policy is the model's; any member may lead).
func (f *fleet) canary(id string, maxFailed int) {
	for _, s := range f.sites {
		s.eng.SetCanaryPolicy(func(*confstore.State) (string, int) { return id, maxFailed })
	}
}

// TestAnotherMemberIsTheCanary: the change goes to the chosen member
// first; the leader waits for its report before anyone else applies it.
func TestAnotherMemberIsTheCanary(t *testing.T) {
	f := newFleet(t, time.Minute, "a", "b", "c")
	l, c := f.lead(), f.follower()
	f.canary(c.id, 0)
	if _, err := l.eng.Apply(ctx, "alice", "", create("one")); err != nil {
		t.Fatal(err)
	}
	f.eventually("every member runs the change", f.allRun("one"))
	// The canary ran it before the others.
	var first time.Time
	for _, s := range f.sites {
		s := s
		f.eventually(s.id+" reported", func() bool {
			r, ok := l.node.State().Results[s.id]
			return ok && r.OK && r.Index >= 1
		})
		if s == c {
			first = l.node.State().Results[s.id].At
		}
	}
	for _, s := range f.sites {
		if s != c && l.node.State().Results[s.id].At.Before(first) {
			t.Errorf("%s applied before the canary", s.id)
		}
	}
	if err := l.eng.Confirm("alice"); err != nil {
		t.Fatal(err)
	}
}

// TestFailingCanaryTakesTheChangeBack: the chosen canary cannot apply the
// change; nobody else ever runs it, and it is reverted.
func TestFailingCanaryTakesTheChangeBack(t *testing.T) {
	f := newFleet(t, time.Minute, "a", "b", "c")
	l, c := f.lead(), f.follower()
	if _, err := l.eng.Apply(ctx, "alice", "", create("good")); err != nil {
		t.Fatal(err)
	}
	l.eng.Confirm("alice")
	f.eventually("every member runs the first change", f.allRun("good"))
	f.canary(c.id, 0)
	c.stage.unhealthy = "bad"
	if _, err := l.eng.Apply(ctx, "alice", "", create("bad")); err != nil {
		t.Fatal(err)
	}
	f.eventually("the change is reverted everywhere", func() bool {
		for _, s := range f.sites {
			if s.names()["bad"] || s.stage.now() != "good" {
				return false
			}
			if _, pending := s.eng.Pending(); pending {
				return false
			}
		}
		return true
	})
	for _, s := range f.sites {
		if s != c && s.stage.ran("bad") {
			t.Errorf("%s ran the change the canary rejected", s.id)
		}
	}
	if !c.stage.ran("bad") {
		t.Error("the canary never ran the change; the test proves nothing")
	}
	recs, _ := l.store.History(0, 1)
	if len(recs) != 1 || recs[0].Type != "revert" || !strings.Contains(recs[0].Note, "canary "+c.id) {
		t.Errorf("last record: %+v", recs)
	}
}

// TestUnreachableCanary: the canary never reports. The change cannot be
// confirmed and goes away when its time is up; nobody ran it.
func TestUnreachableCanary(t *testing.T) {
	f := newFleet(t, 1500*time.Millisecond, "a", "b", "c")
	l := f.lead()
	f.canary("nobody", 0)
	if _, err := l.eng.Apply(ctx, "alice", "", create("lost")); err != nil {
		t.Fatal(err)
	}
	if err := l.eng.Confirm("alice"); !errors.Is(err, confapply.ErrCanaryPending) {
		t.Errorf("confirm before the canary: %v", err)
	}
	f.eventually("the change is gone", func() bool {
		for _, s := range f.sites {
			if s.names()["lost"] {
				return false
			}
			if _, pending := s.eng.Pending(); pending {
				return false
			}
		}
		return true
	})
	for _, s := range f.sites {
		if s.stage.ran("lost") {
			t.Errorf("%s ran a change no canary tried", s.id)
		}
	}
}

// TestToleratedFailure: with one failure allowed, a member that cannot
// apply the change does not take it back for the others.
func TestToleratedFailure(t *testing.T) {
	f := newFleet(t, time.Minute, "a", "b", "c")
	l, weak := f.lead(), f.follower()
	f.canary("", 1)
	weak.stage.failApply = "bumpy"
	if _, err := l.eng.Apply(ctx, "alice", "", create("bumpy")); err != nil {
		t.Fatal(err)
	}
	f.eventually("the weak member reported its failure", func() bool {
		r, ok := l.node.State().Results[weak.id]
		return ok && !r.OK
	})
	time.Sleep(500 * time.Millisecond)
	for _, s := range f.sites {
		if s != weak && s.stage.now() != "bumpy" {
			t.Errorf("%s runs %q", s.id, s.stage.now())
		}
	}
	if err := l.eng.Confirm("alice"); err != nil {
		t.Errorf("confirm with a tolerated failure: %v", err)
	}
}
