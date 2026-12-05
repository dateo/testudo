package web

import "net/http"

// portalPreviews are the captive portal's pages with made-up data, for
// the user guides' pictures (scripts/docs-demo): the portal itself answers
// only on a guest network, which the isolated demo console has none of.
// Only with --test-hooks, which a release build refuses.
var portalPreviews = map[string]portalView{
	"sign-in": {Title: "Brightwater guest Wi-Fi", Terms: "Use the network lawfully and fairly.", Vouchers: true, Directory: true, OIDC: "Brightwater ID"},
	"set-up": {Title: "Brightwater guest Wi-Fi", Directory: true, SignedIn: true, User: "alice.berg", Until: "Sat 18:00",
		Notice:  "You are online in a moment.",
		Onboard: &portalOnboardView{Token: "preview", SSID: "Brightwater", Apple: true, Android: true, Page: "https://wifi.corp.example:8009/"}},
	"android": {Title: "Brightwater guest Wi-Fi", Platform: "android",
		Android: &portalAndroidView{SSID: "Brightwater", File: "/api/test/portal-preview?page=android", Password: "Qm7xK2pV9cRt4wLz",
			Domain: "radius.corp.example", Identity: "alice.berg"}},
	"signed-in": {Title: "Brightwater guest Wi-Fi", Vouchers: true, Directory: true, SignedIn: true, User: "alice.berg", Until: "Sat 18:00",
		SetupSSID: "Brightwater"},
}

// handleTestPortalPreview shows one portal page: ?page=sign-in, set-up,
// android or signed-in.
func (s *Server) handleTestPortalPreview(w http.ResponseWriter, r *http.Request) {
	v, ok := portalPreviews[r.URL.Query().Get("page")]
	if !ok {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Security-Policy", portalCSP)
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_ = portalTmpl.Execute(w, v)
}
