package web

import (
	"crypto/ecdsa"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"testing"
	"time"

	"github.com/dateo/testudo/internal/model"
	"github.com/dateo/testudo/internal/posture"
)

// postureBody is a report signed by the phone's key at a time.
func (p *phone) postureBody(t *testing.T, report model.DevicePosture, at time.Time) map[string]any {
	t.Helper()
	sum := sha256.Sum256(posture.Message(p.id, at.Unix(), report))
	sig, err := ecdsa.SignASN1(rand.Reader, p.key, sum[:])
	if err != nil {
		t.Fatal(err)
	}
	return map[string]any{"report": map[string]any{"os": report.OS, "os_version": report.OSVersion, "screen_lock": report.ScreenLock,
		"disk_encrypted": report.DiskEncrypted, "managed": report.Managed, "app_version": report.AppVersion},
		"time": at.Unix(), "signature": base64.StdEncoding.EncodeToString(sig)}
}

// TestMobilePosture (ADR 0043, decision 2): a paired phone reports its
// posture signed with its key; the node keeps it, stamped with its own
// clock, in the secret store; a console session, a report other than
// the signed one, a reused signature and a clock off by minutes are refused;
// unpairing drops the report.
func TestMobilePosture(t *testing.T) {
	s, _ := mobileServer(t)
	ph, tok := pairedPhone(t, s, "alice-phone")
	path := "/api/v1/me/devices/current/posture"
	report := model.DevicePosture{OS: "ios", OSVersion: "17.5.1", ScreenLock: true, DiskEncrypted: true, AppVersion: "1.4"}

	if c := do(t, s, aliceSession(t, s, "POST", path, ph.postureBody(t, report, time.Now())), nil); c != 403 {
		t.Errorf("a console session reporting: %d", c)
	}
	forged := ph.postureBody(t, report, time.Now())
	forged["report"].(map[string]any)["os_version"] = "18.2"
	if c := do(t, s, bearerJSON("POST", path, tok, forged), nil); c != 403 {
		t.Errorf("a report other than the signed one: %d", c)
	}
	if c := do(t, s, bearerJSON("POST", path, tok, ph.postureBody(t, report, time.Now().Add(-5*time.Minute))), nil); c != 403 {
		t.Errorf("a clock five minutes off: %d", c)
	}
	if c := do(t, s, bearerJSON("POST", path, tok, ph.postureBody(t, model.DevicePosture{OS: "beos", OSVersion: "5"}, time.Now())), nil); c != 400 {
		t.Errorf("an unknown OS: %d", c)
	}
	if c := do(t, s, bearerJSON("POST", path, tok, ph.postureBody(t, model.DevicePosture{OS: "ios", OSVersion: "17\ntrue"}, time.Now())), nil); c != 400 {
		t.Errorf("a version of two lines: %d", c)
	}
	body := ph.postureBody(t, report, time.Now())
	if c := do(t, s, bearerJSON("POST", path, tok, body), nil); c != 200 {
		t.Fatalf("report: %d", c)
	}
	if c := do(t, s, bearerJSON("POST", path, tok, body), nil); c != 403 {
		t.Errorf("the same signature again: %d", c)
	}
	p, ok := posture.Read(s.Engine.LocalSecrets(), ph.id)
	if !ok || p.OS != "ios" || p.OSVersion != "17.5.1" || !p.ScreenLock || !p.DiskEncrypted || p.Managed || time.Since(p.ReportedAt) > time.Minute {
		t.Fatalf("kept: %+v %v", p, ok)
	}
	if c := do(t, s, aliceSession(t, s, "DELETE", "/api/v1/me/devices/"+ph.id, nil), nil); c != 204 {
		t.Fatalf("unpair: %d", c)
	}
	if _, ok := posture.Read(s.Engine.LocalSecrets(), ph.id); ok {
		t.Error("the report outlived the unpaired phone")
	}
}
