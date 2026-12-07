package engine

import (
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/dateo/testudo/internal/fwrender"
	"github.com/dateo/testudo/internal/model"
	"github.com/dateo/testudo/internal/posture"
	"github.com/dateo/testudo/internal/secrets"
)

type fakeState map[model.Kind][]model.Entity

func (f fakeState) List(k model.Kind) []model.Entity { return f[k] }

func (f fakeState) Get(k model.Kind, id string) (model.Entity, bool) {
	for _, e := range f[k] {
		if e.GetMeta().ID == id {
			return e, true
		}
	}
	return nil, false
}

// TestGateElements (ADR 0043): a policy's posture set holds the peers
// of the phones whose latest report meets its device step now; an old
// report, an outdated OS, a disabled phone or peer, and a laptop without
// a phone stay out.
func TestGateElements(t *testing.T) {
	e := &Engine{}
	e.conf.secrets = secrets.Store{Dir: filepath.Join(t.TempDir(), "secrets")}
	now := time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC)
	report := func(dev, ver string, age time.Duration) {
		if err := posture.Write(e.conf.secrets, model.DevicePosture{Device: dev, OS: "ios", OSVersion: ver, ScreenLock: true, ReportedAt: now.Add(-age)}); err != nil {
			t.Fatal(err)
		}
	}
	report("ok", "17.5", time.Minute)
	report("old-os", "16.7", time.Minute)
	report("stale", "17.5", 2*time.Hour)
	report("off", "17.5", time.Minute)
	report("off-peer", "17.5", time.Minute)
	phone := func(id string, disabled bool) model.Entity {
		return &model.MobileDevice{Meta: model.Meta{ID: id}, Platform: "ios", Disabled: disabled}
	}
	peer := func(addr, dev string, enabled bool) model.Entity {
		return &model.WGPeer{Enabled: enabled, AllowedIPs: []string{addr}, Device: model.Ref[model.MobileDevice]{ID: dev}}
	}
	st := fakeState{
		model.KindAccessPolicy: {
			&model.AccessPolicy{Meta: model.Meta{ID: "p1"}, Steps: []model.AccessStep{{Type: model.StepWho, Everyone: true},
				{Type: model.StepDevice, OS: "ios", MinOSVersion: "17.4", ScreenLock: true}, {Type: model.StepGrant}}},
			&model.AccessPolicy{Meta: model.Meta{ID: "p2"}, Steps: []model.AccessStep{{Type: model.StepWho, Everyone: true}, {Type: model.StepGrant}}},
		},
		model.KindMobileDevice: {phone("ok", false), phone("old-os", false), phone("stale", false), phone("off", true), phone("off-peer", false)},
		model.KindWGPeer: {
			peer("10.8.0.4/32", "ok", true), peer("10.8.0.5/32", "old-os", true), peer("10.8.0.6/32", "stale", true),
			peer("10.8.0.7/32", "off", true), peer("10.8.0.8/32", "off-peer", false), peer("10.8.0.2/32", "", true),
		},
	}
	out := map[string][]string{}
	e.gateElements(st, now, out)
	if got, want := out[fwrender.GateKey("p1")], []string{"10.8.0.4/32"}; !reflect.DeepEqual(got, want) {
		t.Errorf("posture set %v, want %v", got, want)
	}
	if _, ok := out[fwrender.GateKey("p2")]; ok {
		t.Errorf("a policy without a device step got a posture set")
	}
	if len(out) != 1 {
		t.Errorf("elements: %v", out)
	}
}

// TestJudgeGates (ADR 0043): while a grant lasts, its user's phone
// falling below the device step pauses it, cuts the phone's connections
// to the resource and reloads the packet filter; a fresh report resumes
// it; a tick without change does nothing.
func TestJudgeGates(t *testing.T) {
	e := &Engine{}
	e.conf.secrets = secrets.Store{Dir: filepath.Join(t.TempDir(), "secrets")}
	now := time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC)
	report := func(ver string, at time.Time) {
		if err := posture.Write(e.conf.secrets, model.DevicePosture{Device: "ph", OS: "ios", OSVersion: ver, ReportedAt: at}); err != nil {
			t.Fatal(err)
		}
	}
	st := fakeState{
		model.KindAccessPolicy: {&model.AccessPolicy{Meta: model.Meta{ID: "p1"}, Resource: model.Ref[model.AccessResource]{ID: "r1"},
			Steps: []model.AccessStep{{Type: model.StepWho, Everyone: true}, {Type: model.StepDevice, OS: "ios", MinOSVersion: "17.4", MaxReportAge: "10m"}, {Type: model.StepGrant}}}},
		model.KindMobileDevice: {&model.MobileDevice{Meta: model.Meta{ID: "ph"}, User: model.Ref[model.User]{ID: "u1"}, Platform: "ios"}},
		model.KindWGPeer:       {&model.WGPeer{Enabled: true, AllowedIPs: []string{"10.8.0.4/32"}, Device: model.Ref[model.MobileDevice]{ID: "ph"}}},
		model.KindAccessGrant: {&model.AccessGrant{Meta: model.Meta{ID: "g1"}, Request: "req1", User: model.Ref[model.User]{ID: "u1"},
			Resource: model.Ref[model.AccessResource]{ID: "r1"}, Policy: model.Ref[model.AccessPolicy]{ID: "p1"}}},
	}
	var w gateWatch
	report("17.5", now)
	ch := e.judgeGates(st, &w, now)
	if !ch.reload || len(ch.cut) != 0 || len(ch.events) != 0 {
		t.Fatalf("first tick, phone passes: %+v", ch)
	}
	if ch = e.judgeGates(st, &w, now.Add(time.Minute)); ch.reload || len(ch.events) != 0 {
		t.Fatalf("nothing changed: %+v", ch)
	}
	// The report ages out.
	ch = e.judgeGates(st, &w, now.Add(11*time.Minute))
	if !ch.reload || !reflect.DeepEqual(ch.cut, map[string][]string{"r1": {"10.8.0.4/32"}}) {
		t.Fatalf("aged out: %+v", ch)
	}
	if len(ch.events) != 1 || !ch.events[0].paused || ch.events[0].why != "no posture report in the last 10m0s" {
		t.Fatalf("aged out, events: %+v", ch.events)
	}
	// A fresh report with an old OS keeps it paused, without a new event.
	report("16.7", now.Add(12*time.Minute))
	if ch = e.judgeGates(st, &w, now.Add(12*time.Minute)); ch.reload || len(ch.events) != 0 {
		t.Fatalf("still below the step: %+v", ch)
	}
	// After the update it passes again.
	report("17.6", now.Add(13*time.Minute))
	ch = e.judgeGates(st, &w, now.Add(13*time.Minute))
	if !ch.reload || len(ch.cut) != 0 || len(ch.events) != 1 || ch.events[0].paused {
		t.Fatalf("resumed: %+v", ch)
	}
}

// TestJudgeGatesWindow (ADR 0043, phase 4): a time step's gate holds
// anyone while its window is open and nobody outside it; the window
// closing reloads the packet filter, cuts the policy's connections and
// pauses its grants with the reason; opening again resumes them. With a
// device step too, the phones pass only inside the window.
func TestJudgeGatesWindow(t *testing.T) {
	e := &Engine{}
	e.conf.secrets = secrets.Store{Dir: filepath.Join(t.TempDir(), "secrets")}
	monday9 := time.Date(2026, 12, 7, 8, 0, 0, 0, time.UTC) // 09:00 in Berlin
	office := model.AccessStep{Type: model.StepTime, Days: []string{"mon", "tue", "wed", "thu", "fri"}, StartTime: "08:00", EndTime: "18:00", TimeZone: "Europe/Berlin"}
	st := fakeState{
		model.KindAccessPolicy: {
			&model.AccessPolicy{Meta: model.Meta{ID: "p1", Name: "db-office"}, Resource: model.Ref[model.AccessResource]{ID: "r1"},
				Steps: []model.AccessStep{{Type: model.StepWho, Everyone: true}, office, {Type: model.StepApproval}, {Type: model.StepGrant}}},
			&model.AccessPolicy{Meta: model.Meta{ID: "p2"}, Resource: model.Ref[model.AccessResource]{ID: "r2"},
				Steps: []model.AccessStep{{Type: model.StepWho, Everyone: true}, {Type: model.StepDevice}, office, {Type: model.StepGrant}}},
		},
		model.KindMobileDevice: {&model.MobileDevice{Meta: model.Meta{ID: "ph"}, User: model.Ref[model.User]{ID: "u1"}, Platform: "ios"}},
		model.KindWGPeer:       {&model.WGPeer{Enabled: true, AllowedIPs: []string{"10.8.0.4/32"}, Device: model.Ref[model.MobileDevice]{ID: "ph"}}},
		model.KindAccessGrant: {&model.AccessGrant{Meta: model.Meta{ID: "g1"}, Request: "req1", User: model.Ref[model.User]{ID: "u1"},
			Resource: model.Ref[model.AccessResource]{ID: "r1"}, Policy: model.Ref[model.AccessPolicy]{ID: "p1"}}},
	}
	report := func(at time.Time) {
		if err := posture.Write(e.conf.secrets, model.DevicePosture{Device: "ph", OS: "ios", OSVersion: "18", ReportedAt: at}); err != nil {
			t.Fatal(err)
		}
	}
	report(monday9)
	var w gateWatch
	ch := e.judgeGates(st, &w, monday9)
	if !ch.reload || len(ch.events) != 0 || !reflect.DeepEqual(w.sets[fwrender.GateKey("p1")], fwrender.GateAnyone) {
		t.Fatalf("open: %+v %v", ch, w.sets)
	}
	if got := w.sets[fwrender.GateKey("p2")]; !reflect.DeepEqual(got, []string{"10.8.0.4/32"}) {
		t.Errorf("device and window: %v", got)
	}
	// 18:00 in Berlin: closed. The phone reported just now, but the
	// window is shut.
	evening := monday9.Add(9 * time.Hour)
	report(evening)
	ch = e.judgeGates(st, &w, evening)
	if !ch.reload || len(ch.closed) != 1 || ch.closed[0].ID != "p1" || len(w.sets[fwrender.GateKey("p1")]) != 0 || len(w.sets[fwrender.GateKey("p2")]) != 0 {
		t.Fatalf("closed: %+v %v", ch, w.sets)
	}
	if len(ch.events) != 1 || !ch.events[0].paused || ch.events[0].why != "outside its hours: mon, tue, wed, thu, fri 08:00-18:00 Europe/Berlin" {
		t.Fatalf("closed, events: %+v", ch.events)
	}
	// Tuesday morning: open again, and the grant resumes.
	ch = e.judgeGates(st, &w, monday9.Add(24*time.Hour))
	if !ch.reload || len(ch.events) != 1 || ch.events[0].paused {
		t.Fatalf("reopened: %+v", ch)
	}
}
