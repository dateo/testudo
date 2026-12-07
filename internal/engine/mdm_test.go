package engine

import (
	"context"
	"errors"
	"net/http"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/dateo/testudo/internal/mdm"
	"github.com/dateo/testudo/internal/model"
	"github.com/dateo/testudo/internal/posture"
	"github.com/dateo/testudo/internal/secrets"
)

// fakeMDM answers lookups from a map, or fails.
type fakeMDMClient struct {
	records map[string]*mdm.Record
	err     error
	asked   *int
}

func (f fakeMDMClient) Lookup(_ context.Context, serial string) (*mdm.Record, error) {
	*f.asked++
	return f.records[serial], f.err
}

// TestJudgeMDM (ADR 0044): an MDM record counts for the phone that
// reports its serial number only when it belongs to the phone's user and
// no other phone claims the serial; a failed lookup keeps what the MDM
// said before, and posture.Read hands the MDM's view to the checks.
func TestJudgeMDM(t *testing.T) {
	e := &Engine{}
	e.conf.secrets = secrets.Store{Dir: filepath.Join(t.TempDir(), "secrets")}
	if err := e.conf.secrets.Put(credName("c1"), []byte("s3cret")); err != nil {
		t.Fatal(err)
	}
	asked := 0
	client := &fakeMDMClient{asked: &asked, records: map[string]*mdm.Record{
		"F2LXK0ABHG7F": {ID: "d-1", User: "Alice@Example.com", OS: "ios", OSVersion: "18.1", Managed: true, Encrypted: true, Compliant: true, LastContact: time.Now().Add(-time.Minute)},
		"BOBSPHONE001": {ID: "d-2", User: "bob@example.com", OS: "ios", OSVersion: "18.1", Managed: true, LastContact: time.Now()},
	}}
	e.mdm.newClient = func(c *model.MDMConnection, secret string, _ *http.Client) (mdm.Client, error) {
		if secret != "s3cret" {
			t.Errorf("secret %q", secret)
		}
		return client, nil
	}
	st := fakeState{
		model.KindUser: {&model.User{Meta: model.Meta{ID: "u1"}, Username: "alice", Email: "alice@example.com"},
			&model.User{Meta: model.Meta{ID: "u2"}, Username: "bob", Email: "bob@example.com"}},
		model.KindMobileDevice: {&model.MobileDevice{Meta: model.Meta{ID: "ph", Name: "alice-phone"}, User: model.Ref[model.User]{ID: "u1"}},
			&model.MobileDevice{Meta: model.Meta{ID: "ph2", Name: "bob-phone"}, User: model.Ref[model.User]{ID: "u2"}}},
		model.KindMDMConnection: {&model.MDMConnection{Meta: model.Meta{ID: "m1", Name: "intune"}, Type: "intune", Enabled: true, TenantID: "t", ClientID: "cid",
			Credential: model.Ref[model.Credential]{ID: "c1"}}},
	}
	report := func(dev, serial string) {
		if err := posture.Write(e.conf.secrets, model.DevicePosture{Device: dev, OS: "ios", OSVersion: "17.0", Managed: true, AppVersion: "1.5", MDMSerial: serial, ReportedAt: time.Now()}); err != nil {
			t.Fatal(err)
		}
	}
	judge := func(dev string) posture.MDMState {
		t.Helper()
		m, ok := e.judgeMDM(context.Background(), st, dev)
		if !ok {
			t.Fatalf("%s: no state", dev)
		}
		if err := posture.WriteMDM(e.conf.secrets, m); err != nil {
			t.Fatal(err)
		}
		return m
	}
	mdmStep := model.AccessStep{Type: model.StepDevice, RequireMDM: true, Compliant: true, MinOSVersion: "18", OS: "ios"}

	// Before anyone asked, the phone's own report stands, and an MDM step
	// says why it fails.
	report("ph", "F2LXK0ABHG7F")
	if p, _ := posture.Read(e.conf.secrets, "ph"); p.FromMDM || p.MDMProblem != "not looked up in the MDM yet" {
		t.Errorf("not asked yet: %+v", p)
	}
	// Alice's phone and her record: the MDM's view counts, the app's
	// version stays.
	if m := judge("ph"); m.Posture == nil || m.Connection != "m1" || m.Problem != "" {
		t.Fatalf("matched: %+v", m)
	}
	p, _ := posture.Read(e.conf.secrets, "ph")
	if !p.FromMDM || p.OSVersion != "18.1" || !p.Compliant || p.AppVersion != "1.5" {
		t.Fatalf("read: %+v", p)
	}
	if ok, why := mdmStep.Meets(p, time.Now()); !ok {
		t.Errorf("MDM step: %s", why)
	}
	// The MDM cannot be reached: what it said stays, with the reason.
	client.err = errors.New("HTTP 503: busy")
	if m := judge("ph"); m.Posture == nil || !strings.Contains(m.Problem, "could not be asked: intune: HTTP 503: busy") {
		t.Errorf("unreachable: %+v", m)
	}
	client.err = nil
	// Alice's app claims Bob's phone: the record is Bob's.
	report("ph", "BOBSPHONE001")
	if m := judge("ph"); m.Posture != nil || m.Problem != "intune gives serial BOBSPHONE001 to bob@example.com, not to alice" {
		t.Errorf("someone else's record: %+v", m)
	}
	if ok, why := mdmStep.Meets(func() model.DevicePosture { p, _ := posture.Read(e.conf.secrets, "ph"); return p }(), time.Now()); ok || !strings.Contains(why, "not to alice") {
		t.Errorf("step on someone else's record: %v %s", ok, why)
	}
	// Two phones claim one serial: neither gets it.
	report("ph", "F2LXK0ABHG7F")
	report("ph2", "f2lxk0abhg7f")
	if m := judge("ph"); m.Posture != nil || !strings.Contains(m.Problem, "two paired devices claim serial F2LXK0ABHG7F") {
		t.Errorf("claimed twice: %+v", m)
	}
	report("ph2", "")
	// Unknown to the MDM; no connection enabled; no serial at all.
	report("ph", "UNKNOWN00001")
	if m := judge("ph"); m.Problem != "no MDM knows serial UNKNOWN00001" {
		t.Errorf("unknown: %+v", m)
	}
	st[model.KindMDMConnection][0].(*model.MDMConnection).Enabled = false
	if m := judge("ph"); m.Problem != "no MDM connection is enabled" {
		t.Errorf("no connection: %+v", m)
	}
	report("ph", "")
	if _, ok := e.judgeMDM(context.Background(), st, "ph"); ok {
		t.Error("a phone without a serial number has an MDM state")
	}
}

// TestCheckMDMEvery: a phone's reports ask the MDM at most every five
// minutes; the leader's refresh asks anyway.
func TestCheckMDMEvery(t *testing.T) {
	e := &Engine{}
	e.conf.secrets = secrets.Store{Dir: filepath.Join(t.TempDir(), "secrets")}
	_ = e.conf.secrets.Put(credName("c1"), []byte("s"))
	asked := 0
	e.mdm.newClient = func(*model.MDMConnection, string, *http.Client) (mdm.Client, error) {
		return fakeMDMClient{asked: &asked}, nil
	}
	st := fakeState{
		model.KindUser:         {&model.User{Meta: model.Meta{ID: "u1"}, Username: "alice"}},
		model.KindMobileDevice: {&model.MobileDevice{Meta: model.Meta{ID: "ph"}, User: model.Ref[model.User]{ID: "u1"}}},
		model.KindMDMConnection: {&model.MDMConnection{Meta: model.Meta{ID: "m1"}, Type: "jamf", Enabled: true, URL: "https://x", ClientID: "c",
			Credential: model.Ref[model.Credential]{ID: "c1"}}},
	}
	_ = posture.Write(e.conf.secrets, model.DevicePosture{Device: "ph", OS: "ios", MDMSerial: "F2LXK0ABHG7F", ReportedAt: time.Now()})
	check := func(force bool) {
		e.checkMDM(context.Background(), st, "ph", force)
	}
	check(false)
	check(false)
	if asked != 1 {
		t.Errorf("two reports in a row asked %d times", asked)
	}
	check(true)
	if asked != 2 {
		t.Errorf("the refresh did not ask: %d", asked)
	}
	if m, ok := posture.ReadMDM(e.conf.secrets, "ph"); !ok || m.Problem != "no MDM knows serial F2LXK0ABHG7F" {
		t.Errorf("kept: %+v %v", m, ok)
	}
}
