package web

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/dateo/testudo/internal/config"
	"github.com/dateo/testudo/internal/engine"
	"github.com/dateo/testudo/internal/identity"
)

// Every route of the console's real mux, through the real protect():
// without a session it is refused (401 for the API, a redirect to the
// sign-in page otherwise), a signed-in user without the route's permission
// gets 403, one on another area gets 403 too, and a user holding
// everything gets past the check. Routes without an entry in routeNeeds
// must be listed in publicRoutes, with what an anonymous caller gets, so a
// new open route is a decision someone wrote down (need-to-know: closed
// unless said otherwise).

// publicRoutes are the routes open without a session, and the status an
// anonymous GET (or the pattern's method) gets on a node with no
// identity provider, no PKI and no wall display configured.
var publicRoutes = map[string]struct {
	why  string
	anon []int // any of these
}{
	"/static/":                      {"hashed assets of the console", []int{200, 301, 404}},
	"/login":                        {"the sign-in page", []int{200}},
	"/healthz":                      {"liveness for the service manager", []int{200}},
	"/readyz":                       {"readiness; says nothing beyond ready or not", []int{200, 503}},
	"/metrics":                      {"checks the session itself (Bearer token)", []int{401}},
	"/api/logout":                   {"ends whatever session the cookie names", []int{200, 204, 303, 405}},
	"/api/setup":                    {"the first user, with a code from the control socket", []int{200, 400, 403, 404, 405, 409, 410}},
	"/access/login":                 {"the access portal's sign-in", []int{200, 303, 400, 404}},
	"/auth/oidc/login":              {"starts a sign-in at the identity provider; 502 with none set up", []int{302, 303, 400, 404, 502}},
	"/auth/oidc/callback":           {"the identity provider's answer, checked by state and nonce", []int{302, 303, 400, 403, 404}},
	"/auth/oidc/backchannel-logout": {"a signed logout token from the provider", []int{400, 404, 405}},
	"/scep":                         {"device enrolment (SCEP), challenge checked per request", []int{400, 404, 405, 503}},
	"/cgi-bin/pkiclient.exe":        {"device enrolment (SCEP), the path clients expect", []int{400, 404, 405, 503}},
	"GET /.well-known/est/cacerts":  {"the CA chain clients enrol against (public)", []int{200, 404, 503}},
	"POST /.well-known/est/simpleenroll": {"EST enrolment, authenticated by the enrolment itself",
		[]int{400, 401, 403, 404, 415, 503}},
	"GET /pki/{file}":           {"published CA certificates and CRLs (public by nature)", []int{200, 404}},
	"GET /console/wall":         {"a wall display's page; data needs a paired display", []int{200, 303}},
	"GET /console/wall/state":   {"a wall display's pairing state, keyed by its own code", []int{200, 400, 401, 404}},
	"GET /console/wall/pair":    {"a wall display asks to be paired", []int{200, 400, 401, 404}},
	"POST /api/v1/mobile/pair":  {"a phone claims a pairing code a signed-in user made", []int{400, 404, 429}},
	"GET /api/v1/mobile/signin": {"the app's sign-in: the console's sign-in page, then a code bound to the app's PKCE challenge", []int{400}},
	"POST /api/v1/mobile/token": {"a paired phone's token, for a signature of its key", []int{400, 401, 429}},
}

// portalRoutes are registered on a captive portal's own server, not the
// console's; their tests are named here.
var portalRoutes = map[string]string{
	"GET /portal/api":                "TestPortalAPI",
	"POST /portal/onboard":           "TestPortalOnboardGrant",
	"GET /portal/onboard/file/{tok}": "TestPortalOnboardFile",
	"GET /portal/onboard/server.crt": "TestPortalOnboardRoutesClosed",
}

func permServer(t *testing.T) *Server {
	t.Helper()
	dir := t.TempDir()
	cfg := config.Default()
	cfg.StorageDir = dir
	eng := engine.New(cfg, nil, config.NewSettingsStore(filepath.Join(dir, "settings.json")), nil)
	if eng.ConfigStore() == nil {
		t.Skip("the model store did not open")
	}
	s := New(eng, "127.0.0.1:0")
	s.TestHooks = true // their routes are checked too
	if err := s.buildMux(); err != nil {
		t.Fatal(err)
	}
	return s
}

// concrete turns a pattern into a method and a path that match it.
func concrete(pattern string) (string, string) {
	method, path := http.MethodGet, pattern
	if m, p, ok := strings.Cut(pattern, " "); ok {
		method, path = m, p
	}
	path = strings.NewReplacer("{area}", "firewall", "{id}", "x1", "{action}", "ack", "{file}", "ca.crt", "{tok}", "t1").Replace(path)
	if strings.HasSuffix(path, "/") && path != "/" {
		path += "x"
	}
	return method, path
}

// serve runs one request through the mux, past a handler that panics
// (an empty engine) or streams (live data) for long.
func serve(s *Server, r *http.Request) (code int, panicked bool) {
	ctx, cancel := context.WithTimeout(r.Context(), 300*time.Millisecond)
	defer cancel()
	w := httptest.NewRecorder()
	func() {
		defer func() {
			if recover() != nil {
				panicked = true
			}
		}()
		s.mux.ServeHTTP(w, r.WithContext(ctx))
	}()
	return w.Code, panicked
}

func withSession(t *testing.T, s *Server, method, path string, perms ...string) *http.Request {
	r := signedIn(t, s, method, path, perms...)
	if method != http.MethodGet && method != http.MethodHead {
		r.Header.Set("Origin", "http://"+r.Host)
	}
	return r
}

// otherArea is a permission for everything on an area the route does not
// name.
func otherArea(n routeNeed) string {
	for _, a := range []string{"nac", "pki", "vpn", "services"} {
		named := false
		for _, x := range n.areas {
			if x == a {
				named = true
			}
		}
		if !named {
			return a + ":write"
		}
	}
	return "nac:write"
}

func TestEveryConsoleRouteChecksItsPermission(t *testing.T) {
	s := permServer(t)
	patterns := consoleRoutes(t)
	for _, pat := range patterns {
		if _, ok := portalRoutes[pat]; ok {
			continue
		}
		need, protected := routeNeeds[pat]
		pub, public := publicRoutes[pat]
		switch {
		case protected && public:
			t.Errorf("%s is in routeNeeds and in publicRoutes", pat)
			continue
		case !protected && !public:
			t.Errorf("%s has no permission declared: add it to routeNeeds, or, if anyone may call it, to publicRoutes with why", pat)
			continue
		}
		method, path := concrete(pat)
		t.Run(pat, func(t *testing.T) {
			anon, _ := serve(s, httptest.NewRequest(method, path, nil))
			if public {
				for _, c := range pub.anon {
					if c == anon {
						return
					}
				}
				t.Errorf("anonymous %s %s: %d, publicRoutes says %v", method, path, anon, pub.anon)
				return
			}
			if want := map[bool]int{true: 401, false: 303}[strings.HasPrefix(path, "/api/")]; anon != want && !(want == 303 && anon == 302) {
				t.Errorf("without a session: %d, want %d", anon, want)
			}
			if method != http.MethodGet {
				r := signedIn(t, s, method, path, "*:write")
				r.Header.Set("Origin", "https://evil.example")
				if code, _ := serve(s, r); code != 403 {
					t.Errorf("cross-origin %s with a session: %d, want 403", method, code)
				}
			}
			nothing, _ := serve(s, withSession(t, s, method, path, "nothing:read"))
			wrong, _ := serve(s, withSession(t, s, method, path, otherArea(need)))
			all, panicked := serve(s, withSession(t, s, method, path, "*:write"))
			if need.device {
				// Only a paired phone: TestMobileApprovals.
				if all != 403 {
					t.Errorf("a console session on a phone's route: %d, want 403", all)
				}
				return
			}
			if !panicked && (all == 401 || all == 403) {
				t.Errorf("a user holding everything: %d", all)
			}
			if need.session {
				if nothing == 401 || nothing == 403 && !strings.HasPrefix(path, "/api/v1/") {
					t.Errorf("a signed-in user: %d, the route needs only the session", nothing)
				}
				return
			}
			if need.overview || (need.readOnly && method == http.MethodGet) {
				return // checked in TestOverviewNeedsItsArea / by the handler
			}
			if nothing != 403 {
				t.Errorf("a user with no permission: %d, want 403", nothing)
			}
			if wrong != 403 {
				t.Errorf("a user with %s: %d, want 403", otherArea(need), wrong)
			}
		})
	}
	var stale []string
	have := map[string]bool{}
	for _, p := range patterns {
		have[p] = true
	}
	for p := range publicRoutes {
		if !have[p] {
			stale = append(stale, p)
		}
	}
	for p := range routeNeeds {
		if !have[p] {
			stale = append(stale, p)
		}
	}
	sort.Strings(stale)
	for _, p := range stale {
		t.Errorf("%s is declared but not registered", p)
	}
}

// An overview's area decides: a user without view on it gets 403, one
// with it gets the overview; overviews of the caller's own scope need
// only the session.
func TestOverviewNeedsItsArea(t *testing.T) {
	s := permServer(t)
	for area, areas := range overviewAreas {
		path := "/api/v1/overviews/" + area
		if code, _ := serve(s, withSession(t, s, "GET", path, "nothing:read")); code != 403 {
			t.Errorf("%s without view: %d, want 403", area, code)
		}
		if code, p := serve(s, withSession(t, s, "GET", path, areas[0]+":read")); !p && (code == 401 || code == 403) {
			t.Errorf("%s with %s:read: %d", area, areas[0], code)
		}
	}
	if code, p := serve(s, withSession(t, s, "GET", "/api/v1/overviews/home", "nothing:read")); !p && (code == 401 || code == 403) {
		t.Errorf("home overview with a session: %d", code)
	}
}

// The approver's routes: deciding needs an approver's role, not network
// rights.
func TestAccessDecisionsNeedAnApprover(t *testing.T) {
	s := permServer(t)
	for _, path := range []string{"/api/pam/approve", "/api/pam/deny"} {
		r := withSession(t, s, "POST", path, "*:read", "firewall:write", "access:write")
		p := identity.Principal{Permissions: []string{"*:read", "firewall:write", "access:write"}}
		if p.LegacyRole().CanApprove() {
			continue // the role model counts access:write as approving
		}
		if code, _ := serve(s, r); code != 403 {
			t.Errorf("%s by an operator: %d, want 403", path, code)
		}
	}
}
