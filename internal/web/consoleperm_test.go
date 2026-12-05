package web

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/dateo/testudo/internal/identity"
	"github.com/dateo/testudo/internal/secrets"
)

// signedIn returns a request carrying a session for a principal with perms.
func signedIn(t *testing.T, s *Server, method, path string, perms ...string) *http.Request {
	t.Helper()
	p := identity.Principal{Name: "u-" + strings.Join(perms, "+"), Permissions: perms}
	w := httptest.NewRecorder()
	s.beginSession(w, &sessionRecord{user: p.Name, role: p.LegacyRole(), principal: p, expiresAt: time.Now().Add(time.Hour)})
	r := httptest.NewRequest(method, path, nil)
	for _, c := range w.Result().Cookies() {
		r.AddCookie(c)
	}
	return r
}

func TestOperationalRoutesNeedTheirArea(t *testing.T) {
	s := &Server{sessions: map[string]*sessionRecord{}, shared: &shared{sec: secrets.Store{Dir: t.TempDir()}}}
	ok := func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusNoContent) }
	cases := []struct {
		path  string
		perms []string
		want  int
	}{
		// Any write made an operator before, and operators could capture,
		// dump packets and scan.
		{"/api/tcpdump/start", []string{"*:read", "nac:write"}, 403},
		{"/api/tcpdump/start", []string{"*:read", "firewall:write@site:elsewhere"}, 403},
		{"/api/tcpdump/start", []string{"*:read", "interfaces:write"}, 204},
		{"/api/tcpdump/remove", []string{"*:read", "routing:write"}, 403},
		{"/api/capture/start", []string{"*:read", "services:write"}, 403},
		{"/api/capture/start", []string{"*:read", "firewall:write"}, 204},
		{"/api/device/scan", []string{"*:read", "firewall:write"}, 403},
		{"/api/device/nmap-scan", []string{"*:read", "firewall:write"}, 403},
		{"/api/device/nmap-scan", []string{"*:read", "discovery:write"}, 204},
		{"/api/conntrack/flush", []string{"*:read", "nac:write"}, 403},
		{"/api/conntrack/flush", []string{"*:write"}, 204},
		// Probes and diagnosis come with firewall, interfaces or routing.
		{"/api/probe", []string{"*:read", "nac:write"}, 403},
		{"/api/probe", []string{"*:read", "routing:write"}, 204},
		// Settings and break-glass need a permission for everything.
		{"/api/settings", []string{"*:read", "system:write"}, 403},
		{"/api/settings", []string{"*:write"}, 204},
		// Approving is for approvers, not operators (separation of duties).
		{"/api/pam/approve", []string{"*:read", "firewall:write", "access:write"}, 403},
		{"/api/pam/approve", []string{"*:read", "access:write"}, 204},
		// A host certificate makes clients trust a target by name: it takes
		// the right to change access resources (ADR 0036, DA6).
		{"/api/pam/ssh/host-cert", []string{"*:read"}, 403},
		{"/api/pam/ssh/host-cert", []string{"*:read", "firewall:write"}, 403},
		{"/api/pam/ssh/host-cert", []string{"*:read", "access:write"}, 204},
	}
	// Through a mux, as in the console: the route table is keyed by the
	// pattern the route is registered with.
	mux := http.NewServeMux()
	for _, c := range cases {
		if _, pat := mux.Handler(httptest.NewRequest("POST", c.path, nil)); pat == "" {
			mux.HandleFunc(c.path, s.protect(ok))
		}
	}
	for _, c := range cases {
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, signedIn(t, s, "POST", c.path, c.perms...))
		if w.Code != c.want {
			t.Errorf("POST %s with %v: %d, want %d (%s)", c.path, c.perms, w.Code, c.want, strings.TrimSpace(w.Body.String()))
		}
	}
}

func TestLiveDataIsFilteredByArea(t *testing.T) {
	s := &Server{}
	nacOnly := s.liveFilter(identity.Principal{Permissions: []string{"nac:read"}})
	if nacOnly == nil {
		t.Fatal("a nac reader sees all live data")
	}
	for _, key := range []string{"flows", "tcpdump", "wireguard", "audit", "devices", "firewall_log"} {
		if nacOnly(key) {
			t.Errorf("a nac reader sees %s", key)
		}
	}
	for _, key := range []string{"session", "uptime", "identities"} {
		if !nacOnly(key) {
			t.Errorf("a nac reader misses %s", key)
		}
	}
	// A reader of everything sees all but who did what (the audit part):
	// that is for administrators and auditors.
	reader := s.liveFilter(identity.Principal{Permissions: []string{"*:read"}})
	if reader == nil || reader("audit") || !reader("flows") || !reader("firewall_log") {
		t.Error("a reader of everything: all live data but the audit part")
	}
	for _, perms := range [][]string{{"*:write"}, {"*:read", "*:view.personal"}} {
		if s.liveFilter(identity.Principal{Permissions: perms}) != nil {
			t.Errorf("%v is filtered", perms)
		}
	}

	snap := map[string]any{"session": "s", "flows": []string{"10.0.0.1"}, "identities": []string{"alice"}}
	raw, err := filteredSnapshot(snap, nacOnly)
	if err != nil {
		t.Fatal(err)
	}
	var got map[string]any
	json.Unmarshal(raw, &got)
	if _, ok := got["flows"]; ok || got["session"] != "s" || got["identities"] == nil {
		t.Errorf("filtered snapshot: %s", raw)
	}

	// The stream sends each subscriber only its parts.
	h := &liveHub{subs: map[chan []byte]func(string) bool{}, parts: map[string]json.RawMessage{}}
	h.snapshot = func() any { return snap }
	h.modelRev = func() string { return "" }
	all := make(chan []byte, 2)
	nac := make(chan []byte, 2)
	h.subs[all], h.subs[nac] = nil, nacOnly
	h.pushLocked()
	if m := string(<-all); !strings.Contains(m, "10.0.0.1") {
		t.Errorf("full subscriber: %s", m)
	}
	if m := string(<-nac); strings.Contains(m, "10.0.0.1") || !strings.Contains(m, "alice") {
		t.Errorf("nac subscriber: %s", m)
	}
	if first := string(h.fullLocked(nacOnly)); strings.Contains(first, "10.0.0.1") {
		t.Errorf("first message to the nac subscriber: %s", first)
	}
}

// Every part of the snapshot belongs to an area or is the shell's own, so
// a new part cannot reach every session by being forgotten.
func TestEveryLivePartHasAnArea(t *testing.T) {
	typ := reflect.TypeOf(snapshot{})
	for i := range typ.NumField() {
		name, _, _ := strings.Cut(typ.Field(i).Tag.Get("json"), ",")
		if name == "" || name == "-" {
			continue
		}
		if _, ok := liveAreas[name]; !ok && !liveShared[name] {
			t.Errorf("snapshot part %q has no area in liveAreas and is not shared", name)
		}
	}
}

// A permission for one kind sees that kind's live parts (ADR Z1: live
// data per resource).
func TestLiveDataPerResource(t *testing.T) {
	s := &Server{}
	keep := s.liveFilter(identity.Principal{Permissions: []string{"firewall.nat_rule:view"}})
	if keep == nil || !keep("model_nat") || keep("model_rules") || keep("flows") {
		t.Errorf("a NAT rule reader: nat %v rules %v flows %v", keep("model_nat"), keep("model_rules"), keep("flows"))
	}
}

// A capture's packets are for those who may capture (need-to-know): a
// download takes the same right as starting a capture, not reading.
func TestCaptureDownloadNeedsTheCaptureRight(t *testing.T) {
	s := &Server{sessions: map[string]*sessionRecord{}, shared: &shared{sec: secrets.Store{Dir: t.TempDir()}}}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/tcpdump/download", s.protect(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusNoContent) }))
	for _, c := range []struct {
		perms []string
		want  int
	}{
		{[]string{"*:read"}, 403},
		{[]string{"*:read", "nac:write"}, 403},
		{[]string{"*:read", "interfaces:write@site:elsewhere"}, 403},
		{[]string{"*:read", "interfaces:write"}, 204},
		{[]string{"firewall:write"}, 204},
	} {
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, signedIn(t, s, "GET", "/api/tcpdump/download?id=td-001", c.perms...))
		if w.Code != c.want {
			t.Errorf("download with %v: %d, want %d (%s)", c.perms, w.Code, c.want, strings.TrimSpace(w.Body.String()))
		}
	}
}
