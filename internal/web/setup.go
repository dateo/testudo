package web

import (
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/dateo/testudo/internal/engine"
	"github.com/dateo/testudo/internal/identity"
)

// The first administrator by setup code (engine.ClaimSetup, the
// appliance): the login page asks for the code shown on the box's screen
// while the node waits for one, and makes the administrator with the
// claimant's own name and password. Failed codes count against the
// address like failed logins.

const msgSetupMismatch = "The two passwords differ."

// SetupPath is where the console opens the first-setup wizard after the
// claim.
const SetupPath = "/?setup=1"

// handleSetup answers GET /api/setup: whether the node waits for its first
// administrator. The code itself only to the host's administrator over
// the control socket (the console on the box's screen).
func (s *Server) handleSetup(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	out := map[string]any{"pending": false}
	if s.Engine != nil {
		if code, ok := s.Engine.SetupCode(); ok {
			out["pending"] = true
			if controlSession(r) != nil {
				out["code"] = code
			}
		}
	}
	writeJSONResp(w, out)
}

// loginSetup is the setup step of the login page.
func (s *Server) loginSetup(w http.ResponseWriter, r *http.Request, from string) {
	user := strings.TrimSpace(r.FormValue("username"))
	again := func(status int, msg string) {
		w.WriteHeader(status)
		_ = s.loginTmpl.Execute(w, s.loginView(loginView{Step: "setup", Username: user, Error: msg}))
	}
	if !s.loginAllowed(from) {
		s.Engine.Audit(user, "setup", fmt.Sprintf(`{"result":"throttled","from":%q}`, from), errors.New("too many failed attempts"))
		again(http.StatusTooManyRequests, msgThrottled)
		return
	}
	if r.FormValue("password") != r.FormValue("password2") {
		again(http.StatusUnprocessableEntity, msgSetupMismatch)
		return
	}
	u, err := s.Engine.ClaimSetup(r.Context(), r.FormValue("setup_code"), user, r.FormValue("password"))
	switch {
	case errors.Is(err, engine.ErrSetupDone):
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	case errors.Is(err, engine.ErrSetupCode):
		s.loginFailed(from)
		s.Engine.Audit(user, "setup", fmt.Sprintf(`{"result":"denied","from":%q}`, from), err)
		again(http.StatusUnauthorized, err.Error()+". It is on the box's screen.")
		return
	case err != nil:
		again(http.StatusUnprocessableEntity, err.Error())
		return
	}
	login := identity.Login{Source: identity.SourceLocal, Username: u.Username}
	p, err := identity.Resolve(s.modelState(), login)
	if err != nil {
		// Made, but not resolvable yet: sign in normally.
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	if !s.startSession(w, p, &login, nil) {
		return
	}
	s.Engine.Audit(u.Username, "setup", fmt.Sprintf(`{"result":"administrator made","from":%q}`, from), nil)
	http.Redirect(w, r, SetupPath, http.StatusSeeOther)
}
