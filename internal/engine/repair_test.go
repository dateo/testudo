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
	"github.com/noahzmr/testudo/internal/model"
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

// A discovery whose profile's credential has no value yet does not poll:
// it waits, not fails (seen in the scan lab: the seed creates the
// credential and sets its value a moment later).
func TestInfraWaitsForCredentials(t *testing.T) {
	e := credEngine(t)
	defer e.conf.store.Close()
	ctx := context.Background()
	cred := &model.Credential{Meta: model.Meta{ID: "00000000-0000-4000-8000-0000000000c1", Name: "snmp-auth"}, Type: "password"}
	prof := &model.SNMPProfile{Meta: model.Meta{ID: "00000000-0000-4000-8000-0000000000c2", Name: "lab"}, Version: "v3", Username: "opsanio",
		SecurityLevel: "authNoPriv", AuthCredential: model.Ref[model.Credential]{ID: cred.ID}}
	disc := &model.InfraDiscovery{Meta: model.Meta{ID: "00000000-0000-4000-8000-0000000000c3", Name: "lab"}, Enabled: true,
		Seeds: []string{"192.0.2.1"}, Profiles: []model.Ref[model.SNMPProfile]{{ID: prof.ID}}, Every: "15m"}
	for _, o := range []model.Entity{cred, prof, disc} {
		if _, err := e.conf.store.Create(ctx, "test", o); err != nil {
			t.Fatal(err)
		}
	}
	_, err := e.startInfra(ctx, "test", []*model.InfraDiscovery{disc})
	if !errors.Is(err, ErrInfraNotReady) || !strings.Contains(err.Error(), "no value") {
		t.Fatalf("started without the value: %v", err)
	}
	if !e.infra.last[disc.ID].IsZero() {
		t.Error("counted as run: the schedule would wait a whole interval")
	}
}

// TestInfraV2CIsAnOptIn: a v2c profile is used only where the discovery
// allows SNMPv2c (network devices ADR N2).
func TestInfraV2CIsAnOptIn(t *testing.T) {
	e := credEngine(t)
	defer e.conf.store.Close()
	ctx := context.Background()
	cred := &model.Credential{Meta: model.Meta{ID: "00000000-0000-4000-8000-0000000000d1", Name: "community"}, Type: "password"}
	prof := &model.SNMPProfile{Meta: model.Meta{ID: "00000000-0000-4000-8000-0000000000d2", Name: "old-gear"}, Version: "v2c",
		Community: model.Ref[model.Credential]{ID: cred.ID}}
	for _, o := range []model.Entity{cred, prof} {
		if _, err := e.conf.store.Create(ctx, "test", o); err != nil {
			t.Fatal(err)
		}
	}
	testnetPut(t, e, cred.ID, "s3cret")
	refs := []model.Ref[model.SNMPProfile]{{ID: prof.ID}}
	st := e.conf.store.Current()
	if _, err := e.snmpProfiles(st, refs, false); err == nil || !strings.Contains(err.Error(), "not allowed") {
		t.Fatalf("a v2c profile was used without the opt-in: %v", err)
	}
	ps, err := e.snmpProfiles(st, refs, true)
	if err != nil || len(ps) != 1 || ps[0].Community != "s3cret" {
		t.Fatalf("with the opt-in: %+v %v", ps, err)
	}
}

func testnetPut(t *testing.T, e *Engine, credID, value string) {
	t.Helper()
	if err := e.conf.secrets.Put(credName(credID), []byte(value)); err != nil {
		t.Fatal(err)
	}
}
