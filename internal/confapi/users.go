package confapi

import (
	"encoding/json"
	"github.com/dateo/testudo/internal/authz"
	"github.com/dateo/testudo/internal/identity"
	"net/http"
	"strings"

	"github.com/dateo/testudo/internal/localauth"
	"github.com/dateo/testudo/internal/model"
)

// localUser finds the local user the path names, answering for the caller
// when it cannot.
func (s *Server) localUser(w http.ResponseWriter, r *http.Request, verb string) *model.User {
	u := s.anyUser(w, r, verb)
	if u != nil && u.Source != "local" {
		fail(w, http.StatusConflict, "conflict", "only local users keep a password here; this one logs in through "+u.Source)
		return nil
	}
	return u
}

// anyUser finds the user the path names, of any source: a second factor
// Testudo asks for is kept for users of every source.
func (s *Server) anyUser(w http.ResponseWriter, r *http.Request, verb string) *model.User {
	if s.LocalSecrets == nil {
		fail(w, http.StatusServiceUnavailable, "unavailable", "local users are not available on this node")
		return nil
	}
	// Users are identity administration (iam, ADR QP1).
	if !who(r).Can("iam", verb) {
		fail(w, http.StatusForbidden, "forbidden", "needs iam:"+verb)
		return nil
	}
	obj, ok := s.Store.Current().Get(model.KindUser, r.PathValue("id"))
	if !ok {
		fail(w, http.StatusNotFound, "not_found", "no such user")
		return nil
	}
	return obj.(*model.User)
}

// userCredentials says whether a local user has a password and a second
// factor, without either.
func (s *Server) userCredentials(w http.ResponseWriter, r *http.Request) {
	u := s.anyUser(w, r, "read")
	if u == nil {
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"password": u.Source == "local" && localauth.HasPassword(s.LocalSecrets, u.ID),
		"mfa": s.LocalSecrets.Has(localauth.UserTOTPEntry(u))})
}

// setUserPassword gives a local user a new password.
func (s *Server) setUserPassword(w http.ResponseWriter, r *http.Request) {
	u := s.localUser(w, r, "write")
	if u == nil {
		return
	}
	var in struct {
		Password string `json:"password"`
	}
	body, err := readBody(w, r, 1<<12)
	if err != nil || json.Unmarshal(body, &in) != nil {
		fail(w, http.StatusBadRequest, "bad_request", "give the password")
		return
	}
	err = localauth.SetPassword(s.LocalSecrets, u.ID, in.Password)
	s.auditCredential(r, "user_passwd", u.Username, err)
	if err != nil {
		fail(w, http.StatusUnprocessableEntity, "invalid", err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// enrollUserTOTP gives a user a new second factor and returns the
// otpauth URI, once.
func (s *Server) enrollUserTOTP(w http.ResponseWriter, r *http.Request) {
	u := s.anyUser(w, r, "write")
	if u == nil {
		return
	}
	uri, err := localauth.EnrollTOTP(s.LocalSecrets, u, s.Issuer)
	s.auditCredential(r, "user_totp_enroll", u.Username, err)
	if err != nil {
		fail(w, http.StatusInternalServerError, "internal", "could not store the second factor")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"otpauth": uri})
}

// disableUserTOTP removes a user's second factor: at the next sign-in a
// user who needs one sets up a new one.
func (s *Server) disableUserTOTP(w http.ResponseWriter, r *http.Request) {
	u := s.anyUser(w, r, "write")
	if u == nil {
		return
	}
	err := localauth.DisableEntry(s.LocalSecrets, localauth.UserTOTPEntry(u))
	s.auditCredential(r, "user_totp_disable", u.Username, err)
	if err != nil {
		fail(w, http.StatusInternalServerError, "internal", err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// audit records a credential change; nothing secret goes into the row.
func (s *Server) auditCredential(r *http.Request, op, subject string, err error) {
	if s.AuditWrite != nil {
		args, _ := json.Marshal(map[string]string{"user": subject})
		s.AuditWrite(who(r).Name, op, string(args), err)
	}
}

// userRights answers what a user may do (ADR Z4: "what this person can
// change", "Check access"): their permissions as the model gives them,
// per kind what they may view, create, delete and update; with
// ?resource=&action=[&groups=a,b][&scope=] also the decision on that one
// request, with the permission that decides it or what is missing. Group
// mappings of a single sign-on are only known at sign-in and do not count.
func (s *Server) userRights(w http.ResponseWriter, r *http.Request) {
	if !who(r).Can("iam", "read") {
		fail(w, http.StatusForbidden, "forbidden", "needs iam.*:view")
		return
	}
	st := s.Store.Current()
	obj, ok := st.Get(model.KindUser, r.PathValue("id"))
	if !ok {
		fail(w, http.StatusNotFound, "not_found", "no such user")
		return
	}
	u := obj.(*model.User)
	source := u.Source
	if source == "host" {
		source = identity.SourcePAM
	}
	p, err := identity.Resolve(st, identity.Login{Source: source, Username: u.Username, Subject: u.Subject})
	out := map[string]any{"user": u.Name, "permissions": p.Permissions}
	if err != nil {
		out["note"] = err.Error()
	}
	out["may"] = rightsFor(p.Permissions)
	q := r.URL.Query()
	if res, action := q.Get("resource"), q.Get("action"); res != "" && action != "" {
		req := authz.Request{Resource: res, Action: action, Scope: model.Scope(q.Get("scope"))}
		if g := q.Get("groups"); g != "" {
			req.Groups = strings.Split(g, ",")
		}
		if req.Scope == "" {
			req.Scope = model.ScopeGlobal
		}
		out["check"] = authz.Decide(p.Permissions, req, SiteOf(st))
	}
	writeJSON(w, http.StatusOK, out)
}
