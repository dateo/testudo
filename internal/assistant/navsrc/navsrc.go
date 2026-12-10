// Package navsrc reads the console's navigation from index.html and
// config.js; navgen writes it to nav.json and a test checks it is current.
package navsrc

import (
	"fmt"
	"html"
	"regexp"
	"strings"
)

// Nav is the console's navigation.
type Nav struct {
	Sections []Section         `json:"sections"`
	Pane     map[string]string `json:"pane"`
	Views    []View            `json:"views"`
	Extras   []Extra           `json:"extras"`
	Moved    map[string]string `json:"moved"`
}

// Section is a sidebar entry.
type Section struct {
	Tab   string `json:"tab"`
	Title string `json:"title"`
	Group string `json:"group"`
	Route string `json:"route"`
}

// View is a live view among a section's tabs: before or after its kinds.
type View struct {
	Section string `json:"section"`
	Pane    string `json:"pane"`
	Label   string `json:"label"`
	After   bool   `json:"after,omitempty"`
}

// Extra is a tab config.js adds to a section beside its kinds.
type Extra struct {
	Section string `json:"section"`
	Plural  string `json:"plural"`
	Label   string `json:"label"`
	First   bool   `json:"first,omitempty"`
}

var (
	groupRe = regexp.MustCompile(`<div class="nav-group-label[^"]*">([^<]+)</div>`)
	itemRe  = regexp.MustCompile(`<a class="nav-item[^"]*"[^>]*data-tab="([\w-]+)" href="([^"]+)"[^>]*>.*?<span class="t">([^<]+)</span>`)
	pairRe  = regexp.MustCompile(`([\w]+|'[^']+'): '([^']+)'`)
	viewRe  = regexp.MustCompile(`^\s*([\w]+): \{(.*)\},?\s*(//.*)?$`)
	tabRe   = regexp.MustCompile(`\['([^']+)', '([^']+)'\]`)
	extraRe = regexp.MustCompile(`\{ plural: '([\w-]+)', label: '([^']+)' \}`)
	byPane  = regexp.MustCompile(`byPane\.(\w+)`)
	// add('<section>', [areas], 'push'|'unshift', { plural, label }…): the
	// extra tabs a role may open.
	addRe = regexp.MustCompile(`\badd\('(\w+)', \[[^\]]*\], '(push|unshift)'`)
)

// Generate reads the console's two files.
func Generate(indexHTML, configJS string) (*Nav, error) {
	n := &Nav{Pane: map[string]string{}, Moved: map[string]string{}}
	group := ""
	for _, line := range strings.Split(indexHTML, "\n") {
		if strings.Contains(line, `class="nav-group nav-top"`) {
			group = ""
		}
		if m := groupRe.FindStringSubmatch(line); m != nil {
			group = html.UnescapeString(strings.TrimSpace(m[1]))
		}
		if m := itemRe.FindStringSubmatch(line); m != nil {
			n.Sections = append(n.Sections, Section{Tab: m[1], Route: m[2], Title: html.UnescapeString(strings.TrimSpace(m[3])), Group: group})
		}
	}
	if len(n.Sections) < 20 {
		return nil, fmt.Errorf("index.html: %d sidebar entries; the pattern no longer fits", len(n.Sections))
	}
	block := func(name string) ([]string, error) {
		lines := strings.Split(configJS, "\n")
		for i, l := range lines {
			if strings.HasPrefix(l, "const "+name+" = {") {
				for j := i + 1; j < len(lines); j++ {
					if strings.HasPrefix(lines[j], "};") {
						return lines[i+1 : j], nil
					}
				}
			}
		}
		return nil, fmt.Errorf("config.js: no const %s", name)
	}
	pane, err := block("PANE")
	if err != nil {
		return nil, err
	}
	for _, l := range pane {
		for _, m := range pairRe.FindAllStringSubmatch(stripComment(l), -1) {
			n.Pane[strings.Trim(m[1], "'")] = m[2]
		}
	}
	views, err := block("LIVE_VIEWS")
	if err != nil {
		return nil, err
	}
	for _, l := range views {
		m := viewRe.FindStringSubmatch(l)
		if m == nil {
			continue
		}
		before, after, _ := strings.Cut(m[2], "after:")
		for _, t := range tabRe.FindAllStringSubmatch(before, -1) {
			n.Views = append(n.Views, View{Section: m[1], Pane: t[1], Label: t[2]})
		}
		for _, t := range tabRe.FindAllStringSubmatch(after, -1) {
			n.Views = append(n.Views, View{Section: m[1], Pane: t[1], Label: t[2], After: true})
		}
	}
	moved, err := block("MOVED")
	if err != nil {
		return nil, err
	}
	for _, l := range moved {
		for _, m := range pairRe.FindAllStringSubmatch(stripComment(l), -1) {
			n.Moved[strings.Trim(m[1], "'")] = m[2]
		}
	}
	// The extra tabs buildBars adds: byPane.<section> … { plural, label }.
	start := strings.Index(configJS, "function buildBars()")
	if start < 0 {
		return nil, fmt.Errorf("config.js: no buildBars")
	}
	end := strings.Index(configJS[start:], "const sections")
	if end < 0 {
		return nil, fmt.Errorf("config.js: buildBars changed shape")
	}
	for _, l := range strings.Split(configJS[start:start+end], "\n") {
		sec := byPane.FindStringSubmatch(l)
		first := strings.Contains(l, ".unshift(")
		if a := addRe.FindStringSubmatch(l); a != nil {
			sec, first = a[:2], a[2] == "unshift"
		}
		if sec == nil {
			continue
		}
		for _, m := range extraRe.FindAllStringSubmatch(l, -1) {
			n.Extras = append(n.Extras, Extra{Section: sec[1], Plural: m[1], Label: m[2], First: first})
		}
	}
	if len(n.Pane) < 30 || len(n.Views) < 20 || len(n.Extras) < 5 {
		return nil, fmt.Errorf("config.js: %d kinds, %d live views, %d extra tabs; a pattern no longer fits", len(n.Pane), len(n.Views), len(n.Extras))
	}
	return n, nil
}

func stripComment(l string) string {
	if i := strings.Index(l, "//"); i >= 0 {
		return l[:i]
	}
	return l
}
