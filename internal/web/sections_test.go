package web

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

// TestSectionsHavePanes: every sidebar entry, every section a kind's list
// belongs to (config.js PANE) and every section with live views
// (LIVE_VIEWS) has its pane in index.html. Without one the entry hides
// itself, the section gets no tab bar and its lists do not open.
func TestSectionsHavePanes(t *testing.T) {
	html, err := os.ReadFile("assets/index.html")
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := os.ReadFile("assets/config.js")
	if err != nil {
		t.Fatal(err)
	}
	panes := map[string]bool{}
	for _, m := range regexp.MustCompile(`data-pane="([^"]+)"`).FindAllStringSubmatch(string(html), -1) {
		panes[m[1]] = true
	}
	block := func(start, end string) string {
		s := string(cfg)
		i := strings.Index(s, start)
		if i < 0 {
			t.Fatalf("config.js has no %q", start)
		}
		j := strings.Index(s[i:], end)
		return s[i : i+j]
	}
	need := map[string]string{}
	for _, m := range regexp.MustCompile(`class="nav-item[^"]*" data-tab="([^"]+)"`).FindAllStringSubmatch(string(html), -1) {
		need[m[1]] = "the sidebar entry"
	}
	for _, m := range regexp.MustCompile(`:\s*'([a-z0-9-]+)'`).FindAllStringSubmatch(block("const PANE = {", "};"), -1) {
		need[m[1]] = "a kind's section (PANE)"
	}
	for _, m := range regexp.MustCompile(`(?m)^  '?([a-z0-9-]+)'?: \{`).FindAllStringSubmatch(block("const LIVE_VIEWS = {", "\n};"), -1) {
		need[m[1]] = "a section with live views (LIVE_VIEWS)"
	}
	for name, why := range need {
		if !panes[name] {
			t.Errorf("%s %q has no <section data-pane=%q> in index.html", why, name, name)
		}
	}
}
