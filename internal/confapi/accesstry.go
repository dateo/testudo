package confapi

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/dateo/testudo/internal/model"
	"github.com/dateo/testudo/internal/posture"
)

// accessTry is the workflow editor's Try it (ADR 0043): it runs a
// workflow, saved or not, for one person against the live model and says
// which step passes, is skipped, is left for them or an approver, or
// fails. It changes nothing and makes no grant. A second factor is not
// known in advance, so its step is left (pending) unless mfa says.
type accessTryRequest struct {
	Steps []model.AccessStep `json:"steps"`
	User  string             `json:"user"`
	MFA   *bool              `json:"mfa,omitempty"`
}

type accessTryResult struct {
	User     string           `json:"user"`
	Source   string           `json:"source"`
	Named    bool             `json:"named"`
	Standing bool             `json:"standing"`
	Result   model.Evaluation `json:"evaluation"`
	Path     string           `json:"path"`
}

func (s *Server) accessTry(w http.ResponseWriter, r *http.Request) {
	info, _ := model.Lookup(string(model.KindAccessPolicy))
	if !who(r).mayKindAnywhere(info, "read") {
		fail(w, http.StatusForbidden, "forbidden", "needs "+info.Desc.Perm+":view")
		return
	}
	body, err := readBody(w, r, 1<<16)
	var req accessTryRequest
	if err == nil {
		err = json.Unmarshal(body, &req)
	}
	if err != nil || req.User == "" || len(req.Steps) == 0 {
		fail(w, http.StatusBadRequest, "bad_request", "the body is the workflow and a person: steps, user (an id)")
		return
	}
	obj, ok := s.Store.Current().Get(model.KindUser, req.User)
	if !ok {
		fail(w, http.StatusNotFound, "not_found", "no such user")
		return
	}
	u := obj.(*model.User)
	groups := map[string]bool{}
	for _, g := range u.Groups {
		groups[g.ID] = true
	}
	p := &model.AccessPolicy{Steps: req.Steps}
	// Judged now: a time step outside its window fails.
	facts := model.AccessFacts{Source: u.Source, MFA: req.MFA, Now: time.Now(), Calendars: model.CalendarsOf(s.Store.Current())}
	if p.DeviceStep() != nil && s.LocalSecrets != nil {
		// The person's phones as they reported last (ADR 0043).
		facts.Devices = posture.OfUser(s.LocalSecrets, s.Store.Current(), u.ID)
	}
	ev := p.Evaluate(facts)
	named := !u.Disabled && p.Names(u.ID, func(g string) bool { return groups[g] })
	if !named && len(ev.Steps) > 0 && ev.Steps[0].Type == model.StepWho {
		// The who step is the caller's to decide; the evaluation stops
		// there for a person it does not name.
		ev.Steps = ev.Steps[:1]
		ev.Steps[0].Outcome, ev.Steps[0].Reason, ev.Failed = model.OutcomeFail, "not named by users, groups or everyone", 0
		ev.NeedsMFA, ev.NeedsApproval = false, false
	}
	writeJSON(w, http.StatusOK, accessTryResult{User: u.Name, Source: u.Source, Named: named, Standing: named && ev.Standing(), Result: ev, Path: ev.Path()})
}
