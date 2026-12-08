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
	"context"
	"encoding/json"
	"net/http"
	"sort"
	"time"

	"github.com/dateo/testudo/internal/anomaly"
	"github.com/dateo/testudo/internal/events"
	"github.com/dateo/testudo/internal/identity"
	"github.com/dateo/testudo/internal/pam"
)

// The app's overview (ADR 0042, M4): what is open for the caller in one
// call, and a stream that says when it changes, with the same
// need-to-know as the console.

// anomalyAreas are the areas an anomaly belongs to: grouped alerts
// ("logs") are the console's alert list; a deviation's area as the
// overviews name it.
func anomalyAreas(a anomaly.Anomaly) []string {
	switch a.Area {
	case "", "logs":
		return alertDefaultAreas
	}
	if areas, ok := overviewAreas[a.Area]; ok {
		return areas
	}
	return []string{a.Area}
}

// visibleAnomalies are the anomalies in state (as the detector takes it)
// whose area the principal may view here.
func (s *Server) visibleAnomalies(p identity.Principal, state string) []anomaly.Anomaly {
	out := []anomaly.Anomaly{}
	d := s.anomalyDetector()
	if d == nil {
		return out
	}
	allowed := map[string]bool{}
	for _, a := range d.List(state) {
		areas := anomalyAreas(a)
		key := a.Area
		ok, seen := allowed[key]
		if !seen {
			ok = s.mayHere(p, "view", areas...)
			allowed[key] = ok
		}
		if ok {
			out = append(out, a)
		}
	}
	return out
}

// anomalyDetector is the engine's detector (or the tests' stand-in).
func (s *Server) anomalyDetector() *anomaly.Detector {
	if s.testAnomalies != nil {
		return s.testAnomalies
	}
	return s.Engine.Anomalies()
}

// mayViewAnomaly: the principal may see this anomaly.
func (s *Server) mayViewAnomaly(p identity.Principal, a anomaly.Anomaly) bool {
	return s.mayHere(p, "view", anomalyAreas(a)...)
}

type statusAlerts struct {
	Open int `json:"open"`
	Seen int `json:"seen"`
	// Worst is the severity of the worst open or seen alert: warn, error
	// or critical; empty without one.
	Worst string `json:"worst,omitempty"`
}

type statusGrant struct {
	ID       string    `json:"id"`
	Resource string    `json:"resource"`
	EndsAt   time.Time `json:"ends_at,omitzero"`
}

// mobileStatus is what the app's overview and widget show.
type mobileStatus struct {
	Alerts statusAlerts `json:"alerts"`
	// GrantsInForce are the caller's grants in force, the one that ends
	// first first (they combine, ADR 0045); GrantInForce is that one, for
	// apps that show one. Waiting counts the active ones that wait for
	// another under a policy's one at a time.
	GrantInForce  *statusGrant  `json:"grant_in_force,omitempty"`
	GrantsInForce []statusGrant `json:"grants_in_force"`
	Waiting       int           `json:"waiting_grants"`
	// Approvals counts the requests waiting for the caller; only for
	// approvers.
	Approvals *int `json:"approvals_waiting,omitempty"`
}

var severityRank = map[string]int{"warn": 1, "error": 2, "critical": 3}

func (s *Server) statusFor(ctx context.Context, rec *sessionRecord, subj pam.Subject) mobileStatus {
	st := mobileStatus{GrantsInForce: []statusGrant{}}
	for _, a := range s.visibleAnomalies(rec.principal, "") {
		switch a.State {
		case "open":
			st.Alerts.Open++
		case "seen":
			st.Alerts.Seen++
		default:
			continue
		}
		if severityRank[a.Severity] > severityRank[st.Alerts.Worst] {
			st.Alerts.Worst = a.Severity
		}
	}
	m := s.accessManager()
	if m == nil {
		return st
	}
	if ov, err := m.Overview(ctx); err == nil {
		names := map[string]string{}
		for _, r := range ov.Resources {
			names[r.ID] = r.Name
		}
		waiting := m.Waiting(ov.Grants)
		for _, g := range ov.Grants {
			if g.User != subj.Name || g.State != pam.StateActive {
				continue
			}
			if _, w := waiting[g.ID]; w || g.EndsAt.IsZero() {
				st.Waiting++
				continue
			}
			name := names[g.ResourceID]
			if name == "" {
				name = g.ResourceID
			}
			st.GrantsInForce = append(st.GrantsInForce, statusGrant{ID: g.ID, Resource: name, EndsAt: g.EndsAt.UTC()})
		}
		sort.SliceStable(st.GrantsInForce, func(i, j int) bool { return st.GrantsInForce[i].EndsAt.Before(st.GrantsInForce[j].EndsAt) })
		if len(st.GrantsInForce) > 0 {
			first := st.GrantsInForce[0]
			st.GrantInForce = &first
		}
	}
	if rec.role.CanApprove() {
		n := 0
		if pending, err := m.Pending(ctx, subj); err == nil {
			n = len(pending)
		}
		st.Approvals = &n
	}
	return st
}

// handleMyStatus is the caller's status: open alerts they may see, their
// grant in force and the waiting ones, and requests for an approver.
func (s *Server) handleMyStatus(w http.ResponseWriter, r *http.Request) {
	rec, _ := r.Context().Value(sessionCtxKey).(*sessionRecord)
	writeJSONResp(w, s.statusFor(r.Context(), rec, s.subjectFrom(r)))
}

// mobileStreamCheck is how often the stream looks at the status again
// (grants change without an event the stream hears).
var mobileStreamCheck = 15 * time.Second

// handleMyStream streams what the app shows while it is open: a "status"
// event first and whenever the status changes, an "alert" event for each
// new alert the caller may see, and an "end" event when the session or
// device token ends (the app then reconnects with a new token).
func (s *Server) handleMyStream(w http.ResponseWriter, r *http.Request) {
	rec, _ := r.Context().Value(sessionCtxKey).(*sessionRecord)
	subj := s.subjectFrom(r)
	rc := http.NewResponseController(w)
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)
	write := func(event string, v any) bool {
		b, _ := json.Marshal(v)
		if _, err := w.Write(sseMessage(event, b)); err != nil {
			return false
		}
		return rc.Flush() == nil
	}

	var sub *events.Subscription
	if bus := s.Engine.Bus(); bus != nil {
		sub = bus.SubscribeKinds(events.KindAnomaly)
		defer sub.Close()
	}
	known := map[string]bool{}
	for _, a := range s.visibleAnomalies(rec.principal, "all") {
		known[a.ID] = true
	}
	last := s.statusFor(r.Context(), rec, subj)
	if !write("status", last) {
		return
	}
	// refresh sends the status if it changed, and the new alerts.
	refresh := func() bool {
		for _, a := range s.visibleAnomalies(rec.principal, "") {
			if !known[a.ID] {
				known[a.ID] = true
				if !write("alert", a) {
					return false
				}
			}
		}
		now := s.statusFor(r.Context(), rec, subj)
		if statusKey(now) != statusKey(last) {
			last = now
			return write("status", now)
		}
		return true
	}
	var anomalies <-chan events.Event
	if sub != nil {
		anomalies = sub.C()
	}
	keep := time.NewTicker(liveKeepAlive)
	defer keep.Stop()
	check := time.NewTicker(liveSessionCheck)
	defer check.Stop()
	again := time.NewTicker(mobileStreamCheck)
	defer again.Stop()
	for {
		select {
		case <-r.Context().Done():
			return
		case <-s.stopping:
			return
		case _, ok := <-anomalies:
			if !ok {
				anomalies = nil
				continue
			}
			// The detector files the alert as it publishes it.
			if !refresh() {
				return
			}
		case <-again.C:
			if !refresh() {
				return
			}
		case <-keep.C:
			if _, err := w.Write([]byte(": keep-alive\n\n")); err != nil || rc.Flush() != nil {
				return
			}
		case <-check.C:
			if s.fullSession(r) == nil {
				write("end", map[string]string{"reason": "session ended"})
				return
			}
		}
	}
}

func statusKey(st mobileStatus) string {
	b, _ := json.Marshal(st)
	return string(b)
}
