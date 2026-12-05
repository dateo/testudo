package engine

import (
	"net/netip"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/dateo/testudo/internal/nac"
)

// TestNACSessionHandOver: the partner's sessions are known here (R6) and
// replace what it sent before; a MAC both have is the newer one's; this
// node's own sessions end with a Stop, with their switch's Accounting-On
// and after a day without a report; the key that sends them changes with a
// new decision, not with an interim update.
func TestNACSessionHandOver(t *testing.T) {
	e := &Engine{}
	e.nac.sessions = map[string]nacSession{}
	dec := func(mac, client, role string) (nac.Request, nac.Decision) {
		return nac.Request{MAC: mac}, nac.Decision{Accept: true, Result: "role", Role: role, Client: client, MAC: mac}
	}
	e.nacRecord(dec("aa:00:00:00:00:01", "sw1", "Corporate"))
	e.nacRecord(dec("aa:00:00:00:00:02", "sw2", "Printers"))
	keyBefore := nacSessionsKey(e.NACSessions())

	// What the partner decided: one MAC only it knows, one both know (its
	// decision newer).
	later := time.Now().Add(time.Minute)
	e.takePartnerNACSessions("fw2", []nacSession{
		{Request: nac.Request{MAC: "bb:00:00:00:00:01"}, Decision: nac.Decision{Role: "Guests"}, At: later, Seen: later},
		{Request: nac.Request{MAC: "aa:00:00:00:00:02"}, Decision: nac.Decision{Role: "Quarantine"}, At: later, Seen: later},
	})
	if s, ok := e.nacSessionOf("bb:00:00:00:00:01"); !ok || s.Decision.Role != "Guests" || s.From != "fw2" {
		t.Fatalf("the partner's session: %+v %v", s, ok)
	}
	if s, _ := e.nacSessionOf("aa:00:00:00:00:02"); s.Decision.Role != "Quarantine" {
		t.Errorf("the newer session of a MAC both know: %+v", s.Decision)
	}
	if s, _ := e.nacSessionOf("aa:00:00:00:00:01"); s.Decision.Role != "Corporate" || s.From != "" {
		t.Errorf("this node's own session: %+v", s)
	}
	if n := len(e.NACSessions()); n != 3 {
		t.Errorf("%d sessions, want 3 (one per MAC)", n)
	}
	// The partner's next list replaces the last.
	e.takePartnerNACSessions("fw2", nil)
	if _, ok := e.nacSessionOf("bb:00:00:00:00:01"); ok {
		t.Error("a session the partner no longer has is still here")
	}

	// An interim update keeps a session without changing what is sent.
	e.nacSeen("Interim-Update", "aa:00:00:00:00:01", "", "sw1")
	if nacSessionsKey(e.NACSessions()) != keyBefore {
		t.Error("an interim update would send every session again")
	}
	// Stop, the switch's restart, a day without a report.
	e.nacSeen("Stop", "aa:00:00:00:00:01", "", "sw1")
	if _, ok := e.nacSessionOf("aa:00:00:00:00:01"); ok {
		t.Error("a stopped session is still here")
	}
	if nacSessionsKey(e.NACSessions()) == keyBefore {
		t.Error("a stopped session does not change what is sent")
	}
	e.nacRecord(dec("aa:00:00:00:00:03", "sw2", "Corporate"))
	e.nacSeen("Accounting-On", "", "", "sw2")
	if n := len(e.NACSessions()); n != 0 {
		t.Errorf("%d sessions after sw2 restarted, want 0", n)
	}
	e.nacRecord(dec("aa:00:00:00:00:04", "sw1", "Corporate"))
	e.expireNACSessions(time.Now().Add(nacSessionTTL + time.Minute))
	if n := len(e.NACSessions()); n != 0 {
		t.Errorf("%d sessions after a day without a report", n)
	}
}

// TestNACStopOfAnEarlierSession: a change of authorization ends a session
// and the device authenticates again at once; the switch's Stop of the old
// session can come after the new decision (the lab's hostapd sent it after
// the quarantine's Accept, and the Quarantine session was gone). The Stop
// ends only the session it belongs to.
func TestNACStopOfAnEarlierSession(t *testing.T) {
	e := &Engine{}
	e.nac.sessions = map[string]nacSession{}
	mac := "aa:00:00:00:00:01"
	decide := func(role string) {
		e.nacRecord(nac.Request{MAC: mac}, nac.Decision{Accept: true, Result: "role", Role: role, Client: "sw1", MAC: mac})
	}
	role := func() string { s, _ := e.nacSessionOf(mac); return s.Decision.Role }

	decide("Corporate")
	e.nacSeen("Start", mac, "old-1", "sw1")
	decide("Quarantine") // after the Disconnect, before the old Stop
	e.nacSeen("Stop", mac, "old-1", "sw1")
	if role() != "Quarantine" {
		t.Fatal("the old session's Stop, before the new Start, ended the new session")
	}
	e.nacSeen("Start", mac, "new-2", "sw1")
	e.nacSeen("Stop", mac, "old-1", "sw1")
	if role() != "Quarantine" {
		t.Fatal("the old session's Stop, after the new Start, ended the new session")
	}
	e.nacSeen("Stop", mac, "new-2", "sw1")
	if _, ok := e.nacSessionOf(mac); ok {
		t.Fatal("the session's own Stop did not end it")
	}

	// Without a Start: a Stop well after the decision is the session's own.
	decide("Corporate")
	s := e.nac.sessions[mac]
	s.At = time.Now().Add(-time.Minute)
	e.nac.sessions[mac] = s
	e.nacSeen("Stop", mac, "lost-start", "sw1")
	if _, ok := e.nacSessionOf(mac); ok {
		t.Fatal("a Stop a minute after the decision did not end a session whose Start was lost")
	}
}

// TestCoASource: a change of authorization leaves from the pair's shared
// address in the switch's network (the lab's hostapd took changes only
// from 10.66.80.1 and ignored them from the transit's 10.66.1.18).
func TestCoASource(t *testing.T) {
	vips := []string{"10.66.1.18/29", "10.66.80.1/24", "fd00:66:80::1/64"}
	for to, want := range map[string]string{"10.66.80.5": "10.66.80.1", "10.66.1.21": "10.66.1.18", "192.0.2.9": "10.66.1.18", "fd00:66:80::5": "fd00:66:80::1"} {
		if got := coaSource(vips, netip.MustParseAddr(to)); got.String() != want {
			t.Errorf("to %s: from %s, want %s", to, got, want)
		}
	}
}

// TestNACChangeOnce: a change re-evaluates when it applies and again when
// it is confirmed; the second leaves a session alone that the first already
// sent toward the same answer (in the lab hostapd refused the second
// Disconnect, and a switch might bounce the port twice). A new decision,
// another answer, or half a minute later, and the change goes out again.
func TestNACChangeOnce(t *testing.T) {
	e := &Engine{}
	now := time.Now()
	decided := now.Add(-time.Minute)
	if e.nacChangedAlready("aa:00:00:00:00:01", decided, "true Quarantine", now) {
		t.Fatal("nothing was sent yet")
	}
	e.nacNoteChanged("aa:00:00:00:00:01", nacChanged{Session: decided, Want: "true Quarantine", At: now})
	if !e.nacChangedAlready("aa:00:00:00:00:01", decided, "true Quarantine", now.Add(time.Second)) {
		t.Error("the confirm's re-evaluation sends the same change again")
	}
	if e.nacChangedAlready("aa:00:00:00:00:01", now, "true Quarantine", now.Add(time.Second)) {
		t.Error("a new decision of the device is left alone")
	}
	if e.nacChangedAlready("aa:00:00:00:00:01", decided, "true Corporate", now.Add(time.Second)) {
		t.Error("a change toward another answer is left alone")
	}
	if e.nacChangedAlready("aa:00:00:00:00:01", decided, "true Quarantine", now.Add(nacChangeRepeat)) {
		t.Error("a session that never re-authenticated is never changed again")
	}
	e.nacNoteChanged("aa:00:00:00:00:02", nacChanged{Session: decided, Want: "false ", At: now.Add(nacChangeRepeat)})
	if _, ok := e.nac.changed["aa:00:00:00:00:01"]; ok {
		t.Error("old entries are kept for ever")
	}
}

// TestNACSessionsSurviveARestart: this node's own sessions are kept on
// disk, readable by the owner only, and come back on start without the
// partner's and without those nobody confirmed for a day; the file is
// written when they change, not with every interim update.
func TestNACSessionsSurviveARestart(t *testing.T) {
	dir := t.TempDir()
	e := &Engine{}
	e.cfg.StorageDir = dir
	e.nac.sessions = map[string]nacSession{}
	e.nacRecord(nac.Request{MAC: "aa:00:00:00:00:01", User: "ana", Cert: nac.Cert{CN: "ana", Serial: "0fc5e7d3"}},
		nac.Decision{Accept: true, Result: "role", Role: "Corporate", MAC: "aa:00:00:00:00:01"})
	old := time.Now().Add(-nacSessionTTL - time.Hour)
	e.nac.sessions["aa:00:00:00:00:02"] = nacSession{Request: nac.Request{MAC: "aa:00:00:00:00:02"}, At: old, Seen: old}
	e.takePartnerNACSessions("fw2", []nacSession{{Request: nac.Request{MAC: "bb:00:00:00:00:01"}, Seen: time.Now()}})

	var saved string
	e.saveNACSessions(&saved, false)
	fi, err := os.Stat(e.nacSessionsFile())
	if err != nil {
		t.Fatal(err)
	}
	if fi.Mode().Perm() != 0o600 {
		t.Errorf("the file is %v, want 0600", fi.Mode().Perm())
	}
	b, _ := os.ReadFile(e.nacSessionsFile())
	if strings.Contains(string(b), "bb:00:00:00:00:01") {
		t.Error("the partner's sessions were written as this node's")
	}
	before := fi.ModTime()
	time.Sleep(10 * time.Millisecond)
	e.nacSeen("Interim-Update", "aa:00:00:00:00:01", "", "")
	e.saveNACSessions(&saved, false)
	if fi, _ := os.Stat(e.nacSessionsFile()); !fi.ModTime().Equal(before) {
		t.Error("an interim update rewrote the file")
	}

	restarted := &Engine{}
	restarted.cfg.StorageDir = dir
	restarted.nac.sessions = map[string]nacSession{}
	restarted.loadNACSessions(time.Now())
	s, ok := restarted.nac.sessions["aa:00:00:00:00:01"]
	if !ok || s.Request.Cert.Serial != "0fc5e7d3" || s.Decision.Role != "Corporate" {
		t.Fatalf("the session did not come back: %+v", restarted.nac.sessions)
	}
	if len(restarted.nac.sessions) != 1 {
		t.Errorf("sessions after the restart: %d, want 1 (no stale one, no partner's)", len(restarted.nac.sessions))
	}
	// No storage, no file, no failure.
	none := &Engine{}
	none.nac.sessions = map[string]nacSession{}
	none.loadNACSessions(time.Now())
	none.saveNACSessions(new(string), true)
}
