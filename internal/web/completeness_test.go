package web

import (
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/dateo/testudo/internal/testutil/golden"
)

// Completeness gates (docs/decisions/0027-test-architecture.md, T3): every page and
// wizard of the console has a browser spec, and every console route has a
// contract entry. What has none today is listed in docs/development/testing/*-missing.txt;
// the lists may only shrink: a new page or route without a spec or entry
// fails, and so does one listed although it has one now. -update rewrites
// the lists (for review).

const docs = "../../docs/development/testing/"

func readList(t *testing.T, name string) map[string]bool {
	t.Helper()
	out := map[string]bool{}
	b, err := os.ReadFile(docs + name)
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	for _, l := range strings.Split(string(b), "\n") {
		if l = strings.TrimSpace(l); l != "" && !strings.HasPrefix(l, "#") {
			out[l] = true
		}
	}
	return out
}

func gate(t *testing.T, what, file, header string, all []string, covered map[string]bool) {
	t.Helper()
	missing := readList(t, file)
	var now []string
	for _, x := range all {
		if !covered[x] {
			now = append(now, x)
		}
	}
	sort.Strings(now)
	if golden.Updating() {
		if err := os.WriteFile(docs+file, []byte(header+strings.Join(now, "\n")+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	known := map[string]bool{}
	for _, x := range all {
		known[x] = true
		if covered[x] && missing[x] {
			t.Errorf("%s %q has one now: remove it from docs/development/testing/%s", what, x, file)
		}
		if !covered[x] && !missing[x] {
			t.Errorf("%s %q has none: add it (or, after review, run with -update)", what, x)
		}
	}
	for x := range missing {
		if !known[x] {
			t.Errorf("docs/development/testing/%s lists %q, which no longer exists", file, x)
		}
	}
	t.Logf("%d of %d %ss covered", len(all)-len(now), len(all), what)
}

// pages are the console's panes, its object lists (objects/<plural>) and
// its wizards (wizard/<title>).
func consolePages(t *testing.T) []string {
	t.Helper()
	idx, err := os.ReadFile("assets/index.html")
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, m := range regexp.MustCompile(`data-pane="([^"]+)"`).FindAllStringSubmatch(string(idx), -1) {
		seen[m[1]] = true
	}
	wiz, err := os.ReadFile("assets/wizards.js")
	if err != nil {
		t.Fatal(err)
	}
	if i := strings.Index(string(wiz), "const WIZARDS = ["); i >= 0 {
		block := string(wiz)[i:]
		block = block[:strings.Index(block, "\n];")]
		for _, m := range regexp.MustCompile(`title: '([^']+)'`).FindAllStringSubmatch(block, -1) {
			seen["wizard/"+m[1]] = true
		}
	}
	// Every kind's list (#/<plural>), from the model's registrations.
	kinds, _ := filepath.Glob("../model/*.go")
	for _, f := range kinds {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		b, _ := os.ReadFile(f)
		for _, m := range regexp.MustCompile(`register\("([a-z0-9-]+)"`).FindAllStringSubmatch(string(b), -1) {
			seen["objects/"+m[1]] = true
		}
	}
	var out []string
	for p := range seen {
		out = append(out, p)
	}
	sort.Strings(out)
	return out
}

// specPages are the pages the specs say they cover ("// pages: a, b").
func specPages(t *testing.T) map[string]bool {
	t.Helper()
	out := map[string]bool{}
	_ = filepath.WalkDir("../../tests/e2e", func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() && d.Name() == "node_modules" {
			return filepath.SkipDir
		}
		if d.IsDir() || !strings.HasSuffix(p, ".spec.mjs") {
			return nil
		}
		b, _ := os.ReadFile(p)
		for _, m := range regexp.MustCompile(`(?m)^// pages: (.+)$`).FindAllStringSubmatch(string(b), -1) {
			for _, x := range strings.Split(m[1], ",") {
				out[strings.TrimSpace(x)] = true
			}
		}
		return nil
	})
	return out
}

func TestEveryPageHasASpec(t *testing.T) {
	gate(t, "page", "pages-missing.txt", "# Pages and wizards without a browser spec (tests/e2e, \"// pages:\").\n# This list may only shrink (internal/web/completeness_test.go).\n",
		consolePages(t), specPages(t))
}

// consoleRoutes are the routes the console's own mux registers (the
// configuration API's are checked in internal/confapi).
func consoleRoutes(t *testing.T) []string {
	t.Helper()
	seen := map[string]bool{}
	files, _ := filepath.Glob("*.go")
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		b, _ := os.ReadFile(f)
		for _, m := range regexp.MustCompile(`mux\.HandleFunc\("([^"]+)"`).FindAllStringSubmatch(string(b), -1) {
			seen[m[1]] = true
		}
	}
	var out []string
	for r := range seen {
		out = append(out, r)
	}
	sort.Strings(out)
	return out
}

// consoleContract lists the console routes whose permissions a test
// checks, by the test that does.
var consoleContract = map[string]string{
	"/api/capture/start":           "TestOperationalRoutesNeedTheirArea",
	"/api/tcpdump/start":           "TestOperationalRoutesNeedTheirArea",
	"/api/tcpdump/remove":          "TestOperationalRoutesNeedTheirArea",
	"GET /api/tcpdump/download":    "TestCaptureDownloadNeedsTheCaptureRight",
	"/api/device/scan":             "TestOperationalRoutesNeedTheirArea",
	"/api/device/nmap-scan":        "TestOperationalRoutesNeedTheirArea",
	"/api/conntrack/flush":         "TestOperationalRoutesNeedTheirArea",
	"/api/snapshot":                "TestLiveDataIsFilteredByArea",
	"/api/live":                    "TestLiveDataIsFilteredByArea",
	"POST /api/test/live-push":     "TestTestHooksPushLiveData",
	"/api/probe":                   "TestOperationalRoutesNeedTheirArea",
	"/api/pam/ssh/host-cert":       "TestOperationalRoutesNeedTheirArea",
	"GET /api/devices/{id}":        "TestDeviceDetailNeedsDiscoveryAndHidesPersonalData",
	"POST /api/test/observe":       "tests/e2e/specs/devices.spec.mjs",
	"GET /api/test/portal-preview": "TestPortalPreviews",
	"GET /api/devices/suggestions": "TestDeviceSuggestionsView",
	"GET /api/flows/external":      "TestExternalFlowsNeedFlowView",
	"GET /api/wifi/roaming":        "TestWiFiRoamingNeedsInterfacesView",
	// A session that has to set up its second factor (mfa.go).
	"/api/me/totp/confirm": "tests/e2e/specs/sign-in-mfa.spec.mjs",
	// Open to everyone; the setup code itself only over the control socket.
	"/api/setup": "TestSetupCodeEndToEnd",
	// The captive portal's device set-up (portal_onboard.go): a grant
	// bound to device and portal, a file handed out once.
	"POST /portal/onboard":           "TestPortalOnboardGrant",
	"GET /portal/onboard/file/{tok}": "TestPortalOnboardFile",
	"GET /portal/onboard/server.crt": "TestPortalOnboardRoutesClosed",
}

func TestEveryConsoleRouteHasAContractEntry(t *testing.T) {
	covered := map[string]bool{}
	for r := range consoleContract {
		covered[r] = true
	}
	// TestEveryConsoleRouteChecksItsPermission takes every route of the
	// route table and every open route through the real mux.
	for r := range routeNeeds {
		covered[r] = true
	}
	for r := range publicRoutes {
		covered[r] = true
	}
	for r := range portalRoutes {
		covered[r] = true
	}
	gate(t, "console route", "console-routes-missing.txt", "# Console routes without a contract entry (internal/web/completeness_test.go).\n# This list may only shrink.\n",
		consoleRoutes(t), covered)
}

// Every protected console route says what it needs (routeneeds.go): a
// route without an entry would be refused to everyone.
func TestEveryProtectedRouteIsInTheRouteTable(t *testing.T) {
	files, _ := filepath.Glob("*.go")
	n := 0
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		b, _ := os.ReadFile(f)
		for _, m := range regexp.MustCompile(`mux\.HandleFunc\("([^"]+)", s\.protect(Wall)?\(`).FindAllStringSubmatch(string(b), -1) {
			n++
			if _, ok := routeNeeds[m[1]]; !ok {
				t.Errorf("%s: route %q has no entry in routeNeeds", f, m[1])
			}
		}
	}
	if n < 50 {
		t.Fatalf("found only %d protected routes", n)
	}
}
