package confapply

import (
	"strings"
	"testing"
	"time"

	"github.com/noahzmr/testudo/internal/confstore"
)

// viewCluster is a cluster member that only answers View.
type viewCluster struct{ p *Pending }

func (viewCluster) NodeID() string                     { return "m2" }
func (viewCluster) IsLeader() bool                     { return false }
func (viewCluster) AttachPending(Pending, string, int) {}
func (viewCluster) AttachClear()                       {}
func (viewCluster) ClearPending() error                { return nil }
func (viewCluster) OpenRollout(int64) error            { return nil }
func (v viewCluster) View() ClusterView                { return ClusterView{Pending: v.p} }
func (viewCluster) Report(int64, error, string)        {}

// A member answers what is pending while an apply runs: the apply holds
// the engine's lock for as long as its stages take (Suricata's start, a
// minute and more in the scan lab), and the console, the seed's
// confirmation and the operator's tools ask meanwhile.
func TestAMemberAnswersPendingDuringAnApply(t *testing.T) {
	r := newRig(t, time.Minute)
	r.eng.SetCluster(viewCluster{p: &Pending{Index: 7}}, 0)
	r.eng.mu.Lock() // an apply in progress
	got := make(chan Pending, 1)
	go func() {
		p, _ := r.eng.Pending()
		got <- p
	}()
	select {
	case p := <-got:
		if p.Index != 7 {
			t.Errorf("pending %+v, want the cluster's index 7", p)
		}
	case <-time.After(2 * time.Second):
		t.Error("Pending waited for the apply")
	}
	r.eng.mu.Unlock()
}

// constStage renders the same artifact whatever the model says: a stage a
// change does not reach.
type constStage struct{ fakeStage }

func (c *constStage) Render(*confstore.State) ([]byte, error) { return []byte("the same"), nil }

// TestOnlyTheStagesAChangeAltersAreChecked: a change checks the stages
// whose artifact it alters, not the others, whose dry runs (nft -c, Kea,
// Unbound, FRR, Traefik, Suricata) added up to some 12 seconds for every
// change on the scan lab's nodes. Plan (a dry run of its own) checks all.
func TestOnlyTheStagesAChangeAltersAreChecked(t *testing.T) {
	r := &rig{dir: t.TempDir()}
	r.a = &fakeStage{name: "filter", log: &r.log}
	other := &constStage{fakeStage{name: "services", log: &r.log}}
	var err error
	if r.store, err = confstore.Open(r.dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { r.store.Close() })
	if r.eng, err = New(r.store, Options{Dir: r.dir, Window: time.Minute}, r.a, other); err != nil {
		t.Fatal(err)
	}
	if err := r.eng.Start(ctx); err != nil {
		t.Fatal(err)
	}
	r.log = nil
	if _, err := r.eng.Apply(ctx, "alice", "", addAlias("web")); err != nil {
		t.Fatal(err)
	}
	got := strings.Join(r.log, " ")
	if !strings.Contains(got, "filter:check") || strings.Contains(got, "services:check") {
		t.Errorf("checked: %s; want the filter only", got)
	}
	r.log = nil
	if _, _, err := r.eng.Plan(ctx, "alice", addAlias("db")); err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(r.log, " "); !strings.Contains(got, "services:check") {
		t.Errorf("a plan checked %s; want every stage", got)
	}
}
