package web

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// A sign-in posted by another site is refused before any password or setup
// code is looked at: it would sign the browser in to the other site's
// choice of account.
func TestLoginRefusesCrossSitePost(t *testing.T) {
	s := &Server{}
	for _, c := range []struct {
		name    string
		headers map[string]string
	}{
		{"foreign Origin", map[string]string{"Origin": "https://evil.example"}},
		{"cross-site fetch", map[string]string{"Sec-Fetch-Site": "cross-site"}},
		{"same-site sibling", map[string]string{"Sec-Fetch-Site": "same-site"}},
	} {
		for _, step := range []string{"", "code", "setup"} {
			r := httptest.NewRequest(http.MethodPost, "http://testudo.lan/login",
				strings.NewReader("username=ada&password=x&setup_code=y&step="+step))
			r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			for k, v := range c.headers {
				r.Header.Set(k, v)
			}
			w := httptest.NewRecorder()
			s.handleLogin(w, r)
			if w.Code != http.StatusForbidden {
				t.Errorf("%s, step %q: status %d, want 403", c.name, step, w.Code)
			}
			for _, sc := range w.Result().Cookies() {
				if sc.Name == sessionCookieName {
					t.Errorf("%s, step %q: a session cookie was set", c.name, step)
				}
			}
		}
	}
}
