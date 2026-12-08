/*
 * Copyright (c) 2026 Noah Zeumer
 *
 * Project: Testudo
 * Created: 2026-12-06
 * Updated: 2026-12-06
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 *
 * Branding terms apply - see TRADEMARKS.md at the repository root.
 *
 * SPDX-License-Identifier: Apache-2.0
 */


package web

import (
	"bufio"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/dateo/testudo/internal/anomaly"
	"github.com/dateo/testudo/internal/model"
	"github.com/dateo/testudo/internal/overview"
	"github.com/dateo/testudo/internal/pam"
	"github.com/dateo/testudo/internal/storage"
)

// setRole gives alice's role these permissions; tokens made after it
// carry them.
func setRole(t *testing.T, s *Server, perms ...string) {
	t.Helper()
	obj, _ := s.modelState().Get(model.KindRole, roleID(t, s, "readers"))
	role := *obj.(*model.Role)
	role.Permissions = perms
	if _, err := s.Engine.ConfigStore().Update(context.Background(), "test", &role, role.Version); err != nil {
		t.Fatal(err)
	}
}

// TestMobileOverviewNeedToKnow is #108's "done when": a user with
// firewall:read only sees no VPN or access overviews, in the list or by
// asking, from a phone as from the console.
func TestMobileOverviewNeedToKnow(t *testing.T) {
	s, _ := mobileServer(t)
	setRole(t, s, "firewall:read")
	_, tok := pairedPhone(t, s, "alice-phone")

	areas := func(r *http.Request) map[string]bool {
		t.Helper()
		var list []overview.Def
		if c := do(t, s, r, &list); c != 200 {
			t.Fatalf("overview list: %d", c)
		}
		out := map[string]bool{}
		for _, d := range list {
			out[d.Area] = true
		}
		return out
	}
	for name, r := range map[string]*http.Request{
		"phone":   bearer("GET", "/api/v1/overviews", tok),
		"console": aliceSession(t, s, "GET", "/api/v1/overviews", nil),
	} {
		got := areas(r)
		if !got["firewall"] || !got["home"] {
			t.Errorf("%s: firewall or home missing: %v", name, got)
		}
		for _, hidden := range []string{"vpn", "access", "guest", "nac", "users", "interfaces"} {
			if got[hidden] {
				t.Errorf("%s: lists %s to a firewall reader", name, hidden)
			}
		}
	}
	for _, area := range []string{"vpn", "access"} {
		if c := do(t, s, bearer("GET", "/api/v1/overviews/"+area, tok), nil); c != 403 {
			t.Errorf("phone opens %s: %d", area, c)
		}
	}
	if c := do(t, s, bearer("GET", "/api/v1/overviews/firewall", tok), nil); c == 401 || c == 403 {
		t.Errorf("phone opens firewall: %d", c)
	}
}

// TestMobileStatusAndAlerts: the status counts the alerts the caller may
// see and names their grants in force and counts the waiting ones; the anomaly
// routes answer only the anomalies of areas the caller may view.
func TestMobileStatusAndAlerts(t *testing.T) {
	s, _ := mobileServer(t)
	now := time.Now()
	d, err := anomaly.Open(nil, t.TempDir(), func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	d.Alerts([]anomaly.Alert{
		{At: now.Add(-2 * time.Minute), Severity: "ERROR", Message: "uplink wan0 down"},
		{At: now.Add(-1 * time.Minute), Severity: "WARN", Message: "disk 91% full"},
	})
	s.testAnomalies = d

	db, err := storage.Open(t.TempDir() + "/pam.db")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	f := accessFakes{res: storage.PAMResource{ID: "db1", Name: "prod-db", Kind: "host", CIDR: "10.0.0.5/32", Proto: "tcp"}}
	s.testPAM = pam.New(db, f, f, f, nil, pam.Options{Device: "wg0"})
	ctx := context.Background()
	ends := now.Add(time.Hour).UTC().Truncate(time.Second)
	for _, g := range []storage.PAMGrant{
		{ID: "g1", User: "alice", ResourceID: "db1", State: pam.StateActive, RequestedAt: now.Add(-20 * time.Minute), EndsAt: now.Add(30 * time.Minute), TTL: 3600},
		{ID: "g2", User: "alice", ResourceID: "db1", State: pam.StateActive, RequestedAt: now.Add(-5 * time.Minute), EndsAt: ends, TTL: 3600},
		{ID: "g3", User: "bob", ResourceID: "db1", State: pam.StatePending, RequestedAt: now.Add(-time.Minute), TTL: 600},
		// Waits for another grant (ADR 0045): no end yet.
		{ID: "g4", User: "alice", ResourceID: "db1", State: pam.StateActive, RequestedAt: now.Add(-time.Minute), TTL: 3600},
	} {
		if err := db.UpsertPAMGrant(ctx, g); err != nil {
			t.Fatal(err)
		}
	}

	// access:read: no alert area, no approvals.
	_, tok := pairedPhone(t, s, "alice-phone")
	var st mobileStatus
	if c := do(t, s, bearer("GET", "/api/v1/me/status", tok), &st); c != 200 {
		t.Fatalf("status: %d", c)
	}
	if st.Alerts != (statusAlerts{}) || st.Approvals != nil {
		t.Fatalf("an access reader's status shows alerts or approvals: %+v", st)
	}
	var list []anomaly.Anomaly
	if c := do(t, s, bearer("GET", "/api/v1/anomalies", tok), &list); c != 200 || len(list) != 0 {
		t.Fatalf("an access reader's anomalies: %d %d", c, len(list))
	}
	id := d.List("")[0].ID
	if c := do(t, s, bearer("GET", "/api/v1/anomalies/"+id, tok), nil); c != 404 {
		t.Fatalf("an access reader opens an anomaly: %d", c)
	}

	// Both grants with an end are in force (ADR 0045), the one that ends
	// first first; the one without an end waits.
	if len(st.GrantsInForce) != 2 || st.GrantsInForce[0].ID != "g1" || st.GrantsInForce[1].ID != "g2" || !st.GrantsInForce[1].EndsAt.Equal(ends) ||
		st.GrantInForce == nil || st.GrantInForce.ID != "g1" || st.GrantInForce.Resource != "prod-db" || st.Waiting != 1 {
		t.Fatalf("grants in the status: %+v", st)
	}

	// system:read sees the node's alerts; an approver their requests.
	setRole(t, s, "system:read", "access:write")
	_, tok = pairedPhone(t, s, "alice-phone2")
	if c := do(t, s, bearer("GET", "/api/v1/me/status", tok), &st); c != 200 {
		t.Fatalf("status: %d", c)
	}
	if st.Alerts.Open != 2 || st.Alerts.Worst != "error" || st.Approvals == nil || *st.Approvals != 1 {
		t.Fatalf("status of a system reader and approver: %+v", st)
	}
	if c := do(t, s, bearer("GET", "/api/v1/anomalies", tok), &list); c != 200 || len(list) != 2 {
		t.Fatalf("a system reader's anomalies: %d %d", c, len(list))
	}
}

// TestMobileStream: the stream says the status first, then each new alert
// the caller may see and the status that follows.
func TestMobileStream(t *testing.T) {
	s, _ := mobileServer(t)
	now := time.Now()
	d, _ := anomaly.Open(nil, t.TempDir(), func() time.Time { return now })
	s.testAnomalies = d
	setRole(t, s, "system:read")
	_, tok := pairedPhone(t, s, "alice-phone")
	old := mobileStreamCheck
	mobileStreamCheck = 50 * time.Millisecond
	t.Cleanup(func() { mobileStreamCheck = old })

	srv := httptest.NewServer(s.mux)
	t.Cleanup(srv.Close)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, "GET", srv.URL+"/api/v1/me/stream", nil)
	req.Header.Set("Authorization", "Bearer "+tok)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != 200 || !strings.HasPrefix(res.Header.Get("Content-Type"), "text/event-stream") {
		t.Fatalf("stream: %d %s", res.StatusCode, res.Header.Get("Content-Type"))
	}
	r := bufio.NewReader(res.Body)
	next := func() (string, string) {
		t.Helper()
		var ev, data string
		for {
			line, err := r.ReadString('\n')
			if err != nil {
				t.Fatalf("reading the stream: %v", err)
			}
			line = strings.TrimRight(line, "\n")
			switch {
			case strings.HasPrefix(line, "event: "):
				ev = strings.TrimPrefix(line, "event: ")
			case strings.HasPrefix(line, "data: "):
				data = strings.TrimPrefix(line, "data: ")
			case line == "" && ev != "":
				return ev, data
			}
		}
	}
	ev, data := next()
	var st mobileStatus
	if ev != "status" || json.Unmarshal([]byte(data), &st) != nil || st.Alerts.Open != 0 {
		t.Fatalf("first event: %s %s", ev, data)
	}
	d.Alerts([]anomaly.Alert{{At: now, Severity: "CRITICAL", Message: "power supply 2 failed"}})
	ev, data = next()
	var a anomaly.Anomaly
	if ev != "alert" || json.Unmarshal([]byte(data), &a) != nil || a.Severity != "critical" {
		t.Fatalf("alert event: %s %s", ev, data)
	}
	ev, data = next()
	if ev != "status" || json.Unmarshal([]byte(data), &st) != nil || st.Alerts.Open != 1 || st.Alerts.Worst != "critical" {
		t.Fatalf("status after the alert: %s %s", ev, data)
	}
}
