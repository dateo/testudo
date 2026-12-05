package web

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/dateo/testudo/internal/secrets"
)

// TestWiFiRoamingNeedsInterfacesView: a roaming group's members and the
// clients that moved are for who may see the interfaces, nobody else.
func TestWiFiRoamingNeedsInterfacesView(t *testing.T) {
	s := &Server{sessions: map[string]*sessionRecord{}, shared: &shared{sec: secrets.Store{Dir: t.TempDir()}}}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/wifi/roaming", s.protect(s.handleWiFiRoaming))
	for perms, want := range map[string]int{"discovery:read": 403, "firewall:read": 403, "interfaces:read": 200} {
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, signedIn(t, s, "GET", "/api/wifi/roaming", perms))
		if w.Code != want {
			t.Errorf("%s: %d, want %d", perms, w.Code, want)
		}
		if want == 200 && w.Body.String() != "[]\n" && w.Body.String() != "[]" {
			t.Errorf("without an engine: %q", w.Body.String())
		}
	}
}
