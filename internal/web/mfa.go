package web

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/dateo/testudo/internal/auth"
	"github.com/dateo/testudo/internal/confstore"
	"github.com/dateo/testudo/internal/identity"
	"github.com/dateo/testudo/internal/localauth"
)

// A second factor that is required (docs/features/system/second-factor.md):
// the sign-in settings or a role say who needs one, and for which identity
// sources Testudo asks for its own one-time code (identity.Resolve sets
// Principal.NeedsMFA). After the first factor (a password, a directory, the
// identity provider) a sign-in that needs one goes on to the code step;
// someone who has none yet gets a session that can only set one up.

// msgSetupFirst is what a session that has to set up its second factor is
// told when it asks for anything else.
const msgSetupFirst = "a second factor is required: set up your one-time codes first"

// setupPaths are what a session that has to set up its second factor may
// reach: the page, who it is, setting the factor up.
var setupPaths = map[string]bool{"/": true, "/api/me": true, "/api/me/totp/enroll": true, "/api/me/totp/confirm": true}

// factorEntry names the secret-store entry of a sign-in's second factor;
// "" for a local user that is gone.
func factorEntry(st *confstore.State, login identity.Login) string {
	if login.Source == identity.SourceLocal {
		if u := localauth.Find(st, login.Username); u != nil {
			return localauth.TOTPEntry(u.ID)
		}
		return ""
	}
	return localauth.ExternalTOTPEntry(identity.UserSource(login.Source), login.Subject, login.Username)
}

// hasFactor reports whether a sign-in has a second factor Testudo keeps.
func (s *Server) hasFactor(login *identity.Login) bool {
	if login == nil || s.Engine == nil || s.Engine.LocalSecrets() == nil {
		return false
	}
	e := factorEntry(s.modelState(), *login)
	return e != "" && s.Engine.LocalSecrets().Has(e)
}

// secondFactor ends a sign-in whose first factor is proven. proven says
// the code was checked already (a local user's, with the password). It
// reports whether the session began, set up only when the second factor
// is missing; false: the code step's page is written, and next is where
// the code leads.
func (s *Server) secondFactor(w http.ResponseWriter, r *http.Request, rec *sessionRecord, next string, proven bool) bool {
	if rec.expiresAt.IsZero() {
		rec.expiresAt = time.Now().Add(sessionTTL)
	}
	if !rec.principal.NeedsMFA || proven || rec.login == nil {
		s.beginSession(w, rec)
		return true
	}
	if !s.hasFactor(rec.login) {
		rec.enroll = true
		s.beginSession(w, rec)
		return true
	}
	setLoginStepCookie(w, r, s.steps.startPending(rec, next, clientIP(r), time.Now()))
	_ = s.loginTmpl.Execute(w, s.loginView(loginView{Step: "code", Username: rec.user}))
	return false
}

// pendingCode is the code step of a sign-in that is not a local user's
// password: the session waits in the step until the code is right.
func (s *Server) pendingCode(w http.ResponseWriter, r *http.Request, tok, from string, rec *sessionRecord, next string) {
	if !localauth.VerifyEntry(s.Engine.LocalSecrets(), factorEntry(s.modelState(), *rec.login), r.FormValue("code"), time.Now()) {
		s.loginFailed(from)
		s.Engine.Audit(rec.user, "login", fmt.Sprintf(`{"source":%q,"result":"denied","step":"code","from":%q}`, rec.principal.Source, from), localauth.ErrInvalid)
		if !s.steps.failed(tok) || !s.loginAllowed(from) {
			setLoginStepCookie(w, r, "")
			w.WriteHeader(http.StatusUnauthorized)
			_ = s.loginTmpl.Execute(w, s.loginView(loginView{Error: msgThrottled, Username: rec.user}))
			return
		}
		w.WriteHeader(http.StatusUnauthorized)
		_ = s.loginTmpl.Execute(w, s.loginView(loginView{Step: "code", Username: rec.user, Error: msgCodeWrong}))
		return
	}
	s.steps.end(tok)
	setLoginStepCookie(w, r, "")
	s.beginSession(w, rec)
	s.Engine.Audit(rec.user, "login", fmt.Sprintf(`{"source":%q,"role":%q,"mfa":true,"from":%q}`, rec.principal.Source, rec.role, from), nil)
	if next == "" {
		next = s.afterLogin(w, r)
	}
	http.Redirect(w, r, next, http.StatusSeeOther)
}

// fullSession is the session of a request that is not one that has to set
// up its second factor first.
func (s *Server) fullSession(r *http.Request) *sessionRecord {
	rec := s.session(r)
	if rec == nil || rec.enroll {
		return nil
	}
	return rec
}

// handleMeTOTPConfirm ends the set-up of a required second factor: the code
// from the app proves it has the secret, which is then kept, and the
// session becomes a whole one.
func (s *Server) handleMeTOTPConfirm(w http.ResponseWriter, r *http.Request) {
	var b struct {
		Code string `json:"code"`
	}
	if !readJSON(w, r, &b) {
		return
	}
	rec, _ := r.Context().Value(sessionCtxKey).(*sessionRecord)
	if rec == nil || !rec.enroll || rec.login == nil {
		http.Error(w, "nothing to confirm: this session has no second factor to set up", http.StatusConflict)
		return
	}
	s.mu.RLock()
	secret := rec.pendingTOTP
	s.mu.RUnlock()
	if secret == "" {
		http.Error(w, "start the set-up again: no code was made for this session here", http.StatusConflict)
		return
	}
	if !auth.ValidateTOTP(secret, localauth.Code(b.Code), time.Now()) {
		http.Error(w, "the code is not right: enter the current code from the app", http.StatusUnprocessableEntity)
		return
	}
	entry := factorEntry(s.modelState(), *rec.login)
	err := fmt.Errorf("the user is gone")
	switch {
	case entry == "":
	case rec.member != "" && s.Engine.LocalSecrets().Has(entry):
		// A sign-in only one member checked sets up a second factor the
		// account has none of yet; it replaces none (ADR 0051).
		err = errors.New("this sign-in counts on one member only and cannot replace a second factor: sign in where the cluster's leader can check it")
	default:
		err = s.Engine.LocalSecrets().Put(entry, []byte(secret))
	}
	s.Engine.Audit(rec.user, "me_totp_enroll", fmt.Sprintf(`{"source":%q,"required":true}`, rec.principal.Source), err)
	if err != nil {
		writeErr(w, err)
		return
	}
	s.mu.Lock()
	rec.enroll, rec.pendingTOTP = false, ""
	s.mu.Unlock()
	_ = s.storeSession(rec)
	writeOK(w)
}

// setupTOTP starts the set-up of a required second factor: a secret that
// stays with the session until a code confirms it.
func (s *Server) setupTOTP(w http.ResponseWriter, rec *sessionRecord) {
	secret, uri, err := localauth.NewTOTP(s.Issuer, rec.user)
	if err != nil {
		writeErr(w, err)
		return
	}
	s.mu.Lock()
	rec.pendingTOTP = secret
	s.mu.Unlock()
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]string{"otpauth": uri})
}
