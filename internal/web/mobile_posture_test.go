package web

import (
	"crypto/ecdsa"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"testing"
	"time"

	"github.com/dateo/testudo/internal/posture"
)

// postureBody is a report signed by the phone's key at a time.
func (p *phone) postureBody(t *testing.T, report string, at time.Time) map[string]any {
	t.Helper()
	sum := sha256.Sum256(posture.Message(p.id, []byte(report), at.Unix()))
	sig, err := ecdsa.SignASN1(rand.Reader, p.key, sum[:])
	if err != nil {
		t.Fatal(err)
	}
	return map[string]any{"report": json.RawMessage(report), "time": at.Unix(), "signature": base64.StdEncoding.EncodeToString(sig)}
}

// TestMobilePosture (ADR 0043, decision 2): a paired phone reports its
// posture signed with its key; the node keeps it, stamped with its own
// clock, in the secret store; a console session, a report signed over
// other bytes, a reused signature and a clock off by minutes are refused;
// unpairing drops the report.
func TestMobilePosture(t *testing.T) {
	s, _ := mobileServer(t)
	ph, tok := pairedPhone(t, s, "alice-phone")
	path := "/api/v1/me/devices/current/posture"
	report := `{"os":"ios","os_version":"17.5.1","screen_lock":true,"disk_encrypted":true,"managed":false,"app_version":"1.4"}`

	if c := do(t, s, aliceSession(t, s, "POST", path, ph.postureBody(t, report, time.Now())), nil); c != 403 {
		t.Errorf("a console session reporting: %d", c)
	}
	forged := ph.postureBody(t, report, time.Now())
	forged["report"] = json.RawMessage(`{"os":"ios","os_version":"18.2","screen_lock":true}`)
	if c := do(t, s, bearerJSON("POST", path, tok, forged), nil); c != 403 {
		t.Errorf("a report other than the signed bytes: %d", c)
	}
	if c := do(t, s, bearerJSON("POST", path, tok, ph.postureBody(t, report, time.Now().Add(-5*time.Minute))), nil); c != 403 {
		t.Errorf("a clock five minutes off: %d", c)
	}
	if c := do(t, s, bearerJSON("POST", path, tok, ph.postureBody(t, `{"os":"beos","os_version":"5"}`, time.Now())), nil); c != 400 {
		t.Errorf("an unknown OS: %d", c)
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
