package web

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/dateo/testudo/internal/confstore"
	"github.com/dateo/testudo/internal/model"
	"github.com/dateo/testudo/internal/pam"
	"github.com/dateo/testudo/internal/push"
)

// Live Activities (ADR 0042, M4). The app shows the grant in force on the
// lock screen and in the Dynamic Island, and gives the node the activity's
// own push token. The node pushes when the grant's state changes: it comes
// into force, waits behind another grant, or ends. The push carries the
// state and the end time only; the resource's name stays on the phone.
// Like the device's push token, the activity's lives in the secret store.

const mobileActivityEntry = "mobile-activity-" // + device ID

// mobileActivityDoc is what the secret store keeps for a phone's activity.
type mobileActivityDoc struct {
	Token       string    `json:"push_token"`
	Environment string    `json:"environment"`
	GrantID     string    `json:"grant_id"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// handleMyActivityPut registers the calling phone's Live Activity for a
// grant of its user.
func (s *Server) handleMyActivityPut(w http.ResponseWriter, r *http.Request) {
	rec, _ := r.Context().Value(sessionCtxKey).(*sessionRecord)
	var in struct {
		Token       string `json:"push_token"`
		Environment string `json:"environment"`
		GrantID     string `json:"grant_id"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&in); err != nil {
		writeProblem(w, http.StatusBadRequest, err.Error())
		return
	}
	in.Token = strings.ToLower(strings.TrimSpace(in.Token))
	if !validAPNsToken(in.Token) {
		writeProblem(w, http.StatusBadRequest, "push_token must be the activity's push token in hex")
		return
	}
	if in.Environment != "sandbox" && in.Environment != "production" {
		writeProblem(w, http.StatusBadRequest, "environment must be sandbox or production")
		return
	}
	if !s.pushAvailable() {
		writeProblem(w, http.StatusConflict, "push is off on this node; the activity counts down on its own and the app ends it")
		return
	}
	m, ok := s.pamManagerV1(w)
	if !ok {
		return
	}
	ov, err := m.Overview(r.Context())
	if err != nil {
		writeProblem(w, http.StatusServiceUnavailable, "the access log cannot be read")
		return
	}
	subj := s.subjectFrom(r)
	mine := false
	for _, g := range ov.Grants {
		if g.ID == in.GrantID && g.User == subj.Name {
			mine = true
			break
		}
	}
	if !mine {
		writeProblem(w, http.StatusNotFound, "no such grant of yours")
		return
	}
	b, _ := json.Marshal(mobileActivityDoc{Token: in.Token, Environment: in.Environment, GrantID: in.GrantID, UpdatedAt: time.Now().UTC()})
	if err := s.Engine.LocalSecrets().Put(mobileActivityEntry+rec.device, b); err != nil {
		writeProblem(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	s.push.forgetActivity(rec.device)
	w.WriteHeader(http.StatusNoContent)
}

// handleMyActivityDelete drops the calling phone's activity registration.
func (s *Server) handleMyActivityDelete(w http.ResponseWriter, r *http.Request) {
	rec, _ := r.Context().Value(sessionCtxKey).(*sessionRecord)
	s.forgetActivity(rec.device)
	w.WriteHeader(http.StatusNoContent)
}

// forgetActivity drops a phone's activity registration, if it had one.
func (s *Server) forgetActivity(device string) {
	if sec := s.Engine.LocalSecrets(); sec != nil && sec.Has(mobileActivityEntry+device) {
		if err := sec.Delete(mobileActivityEntry + device); err != nil {
			log.Printf("mobile: dropping the activity registration of %s: %v", device, err)
		}
	}
	s.push.forgetActivity(device)
}

// activityOf is what the activity of grant id shows now: ended when the
// grant is gone, over or never came into force.
func activityOf(m *pam.Manager, subj pam.Subject, ov pam.Overview, gc grantContext, id string) push.Activity {
	for _, g := range ov.Grants {
		if g.ID != id || g.User != subj.Name {
			continue
		}
		v := viewGrant(m, subj, g, gc)
		var ends time.Time
		if v.EndsAt != nil {
			ends = *v.EndsAt
		}
		switch {
		case g.State == pam.StateActive && v.Waiting:
			return push.Activity{State: "waiting"}
		case g.State == pam.StateActive:
			return push.Activity{State: "active", EndsAt: ends}
		case g.State == pam.StatePending:
			return push.Activity{State: "waiting"}
		}
		return push.Activity{State: "ended", EndsAt: ends, End: true}
	}
	return push.Activity{State: "ended", End: true}
}

// activitySender is the part of push.Sender the activity round needs.
type activitySender interface {
	SendActivity(ctx context.Context, d push.Device, a push.Activity) push.Result
}

// activityRound pushes to every registered activity whose grant changed
// since the last push; an ended one is pushed once and then forgotten.
func (s *Server) activityRound(ctx context.Context, snd pushSender, m *pam.Manager, ov pam.Overview, st *confstore.State) {
	as, ok := snd.(activitySender)
	sec := s.Engine.LocalSecrets()
	if !ok || sec == nil {
		return
	}
	gc := grantContextOf(m, ov)
	for _, obj := range st.List(model.KindMobileDevice) {
		dev := obj.(*model.MobileDevice)
		raw, err := sec.Get(mobileActivityEntry + dev.ID)
		if err != nil {
			continue
		}
		var reg mobileActivityDoc
		if json.Unmarshal(raw, &reg) != nil {
			continue
		}
		subj, _, ok := s.deviceSubject(dev)
		if !ok {
			s.forgetActivity(dev.ID)
			continue
		}
		a := activityOf(m, subj, ov, gc, reg.GrantID)
		key := a.State + "|" + a.EndsAt.UTC().Format(time.RFC3339)
		if s.push.activitySent(dev.ID) == key {
			continue
		}
		res := as.SendActivity(ctx, push.Device{Token: reg.Token, Environment: reg.Environment}, a)
		switch {
		case res.OK && a.End, res.Gone:
			s.forgetActivity(dev.ID)
		case res.OK:
			s.push.setActivitySent(dev.ID, key)
		default:
			log.Printf("push: activity of %s failed: %d %s", dev.ID, res.Status, res.Reason)
		}
	}
}

func (p *pushState) activitySent(device string) string {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.activity[device]
}

func (p *pushState) setActivitySent(device, key string) {
	p.mu.Lock()
	if p.activity == nil {
		p.activity = map[string]string{}
	}
	p.activity[device] = key
	p.mu.Unlock()
}

func (p *pushState) forgetActivity(device string) {
	p.mu.Lock()
	delete(p.activity, device)
	p.mu.Unlock()
}
