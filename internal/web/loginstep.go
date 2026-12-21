package web

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"strconv"
	"sync"
	"time"
)

// The second step of a sign-in (docs/development/design-system/components/LoginPage): after
// the password was right, the page asks only for the one-time code. What
// the first step proved is held here for a few minutes under a random
// token in an HttpOnly cookie bound to the client's address; it is used
// once. The record stays on the member that checked the password.
const (
	loginStepCookie = "testudo_login_step"
	loginStepTTL    = 5 * time.Minute
	loginStepTries  = 5
)

type loginStep struct {
	user, from string
	expires    time.Time
	tries      int
	// pending is the session of a sign-in that is not a local user's
	// password, waiting for its code; next is where the code leads.
	pending *sessionRecord
	next    string
}

type loginSteps struct {
	mu sync.Mutex
	m  map[string]*loginStep
}

// start records a checked password and returns the step's token.
func (l *loginSteps) start(user, from string, now time.Time) string {
	b := make([]byte, 24)
	_, _ = rand.Read(b)
	tok := hex.EncodeToString(b)
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.m == nil {
		l.m = map[string]*loginStep{}
	}
	for k, v := range l.m {
		if now.After(v.expires) {
			delete(l.m, k)
		}
	}
	l.m[tok] = &loginStep{user: user, from: from, expires: now.Add(loginStepTTL)}
	return tok
}

// startPending records a sign-in whose session waits for its code.
func (l *loginSteps) startPending(rec *sessionRecord, next, from string, now time.Time) string {
	tok := l.start(rec.user, from, now)
	l.mu.Lock()
	l.m[tok].pending, l.m[tok].next = rec, next
	l.mu.Unlock()
	return tok
}

// pending returns the session a step holds, if it holds one.
func (l *loginSteps) pending(tok string) (*sessionRecord, string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if st := l.m[tok]; st != nil {
		return st.pending, st.next
	}
	return nil, ""
}

// user returns who the step belongs to, when it is still valid for this
// address.
func (l *loginSteps) user(tok, from string, now time.Time) (string, bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	st := l.m[tok]
	if st == nil || st.from != from || now.After(st.expires) {
		delete(l.m, tok)
		return "", false
	}
	return st.user, true
}

// failed counts a wrong code and reports whether the step may go on.
func (l *loginSteps) failed(tok string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	st := l.m[tok]
	if st == nil {
		return false
	}
	st.tries++
	if st.tries >= loginStepTries {
		delete(l.m, tok)
		return false
	}
	return true
}

// end forgets a step: signed in, or given up.
func (l *loginSteps) end(tok string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.m, tok)
}

func setLoginStepCookie(w http.ResponseWriter, r *http.Request, tok string) {
	c := &http.Cookie{Name: loginStepCookie, Value: tok, Path: "/login", HttpOnly: true,
		SameSite: http.SameSiteStrictMode, Secure: requestTLS(r), MaxAge: int(loginStepTTL / time.Second)}
	if tok == "" {
		c.MaxAge = -1
	}
	http.SetCookie(w, c)
}

// What the sign-in page says (docs/development/design-system/components/LoginPage, Errors):
// what happened and what is left. Never whether a user name exists.
const (
	msgInvalid   = "Username or password is incorrect."
	msgThrottled = "Too many failed sign-ins from this address. Sign-in is paused for up to 5 minutes; try again then."
	msgDisabled  = "This account is disabled. An administrator can enable it again."
	msgNoRole    = "Your account has no role on this system. Ask an administrator to give it one."
	// A role only for the VPN and the services published to it (vpn-user).
	msgNoConsole   = "This console is for the people who run the network. Your account is for the VPN and the services published to you: use the Testudo app on your phone, or ask an administrator for your VPN profile."
	msgCodeWrong   = "The code is not right. Enter the current code from your authenticator app."
	msgCodeNeeded  = "Enter the one-time code from your authenticator app."
	msgStepExpired = "The sign-in took too long. Enter your password again."
	msgHostLogin   = "This host's sign-in service cannot be reached. Try again, or sign in with a local account."
	// The session could not be kept (a full disk): the password was right.
	msgSessionNotStored = "Testudo could not keep your sign-in on this system. Its storage may be full: an administrator can check the system's disk."
)

// invalidWithAttempts is msgInvalid with the attempts this address has left.
func (s *Server) invalidWithAttempts(from string) string {
	l := &s.logins
	l.mu.Lock()
	left := loginMaxFailures - len(l.recent(from, time.Now()))
	l.mu.Unlock()
	switch {
	case left <= 0:
		return msgThrottled
	case left <= 3:
		return msgInvalid + " " + plural(left, "attempt", "attempts") + " left before sign-in is paused for 5 minutes."
	}
	return msgInvalid
}

func plural(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return strconv.Itoa(n) + " " + many
}
