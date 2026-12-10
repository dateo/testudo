package web

import (
	"context"
	"fmt"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/dateo/testudo/internal/identity"
	"github.com/dateo/testudo/internal/pam"
	"github.com/dateo/testudo/internal/storage"
)

// Notices (ADR 0042, M2): what is new for the caller, as the app and its
// notification service extension show it. A push says only "something
// new"; the phone fetches this with its own token. Notices are made from
// the access log and the grants on each call, for the caller only:
//
//   - request: a pending request of someone else, for an approver;
//   - granted, denied, waiting, resumed, ended: the caller's own grants;
//   - ending: the caller's grant in force ends within ten minutes;
//   - alert: WARN and worse alerts of the node, for those who may view
//     their area (alertnotices.go).

const (
	noticeEndingSoon = 10 * time.Minute
	noticeWindow     = 7 * 24 * time.Hour
	noticeMax        = 50
)

// notice is one thing new for the caller. ID orders notices: it starts
// with the time in Unix milliseconds.
type notice struct {
	ID      string    `json:"id"`
	Kind    string    `json:"kind"`
	Title   string    `json:"title"`
	Body    string    `json:"body"`
	GrantID string    `json:"grant_id,omitempty"`
	At      time.Time `json:"at"`
}

func noticeID(at time.Time, key string) string {
	return fmt.Sprintf("%013d-%s", at.UnixMilli(), key)
}

// shortDuration is "45 min", "2 h", "1 h 30 min".
func shortDuration(d time.Duration) string {
	m := int(d.Round(time.Minute).Minutes())
	switch {
	case m < 1:
		return "less than a minute"
	case m < 60:
		return fmt.Sprintf("%d min", m)
	case m%60 == 0:
		return fmt.Sprintf("%d h", m/60)
	default:
		return fmt.Sprintf("%d h %d min", m/60, m%60)
	}
}

// buildNotices are the caller's access notices newer than since (a notice
// ID, or empty), newest first.
func buildNotices(a pam.Activity, subj pam.Subject, since string, now time.Time) []notice {
	return finishNotices(accessNotices(a, subj, now), since)
}

// accessNotices are the news of the access manager for the subject.
func accessNotices(a pam.Activity, subj pam.Subject, now time.Time) []notice {
	grants := make(map[string]storage.PAMGrant, len(a.Grants))
	for _, g := range a.Grants {
		grants[g.ID] = g
	}
	name := func(g storage.PAMGrant) string {
		if n := a.Resources[g.ResourceID]; n != "" {
			return n
		}
		return g.ResourceID
	}
	out := []notice{}
	add := func(at time.Time, key, kind, title, body, grantID string) {
		out = append(out, notice{ID: noticeID(at, key), Kind: kind, Title: title, Body: body, GrantID: grantID, At: at.UTC()})
	}
	for _, ev := range a.Events {
		if now.Sub(ev.TS) > noticeWindow {
			continue
		}
		g, ok := grants[ev.GrantID]
		if !ok {
			continue
		}
		key := fmt.Sprintf("e%d-%s", ev.ID, ev.Action)
		mine := g.User == subj.Name
		switch {
		case ev.Action == "requested" && !mine && subj.Role.CanApprove() && g.State == pam.StatePending:
			body := fmt.Sprintf("%s asks for %s for %s", g.User, name(g), shortDuration(time.Duration(g.TTL)*time.Second))
			if j := strings.TrimSpace(g.Justification); j != "" {
				body += ": " + j
			}
			add(ev.TS, key, "request", "New request", body, g.ID)
		case !mine:
		case ev.Action == "activated":
			body := name(g) + " is open for you"
			if !g.EndsAt.IsZero() {
				body += ", for " + shortDuration(g.EndsAt.Sub(ev.TS))
			}
			add(ev.TS, key, "granted", "Access granted", body, g.ID)
		case ev.Action == "denied":
			// Who decided and why (#147).
			body := name(g)
			if by := decider(ev.Actor, g.ApprovedBy, subj.Name); by != "" {
				body += " was denied by " + by
			}
			if r := strings.TrimSpace(g.EndReason); r != "" {
				body += ": " + r
			}
			add(ev.TS, key, "denied", "Request denied", body, g.ID)
		case ev.Action == "waiting":
			// It waits for another grant under a policy's one at a time
			// (ADR 0045); its time starts when it comes into force.
			add(ev.TS, key, "waiting", "Access waiting", fmt.Sprintf("%s waits while another grant is in force; its %s start then", name(g),
				shortDuration(time.Duration(g.TTL)*time.Second)), g.ID)
		case ev.Action == "started":
			add(ev.TS, key, "granted", "Access granted", fmt.Sprintf("%s is open for you now, for %s", name(g), shortDuration(time.Duration(g.TTL)*time.Second)), g.ID)
		case ev.Action == "suspended": // before ADR 0045
			add(ev.TS, key, "waiting", "Access waiting", name(g)+" waits while another grant is in force", g.ID)
		case ev.Action == "paused":
			// The phone fell below the policy's device step, or its time
			// window closed (ADR 0043); the detail says which.
			body := name(g) + " is paused"
			if d := strings.TrimSpace(ev.Detail); d != "" {
				body += ": " + d
			}
			add(ev.TS, key, "paused", "Access paused", body+". It comes back on its own once the policy lets you in again.", g.ID)
		case ev.Action == "resumed":
			add(ev.TS, key, "resumed", "Access back", name(g)+" is in force again", g.ID)
		case ev.Action == pam.StateExpired:
			add(ev.TS, key, "ended", "Access ended", name(g)+" ran out", g.ID)
		case ev.Action == pam.StateRevoked:
			// One's own revoke is news too: the phone learns of an end made
			// in the browser and drops the routes (#145).
			body := fmt.Sprintf("%s was ended by %s", name(g), decider(ev.Actor, "", subj.Name))
			// A revoke without a reason keeps "revoked by <name>": said already.
			if r := strings.TrimSpace(g.EndReason); r != "" && !strings.HasPrefix(r, "revoked by ") {
				body += ": " + r
			}
			add(ev.TS, key, "ended", "Access ended", body, g.ID)
		}
	}
	for _, g := range a.Grants {
		// A grant that waits has no end yet (ADR 0045).
		if g.User != subj.Name || g.State != pam.StateActive || g.EndsAt.IsZero() {
			continue
		}
		if left := g.EndsAt.Sub(now); left > 0 && left <= noticeEndingSoon {
			add(g.EndsAt.Add(-noticeEndingSoon), "ending-"+g.ID, "ending", "Ending soon", fmt.Sprintf("%s ends in %s", name(g), shortDuration(left)), g.ID)
		}
	}
	return out
}

// finishNotices orders notices newest first, keeps those newer than since
// and at most noticeMax.
func finishNotices(out []notice, since string) []notice {
	if out == nil {
		out = []notice{}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].ID > out[j].ID })
	if since != "" {
		n := 0
		for n < len(out) && out[n].ID > since {
			n++
		}
		out = out[:n]
	}
	if len(out) > noticeMax {
		out = out[:noticeMax]
	}
	return out
}

// handleMyNotices: GET /api/v1/me/notices?since=<id>.
func (s *Server) handleMyNotices(w http.ResponseWriter, r *http.Request) {
	since := r.URL.Query().Get("since")
	if since != "" {
		ms, _, ok := strings.Cut(since, "-")
		if _, err := strconv.ParseInt(ms, 10, 64); err != nil || !ok {
			writeProblem(w, http.StatusBadRequest, "since must be a notice id")
			return
		}
	}
	writeJSONResp(w, s.noticesFor(r.Context(), s.subjectFrom(r), principalOf(r), since, time.Now()))
}

// noticesFor are all notices of a caller: access news while the access
// manager runs, and the alerts they may see.
func (s *Server) noticesFor(ctx context.Context, subj pam.Subject, p identity.Principal, since string, now time.Time) []notice {
	var out []notice
	if m := s.accessManager(); m != nil {
		if a, err := m.Activity(ctx, 200); err == nil {
			out = accessNotices(a, subj, now)
		}
	}
	return finishNotices(append(out, s.alertNotices(p, now)...), since)
}

// decider names who decided on a grant for its user: the event's actor,
// else the grant's approved_by, and "you" for the user themselves.
func decider(actor, approvedBy, self string) string {
	by := strings.TrimSpace(actor)
	if by == "" {
		by = strings.TrimSpace(approvedBy)
	}
	if by == self && by != "" {
		return "you"
	}
	return by
}
