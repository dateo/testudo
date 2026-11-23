package engine

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/noahzmr/testudo/internal/confapply"
	"github.com/noahzmr/testudo/internal/confstore"
	"github.com/noahzmr/testudo/internal/events"
)

// downStage reports itself unhealthy until it is applied again, as the
// services stage does when a daemon exited.
type downStage struct {
	down    atomic.Bool
	applies atomic.Int32
}

func (*downStage) Name() string                            { return "services" }
func (*downStage) Render(*confstore.State) ([]byte, error) { return []byte("x"), nil }
func (*downStage) Check(context.Context, []byte) error     { return nil }
func (s *downStage) Apply(context.Context, []byte) error {
	s.applies.Add(1)
	s.down.Store(false)
	return nil
}
func (s *downStage) Healthy(context.Context) error {
	if s.down.Load() {
		return errors.New("unbound is not running (stopped)")
	}
	return nil
}

// A node outside a cluster puts back what drifted, and says so.
func TestStandaloneRepairsDrift(t *testing.T) {
	old := repairEvery
	repairEvery = 20 * time.Millisecond
	t.Cleanup(func() { repairEvery = old })
	e := credEngine(t)
	defer e.conf.store.Close()
	st := &downStage{}
	ap, err := confapply.New(e.conf.store, confapply.Options{Dir: filepath.Join(t.TempDir(), "apply")}, st)
	if err != nil {
		t.Fatal(err)
	}
	e.conf.apply = ap
	e.bus = events.NewBus(16)
	sub := e.bus.SubscribeKinds(events.KindAnomaly)
	defer sub.Close()
	st.down.Store(true)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go e.clusterLoop(ctx) // no cluster: the repair loop
	select {
	case ev := <-sub.C():
		if m := ev.Payload.(events.AnomalyPayload).Message; !strings.Contains(m, "unbound is not running") {
			t.Errorf("alert: %q", m)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("no drift alert")
	}
	if st.applies.Load() == 0 || st.down.Load() {
		t.Errorf("not applied again: %d applies, down %v", st.applies.Load(), st.down.Load())
	}
}
