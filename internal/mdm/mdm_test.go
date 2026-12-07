package mdm

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/dateo/testudo/internal/model"
)

// fakeMDM is a token endpoint and a device endpoint. It hands out
// numbered tokens and refuses all but the newest, so a test can make a
// token go stale.
type fakeMDM struct {
	tokens, lookups atomic.Int32
	query           atomic.Value // the last device query
	reply           string
}

func (f *fakeMDM) server(t *testing.T, tokenPath, devicePath string) *httptest.Server {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case tokenPath:
			if r.FormValue("grant_type") != "client_credentials" || r.FormValue("client_id") != "cid" || r.FormValue("client_secret") != "s3cret" {
				w.WriteHeader(401)
				fmt.Fprint(w, `{"error":"invalid_client","error_description":"bad secret"}`)
				return
			}
			n := f.tokens.Add(1)
			fmt.Fprintf(w, `{"access_token":"tok%d","expires_in":3600,"token_type":"Bearer"}`, n)
		case devicePath:
			if r.Header.Get("Authorization") != fmt.Sprintf("Bearer tok%d", f.tokens.Load()) {
				w.WriteHeader(401)
				return
			}
			f.lookups.Add(1)
			f.query.Store(r.URL.RawQuery)
			fmt.Fprint(w, f.reply)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestIntune(t *testing.T) {
	f := &fakeMDM{reply: `{"value":[
		{"id":"old","userPrincipalName":"alice@example.com","operatingSystem":"iOS","osVersion":"17.0","complianceState":"noncompliant","lastSyncDateTime":"2026-11-01T10:00:00Z","managementAgent":"mdm"},
		{"id":"d-1","userPrincipalName":"Alice@Example.com","emailAddress":"alice@example.com","operatingSystem":"iOS","osVersion":"18.1","isEncrypted":true,
		 "complianceState":"compliant","jailBroken":"notJailbroken","managementAgent":"mdm","lastSyncDateTime":"2026-12-07T11:55:00Z"}]}`}
	srv := f.server(t, "/tenant-1/oauth2/v2.0/token", "/v1.0/deviceManagement/managedDevices")
	c := &Intune{Tenant: "tenant-1", ClientID: "cid", Secret: "s3cret", HTTP: srv.Client(), LoginURL: srv.URL, GraphURL: srv.URL}
	r, err := c.Lookup(context.Background(), "F2LXK0ABHG7F")
	if err != nil {
		t.Fatal(err)
	}
	want := Record{ID: "d-1", User: "Alice@Example.com", Email: "alice@example.com", OS: "ios", OSVersion: "18.1", Managed: true, Encrypted: true, Compliant: true,
		LastContact: time.Date(2026, 12, 7, 11, 55, 0, 0, time.UTC)}
	if r == nil || r.ID != want.ID || r.User != want.User || r.OS != want.OS || r.OSVersion != want.OSVersion || !r.Managed || !r.Encrypted || !r.Compliant || r.Jailbroken || r.Passcode != nil || !r.LastContact.Equal(want.LastContact) {
		t.Fatalf("record: %+v", r)
	}
	if q := f.query.Load().(string); q != "%24filter=serialNumber+eq+%27F2LXK0ABHG7F%27&%24select="+urlEscape(intuneSelect) {
		t.Errorf("query: %s", q)
	}
	// The token is kept, and fetched again once the MDM refuses it.
	if _, err := c.Lookup(context.Background(), "F2LXK0ABHG7F"); err != nil || f.tokens.Load() != 1 {
		t.Errorf("second lookup: %v, %d tokens", err, f.tokens.Load())
	}
	f.tokens.Add(1) // the MDM moved on: tok1 is refused now
	if _, err := c.Lookup(context.Background(), "F2LXK0ABHG7F"); err != nil || f.tokens.Load() != 3 {
		t.Errorf("after a refused token: %v, %d tokens", err, f.tokens.Load())
	}
	// No such device; a serial that would leave the filter; a bad secret.
	f.reply = `{"value":[]}`
	if r, err := c.Lookup(context.Background(), "NOSUCHDEVICE1"); r != nil || err != nil {
		t.Errorf("unknown device: %+v %v", r, err)
	}
	if _, err := c.Lookup(context.Background(), "X' or 1 eq 1 or '"); !errors.Is(err, ErrSerial) {
		t.Errorf("an injected serial: %v", err)
	}
	bad := &Intune{Tenant: "tenant-1", ClientID: "cid", Secret: "wrong", HTTP: srv.Client(), LoginURL: srv.URL, GraphURL: srv.URL}
	if _, err := bad.Lookup(context.Background(), "F2LXK0ABHG7F"); err == nil || err.Error() != "token: HTTP 401: invalid_client bad secret" {
		t.Errorf("a bad secret: %v", err)
	}
}

func TestJamf(t *testing.T) {
	f := &fakeMDM{reply: `{"totalCount":1,"results":[{"mobileDeviceId":"42","deviceType":"iOS",
		"general":{"osVersion":"18.1","managed":true,"lastInventoryUpdateDate":"2026-12-07T11:50:00.123Z"},
		"userAndLocation":{"username":"alice","emailAddress":"alice@example.com"},
		"security":{"dataProtected":true,"passcodePresent":true,"jailbreakStatus":"Not Jailbroken"},
		"groups":[{"groupName":"All iPhones"},{"groupName":"Compliant iPhones"}]}]}`}
	srv := f.server(t, "/api/v1/oauth/token", "/api/v2/mobile-devices/detail")
	conn := &model.MDMConnection{Type: "jamf", URL: srv.URL + "/", ClientID: "cid", ComplianceGroup: "compliant iphones"}
	cl, err := New(conn, "s3cret", srv.Client())
	if err != nil {
		t.Fatal(err)
	}
	r, err := cl.Lookup(context.Background(), "F2LXK0ABHG7F")
	if err != nil {
		t.Fatal(err)
	}
	if r == nil || r.ID != "42" || r.User != "alice" || r.OS != "ios" || r.OSVersion != "18.1" || !r.Managed || !r.Encrypted || r.Passcode == nil || !*r.Passcode || !r.Compliant || r.Jailbroken ||
		!r.LastContact.Equal(time.Date(2026, 12, 7, 11, 50, 0, 123e6, time.UTC)) {
		t.Fatalf("record: %+v", r)
	}
	if q := f.query.Load().(string); q != "exception-handling=LENIENT&filter=serialNumber%3D%3D%22F2LXK0ABHG7F%22&section=GENERAL&section=USER_AND_LOCATION&section=SECURITY&section=GROUPS" {
		t.Errorf("query: %s", q)
	}
	p := r.Posture("dev-1")
	if !p.FromMDM || !p.ScreenLock || !p.DiskEncrypted || !p.Compliant || p.Device != "dev-1" || !p.ReportedAt.Equal(r.LastContact) {
		t.Errorf("posture: %+v", p)
	}
	// Without the group, nobody is compliant; a jailbreak is read in
	// either spelling.
	conn.ComplianceGroup = ""
	f.reply = `{"results":[{"mobileDeviceId":"42","general":{"managed":true},"security":{"jailBreakDetected":true},"groups":[{"groupName":"Compliant iPhones"}]}]}`
	cl, _ = New(conn, "s3cret", srv.Client())
	if r, err := cl.Lookup(context.Background(), "F2LXK0ABHG7F"); err != nil || r.Compliant || !r.Jailbroken {
		t.Errorf("no group, jailbroken: %+v %v", r, err)
	}
}

func TestJailbroken(t *testing.T) {
	for s, want := range map[string]bool{"Jailbroken": true, "jailbroken": true, "notJailbroken": false, "Not Jailbroken": false, "unknown": false, "": false} {
		if jailbroken(s) != want {
			t.Errorf("%q: %v", s, !want)
		}
	}
}

func urlEscape(s string) string {
	out := ""
	for _, r := range s {
		if r == ',' {
			out += "%2C"
		} else {
			out += string(r)
		}
	}
	return out
}
