package web

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/dateo/testudo/internal/config"
	"github.com/dateo/testudo/internal/events"
	"github.com/dateo/testudo/internal/identity"
	"github.com/dateo/testudo/internal/model"
	"github.com/dateo/testudo/internal/push"
)

func TestAlertLogKeeps(t *testing.T) {
	var l alertLog
	now := time.Now()
	for _, c := range []struct {
		sev         events.Severity
		source, msg string
		at          time.Time
		want        bool
	}{
		{events.SevInfo, "firewall", "just so", now, false},
		{events.SevWarn, "pam", "access: alice denied g1", now, false},
		{events.SevWarn, "", "access: bob requested g2", now, false}, // from the timeline, no source
		{events.SevWarn, "uplink", "packet loss 12%", now, true},
		{events.SevWarn, "uplink", "packet loss 12%", now.Add(time.Minute), false}, // a repeat
		{events.SevError, "uplink", "packet loss 12%", now.Add(time.Minute), true}, // worse
		{events.SevWarn, "uplink", "packet loss 12%", now.Add(15 * time.Minute), true},
		{events.SevCritical, "ipsec", "tunnel hq down", now, true},
	} {
		if got := l.add(c.at, c.sev, c.source, c.msg); got != c.want {
			t.Errorf("%s %s %q: kept %v, want %v", c.sev, c.source, c.msg, got, c.want)
		}
	}
}

// TestAlertNotices: alerts go to those who may view their area, with or
// without the access manager; a push follows.
func TestAlertNotices(t *testing.T) {
	s, _ := mobileServer(t)
	_, tok := pairedPhone(t, s, "alice-phone")
	now := time.Now()
	s.alerts.add(now.Add(-2*time.Minute), events.SevWarn, "uplink", "packet loss 12% on wan0")
	s.alerts.add(now.Add(-time.Minute), events.SevCritical, "ipsec", "tunnel hq down")
	s.alerts.add(now.Add(-8*24*time.Hour), events.SevError, "firewall", "too old")

	kinds := func(ns []notice) string {
		var k []string
		for _, n := range ns {
			k = append(k, n.Title+":"+n.Body)
		}
		return strings.Join(k, " | ")
	}
	if got := kinds(s.alertNotices(identity.Principal{Name: "x", Permissions: []string{"interfaces:read"}}, now)); got != "Warning:packet loss 12% on wan0" {
		t.Fatalf("interfaces reader: %s", got)
	}
	if got := s.alertNotices(identity.Principal{Name: "x", Permissions: []string{"access:read"}}, now); len(got) != 0 {
		t.Fatalf("access reader: %s", kinds(got))
	}
	if got := kinds(s.alertNotices(identity.Principal{Name: "x", Permissions: []string{"*:read"}}, now)); !strings.Contains(got, "Critical:tunnel hq down") || strings.Contains(got, "too old") {
		t.Fatalf("reader of everything: %s", got)
	}

	// The route answers without the access manager: alice reads access only.
	var list []notice
	if c := do(t, s, bearer("GET", "/api/v1/me/notices", tok), &list); c != 200 || len(list) != 0 {
		t.Fatalf("alice's notices: %d %+v", c, list)
	}
	obj, _ := s.modelState().Get(model.KindRole, roleID(t, s, "readers"))
	role := obj.(*model.Role)
	role.Permissions = []string{"access:read", "interfaces:read"}
	if _, err := s.Engine.ConfigStore().Update(context.Background(), "test", role, role.Version); err != nil {
		t.Fatal(err)
	}
	ph, tok := pairedPhone(t, s, "alice-phone-2")
	if c := do(t, s, bearer("GET", "/api/v1/me/notices", tok), &list); c != 200 || len(list) != 1 || list[0].Kind != "alert" || list[0].Title != "Warning" {
		t.Fatalf("alice's notices with interfaces: %d %+v", c, list)
	}

	// A new alert is pushed to her registered phone.
	snd := &fakeSender{gone: map[string]bool{}}
	s.push.config = func() (push.Config, bool, error) { return push.Config{KeyID: "K", TeamID: "T"}, true, nil }
	s.push.newSender = func(push.Config) (pushSender, error) { return snd, nil }
	_ = s.Engine.Settings().Update(func(th *config.Thresholds) { th.MobilePushEnabled = true })
	if c := do(t, s, bearerJSON("PUT", "/api/v1/me/devices/current/push", tok, map[string]any{"apns_token": strings.Repeat("cd", 32), "environment": "sandbox"}), nil); c != 204 {
		t.Fatalf("register: %d", c)
	}
	s.pushRound(context.Background(), time.Now()) // takes note
	s.alerts.add(time.Now(), events.SevError, "uplink", "wan0 down")
	s.pushRound(context.Background(), time.Now())
	if got := snd.take(); len(got) != 1 || !strings.Contains(got[0], "-a") {
		t.Fatalf("pushes for the alert to %s: %v", ph.id, got)
	}
}
