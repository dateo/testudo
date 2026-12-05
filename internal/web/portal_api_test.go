package web

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/dateo/testudo/internal/model"
)

// TestPortalAPI: the captive-portal API (RFC 8908) of a closed portal
// answers 503; an open one tells a device that has not signed in that it
// is held, as captive+json that is not cached, and says nothing else
// about the portal or other devices.
func TestPortalAPI(t *testing.T) {
	s := permServer(t)
	st := s.Engine.ConfigStore()
	ctx := context.Background()
	zone, err := st.Create(ctx, "test", &model.Zone{Meta: model.Meta{ID: "00000000-0000-4000-8000-000000000001", Name: "guest"}, DefaultAction: "drop"})
	if err != nil {
		t.Fatal(err)
	}
	mk := func(id, name string, on bool) {
		t.Helper()
		if _, err := st.Create(ctx, "test", &model.CaptivePortal{Meta: model.Meta{ID: id, Name: name}, Enabled: on,
			Zones: []model.Ref[model.Zone]{{ID: zone.GetMeta().ID}}, Methods: []string{"terms"}, Terms: "be kind"}); err != nil {
			t.Fatal(err)
		}
	}
	const open, closed = "00000000-0000-4000-8000-000000000002", "00000000-0000-4000-8000-000000000003"
	mk(open, "lobby", true)
	mk(closed, "shut", false)

	call := func(id string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		r := httptest.NewRequest(http.MethodGet, "/portal/api", nil)
		r.RemoteAddr = "10.0.60.5:40000"
		s.portalAPI(id)(w, r)
		return w
	}
	for _, id := range []string{closed, "00000000-0000-4000-8000-000000000099"} {
		if w := call(id); w.Code != http.StatusServiceUnavailable {
			t.Errorf("portal %s: %d, want 503", id, w.Code)
		}
	}
	w := call(open)
	if w.Code != 200 || w.Header().Get("Content-Type") != "application/captive+json" || w.Header().Get("Cache-Control") != "private, no-store" {
		t.Fatalf("open portal: %d %v", w.Code, w.Header())
	}
	var ans map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &ans); err != nil {
		t.Fatal(err)
	}
	if ans["captive"] != true {
		t.Errorf("a device that has not signed in: %v", ans)
	}
	for k := range ans {
		if k != "captive" && k != "user-portal-url" {
			t.Errorf("the answer says %s to a device that has not signed in", k)
		}
	}
}
