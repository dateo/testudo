package docgen

import (
	"html"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// Every entry of the console's navigation and every wizard has a Feature
// concept (prompt 18, step 2.5): its title is the entry's label, or
// "Wizard: " and the wizard's title.

var navRe = regexp.MustCompile(`data-tab="[^"]+"[^>]*href="[^"]+"[^>]*>(?:\s*<[^>]+>)*\s*([^<]+)`)
var wizardRe = regexp.MustCompile(`\{ title: '([^']+)', text:`)

// consoleFeatures are the titles the console's navigation and wizards need.
func consoleFeatures(repo string) ([]string, error) {
	idx, err := os.ReadFile(filepath.Join(repo, "internal/web/assets/index.html"))
	if err != nil {
		return nil, err
	}
	nav := string(idx)
	if i := strings.Index(nav, "sidebar-nav"); i >= 0 {
		nav = nav[i:]
		if j := strings.Index(nav, "</nav>"); j > 0 {
			nav = nav[:j]
		}
	}
	var out []string
	for _, m := range navRe.FindAllStringSubmatch(nav, -1) {
		out = append(out, html.UnescapeString(strings.TrimSpace(m[1])))
	}
	wz, err := os.ReadFile(filepath.Join(repo, "internal/web/assets/wizards.js"))
	if err != nil {
		return nil, err
	}
	for _, m := range wizardRe.FindAllStringSubmatch(string(wz), -1) {
		out = append(out, "Wizard: "+m[1])
	}
	return out, nil
}

// missingFeatures are the navigation entries and wizards without a Feature
// concept of that title.
func missingFeatures(repo string, cs []Concept) ([]string, error) {
	need, err := consoleFeatures(repo)
	if err != nil {
		return nil, err
	}
	have := map[string]bool{}
	for _, c := range cs {
		if c.Type == "Feature" {
			have[c.Title] = true
		}
	}
	var out []string
	for _, n := range need {
		if !have[n] {
			out = append(out, n)
		}
	}
	return out, nil
}
