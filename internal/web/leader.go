package web

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/dateo/testudo/internal/cluster"
	"github.com/dateo/testudo/internal/samlauth"
	"github.com/dateo/testudo/internal/signins"
)

// What the leader does for the console in a cluster (ADR 0051). A sign-in
// counts on every member only when the leader checked its proof itself,
// so a member passes every sign-in on to the leader as it came, cookies
// and all, and the leader's answer (the session's cookie with it) goes
// back to the browser. Only a sign-in the leader cannot check comes back
// to the member: its host's accounts, a step the member began itself, or
// any while the leader cannot be reached. Changes to one's credentials
// and phone pairings are the leader's too: a member passes them on with
// the session's token, and the leader looks the session up itself. Until
// every member runs a build that does this, every member keeps sign-ins
// the former way (former).

// signInRoutes are the routes of a sign-in, by their mux pattern.
var signInRoutes = map[string]bool{
	"/login": true, "/auth/oidc/login": true, "/auth/oidc/callback": true,
	samlauth.LoginPath: true, samlauth.ACSPath: true,
	"POST /api/v1/mobile/pair": true, "POST /api/v1/mobile/token": true,
}

// leaderRoutes are the routes of a session whose changes the leader
// makes: one's own password and second factor, and phone pairings.
var leaderRoutes = map[string]bool{
	"/api/me/passwd": true, "/api/me/totp/enroll": true, "/api/me/totp/disable": true, "/api/me/totp/confirm": true,
	"POST /api/v1/me/devices/pair": true, "DELETE /api/v1/me/devices/{id}": true,
}

// The questions a member asks the leader (AskLeader).
const (
	opTicket      = "access-ticket"
	opOIDCRefresh = "oidc-refresh"
)

const (
	// forwardedRecKey: the session the leader found for a request a
	// member passed on.
	forwardedRecKey ctxKey = 10 + iota
	// signInKey: a sign-in a member passed on (signInVia).
	signInKey
	// hereKey: a sign-in this member takes itself.
	hereKey
)

// signInVia is a sign-in a member passed on to the leader.
type signInVia struct {
	member, client string
	tls            bool
}

// forwards reports whether another member leads, and changes go there.
func (s *Server) forwards() bool {
	if s.Engine == nil {
		return false
	}
	_, f := s.Engine.ClusterWritable()
	return f
}

// former reports whether a member of this node's cluster still runs a
// build from before ADR 0051: then every member signs people in itself,
// keeps sessions by their token as those builds do, and passes changes
// on with the login, until the last member is upgraded.
func (s *Server) former() bool {
	if s.clusterFormer != nil {
		return s.clusterFormer()
	}
	return s.Engine != nil && !s.Engine.SignInsAtLeader()
}

// keyOf is the key a token's session, ticket or grant is stored by.
func (s *Server) keyOf(token string) string {
	if s.former() {
		return token
	}
	return signins.Key(token)
}

// requestToken is the credential a request carries: its API or phone
// token, or its session's cookie.
func requestToken(r *http.Request) string {
	if h := r.Header.Get("Authorization"); len(h) >= 8 && strings.EqualFold(h[:7], "bearer ") {
		return strings.TrimSpace(h[7:])
	}
	if c, err := r.Cookie(sessionCookieName); err == nil {
		return c.Value
	}
	return ""
}

// signInAtLeader passes a sign-in on to the leader, unless this member
// takes it itself.
func (s *Server) signInAtLeader(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		if ctx.Value(signInKey) != nil || ctx.Value(hereKey) != nil || !s.forwards() || s.former() ||
			(r.Method == http.MethodGet && r.URL.Path == "/login") {
			h(w, r)
			return
		}
		body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<20))
		if err != nil {
			http.Error(w, "request too large", http.StatusRequestEntityTooLarge)
			return
		}
		again := func() io.ReadCloser { return io.NopCloser(bytes.NewReader(body)) }
		r.Body, r.GetBody = again(), func() (io.ReadCloser, error) { return again(), nil }
		here := func(w http.ResponseWriter, r *http.Request) {
			h(w, r.WithContext(context.WithValue(r.Context(), hereKey, true)))
		}
		if s.ownFlow(r) {
			r.Body = again()
			here(w, r)
			return
		}
		r.Body = again()
		id, _ := json.Marshal(forwarded{SignIn: true, Client: clientIP(r), TLS: r.TLS != nil})
		s.Engine.Cluster().ForwardWith(w, r, cluster.ForwardOptions{Identity: string(id), Credentials: true, Here: here})
	}
}

// ownFlow reports whether a sign-in goes on with a step this member began
// itself (while the leader could not be reached, or for a host account).
func (s *Server) ownFlow(r *http.Request) bool {
	if c, err := r.Cookie(loginStepCookie); err == nil {
		s.steps.mu.Lock()
		_, ok := s.steps.m[c.Value]
		s.steps.mu.Unlock()
		if ok {
			return true
		}
	}
	switch r.URL.Path {
	case "/auth/oidc/callback":
		s.oidc.mu.Lock()
		_, ok := s.oidc.flows[r.URL.Query().Get("state")]
		s.oidc.mu.Unlock()
		return ok
	case samlauth.ACSPath:
		if r.ParseForm() != nil {
			return false
		}
		s.saml.mu.Lock()
		_, ok := s.saml.flows[r.PostForm.Get("RelayState")]
		s.saml.mu.Unlock()
		return ok
	}
	return false
}

// passBack answers a sign-in a member passed on that is not the leader's
// to check: the member takes it itself. It reports whether it answered.
func (s *Server) passBack(w http.ResponseWriter, r *http.Request) bool {
	if _, ok := r.Context().Value(signInKey).(signInVia); !ok {
		return false
	}
	w.Header().Set(cluster.HereHeader, "1")
	w.WriteHeader(http.StatusMisdirectedRequest)
	return true
}

// atLeader passes a change of a leaderRoutes route on to the leader, with
// the session's token. It reports whether it did.
func (s *Server) atLeader(w http.ResponseWriter, r *http.Request, rec *sessionRecord) bool {
	if !leaderRoutes[r.Pattern] || r.Method == http.MethodGet || r.Method == http.MethodHead ||
		r.Context().Value(forwardedRecKey) != nil || !s.forwards() || s.former() {
		return false
	}
	id, _ := json.Marshal(s.forwardedIdentity(r, rec))
	s.Engine.Cluster().Forward(w, r, string(id))
	// The leader may have changed the session (a second factor set up):
	// the next request reads it again, the leader's change applied here.
	if rec.key != "" {
		s.mu.Lock()
		delete(s.sessions, signins.Name(sessionEntry, rec.member, rec.key))
		s.mu.Unlock()
	}
	return true
}

// serveForwarded serves, on the leader, a request a member passed on that
// is not one of the configuration API's: a sign-in, or a change of a
// leaderRoutes route by the session rec. It reports whether it did.
func (s *Server) serveForwarded(w http.ResponseWriter, r *http.Request, fw forwarded, via string, rec *sessionRecord) bool {
	if s.mux == nil {
		return false
	}
	_, pattern := s.mux.Handler(r)
	switch {
	case fw.SignIn:
		if !signInRoutes[pattern] {
			http.Error(w, "not a sign-in", http.StatusNotFound)
			return true
		}
		s.mux.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), signInKey, signInVia{member: via, client: fw.Client, tls: fw.TLS})))
		return true
	case rec != nil && leaderRoutes[pattern]:
		s.mux.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), forwardedRecKey, rec)))
		return true
	}
	return false
}

// requestTLS reports whether the browser reached the console over TLS: a
// sign-in a member passed on says how it reached the member.
func requestTLS(r *http.Request) bool {
	if v, ok := r.Context().Value(signInKey).(signInVia); ok {
		return v.tls
	}
	return r.TLS != nil
}

// answerMember answers, on the leader, a question a member asks.
func (s *Server) answerMember(from, op string, body []byte) ([]byte, error) {
	switch op {
	case opTicket:
		return s.askTicket(from, body)
	case opOIDCRefresh:
		// The member sends the session's token: its entry name, which
		// every member can list, proves nothing.
		var token string
		if json.Unmarshal(body, &token) != nil || !validEntryID(token) {
			return nil, errors.New("unreadable session")
		}
		rec := s.sessionAt("", signins.Key(token))
		if rec == nil {
			return nil, errors.New("no such session")
		}
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		if !s.oidcFresh(ctx, rec, token) {
			return nil, errors.New("the identity provider did not renew the session")
		}
		return nil, nil
	}
	return nil, fmt.Errorf("no such question: %q", op)
}

// clusterSession refuses, with an answer written, a change only a session
// the leader checked may make: a member's session is good there only.
func (s *Server) clusterSession(w http.ResponseWriter, rec *sessionRecord) bool {
	if rec != nil && rec.member == "" {
		return true
	}
	http.Error(w, "this sign-in counts on one member only: sign in again where the cluster's leader can check it, then try again", http.StatusConflict)
	return false
}
