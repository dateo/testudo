package web

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/dateo/testudo/internal/identity"
)

// Signing in from the app (ADR 0042, #105): a phone that has no QR code to
// scan pairs by signing in. The app opens GET /api/v1/mobile/signin in an
// ephemeral browser session (ASWebAuthenticationSession) with a PKCE
// challenge. Without a console session there, the console's own sign-in
// page asks: a local user with the second factor, OIDC, a directory, as the
// console does, with its throttling and its rules for clusters. Signed in,
// the node makes a pairing code for that person, bound to the challenge,
// ends the browser's console session and sends the browser to
// testudo://signin with the code. The app claims the code with its device
// key and the PKCE verifier (POST /api/v1/mobile/pair), as after a scan.

const (
	mobileSignInRedirect = "testudo://signin"
	mobileSignInPath     = "/api/v1/mobile/signin"
)

// validChallenge: an S256 challenge is the base64url of 32 bytes.
func validChallenge(c string) bool {
	b, err := base64.RawURLEncoding.DecodeString(c)
	return err == nil && len(b) == sha256.Size
}

// verifierMatches says whether the PKCE verifier hashes to the challenge.
func verifierMatches(verifier, challenge string) bool {
	if len(verifier) < 43 || len(verifier) > 128 {
		return false
	}
	sum := sha256.Sum256([]byte(verifier))
	return subtle.ConstantTimeCompare([]byte(base64.RawURLEncoding.EncodeToString(sum[:])), []byte(challenge)) == 1
}

func (s *Server) handleMobileSignIn(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	challenge, state := q.Get("code_challenge"), q.Get("state")
	if q.Get("code_challenge_method") != "S256" || !validChallenge(challenge) || state == "" || len(state) > 128 ||
		q.Get("redirect_uri") != mobileSignInRedirect {
		http.Error(w, "the app signs in with redirect_uri "+mobileSignInRedirect+", an S256 code_challenge and a state", http.StatusBadRequest)
		return
	}
	var rec *sessionRecord
	if c, err := r.Cookie(sessionCookieName); err == nil && validEntryID(c.Value) {
		rec = s.liveSession(r, s.keyOf(c.Value), c.Value)
	}
	if rec == nil {
		// Sign in first, then come back here (afterLogin).
		http.SetCookie(w, &http.Cookie{Name: nextCookie, Value: url.QueryEscape(r.URL.RequestURI()), Path: "/", HttpOnly: true,
			Secure: s.TLS.Enabled(), SameSite: http.SameSiteLaxMode, MaxAge: 600})
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	code, server, pins, ok := s.newPairCode(w, r, rec, challenge)
	if !ok {
		return
	}
	// The browser's console session was only the way in: the phone gets its
	// own device tokens.
	s.endSession(rec)
	http.SetCookie(w, &http.Cookie{Name: sessionCookieName, Value: "", Path: "/", Expires: time.Unix(0, 0)})
	s.Engine.Audit(rec.user, "mobile_signin", `{}`, nil)
	out := url.Values{"server": {server}, "code": {code}, "state": {state}}
	for _, p := range pins {
		out.Add("pin", p)
	}
	http.Redirect(w, r, mobileSignInRedirect+"?"+out.Encode(), http.StatusSeeOther)
}

// newPairCode makes a pairing code for the person of a console session; a
// challenge binds it to the app that started the sign-in. It answers the
// request itself when it cannot.
func (s *Server) newPairCode(w http.ResponseWriter, r *http.Request, rec *sessionRecord, challenge string) (code, server string, pins []string, ok bool) {
	switch {
	case rec == nil || rec.login == nil || rec.device != "":
		// An API token or a phone has no person behind it to pair for.
		http.Error(w, "pair a phone from a signed-in console session", http.StatusConflict)
		return
	case rec.principal.BreakGlass:
		http.Error(w, "a break-glass sign-in cannot pair a phone", http.StatusForbidden)
		return
	}
	// A phone signs in on every member: it pairs from a sign-in that does.
	if !s.clusterSession(w, rec) {
		return
	}
	u := identity.UserFor(s.modelState(), *rec.login)
	if u == nil {
		http.Error(w, "you have no user object in the model: ask an administrator to make one, then pair the phone", http.StatusConflict)
		return
	}
	pins, err := s.tlsPins()
	if err != nil {
		http.Error(w, err.Error(), http.StatusConflict)
		return
	}
	code = newSessionID()
	doc := mobilePairDoc{User: rec.user, UserID: u.ID, Login: *rec.login, Expires: time.Now().Add(mobilePairTTL), Challenge: challenge}
	if err := s.shared.put(pairKey(code), doc); err != nil {
		writeErr(w, err)
		return
	}
	return code, "https://" + r.Host, pins, true
}

// afterSignInTarget: the mobile sign-in is a page a sign-in may return to.
func afterSignInTarget(next string) bool {
	return strings.HasPrefix(next, mobileSignInPath+"?")
}
