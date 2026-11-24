package confapply

import (
	"testing"
	"time"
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
