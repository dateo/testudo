package web

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/noahzmr/testudo/internal/model/schema"
)

// The console's design lints (docs/development/design-system/Review-gate.md, "Automated"):
// tokens only, Lucide icons from the catalogue, Vocabulary and Taste in
// user-visible strings. Files written before the design guide still break
// these rules; their counts are frozen in lint_baseline.json and may only
// go down (a lower count passes and asks for the baseline to be lowered).
// Files not in the baseline must be clean. Run with -update-lint-baseline
// after a clean-up to write the new counts.

var updateLintBaseline = os.Getenv("TESTUDO_UPDATE_LINT_BASELINE") != ""

type lintRule struct {
	name  string
	files string // "css", "js", "html", "text" (js + html strings)
	re    *regexp.Regexp
}

var lintRules = []lintRule{
	// Tokens: no raw colours, radii, shadows, font sizes or durations.
	{"raw-colour", "css", regexp.MustCompile(`#[0-9a-fA-F]{3,8}\b|\brgba?\(|\bhsla?\(`)},
	{"raw-font-size", "css", regexp.MustCompile(`font-size:\s*[0-9.]+(px|rem|em)|font:\s*[^;]*?\b[0-9.]+px`)},
	{"raw-radius", "css", regexp.MustCompile(`border-radius:\s*[1-9][0-9.]*px`)},
	// A shadow names its token, or only token sizes (a zero offset is no
	// design value): any pixel size in a box-shadow is raw.
	{"raw-shadow", "css", regexp.MustCompile(`box-shadow:[^;]*?(?:^|[\s(,])-?[0-9.]*[1-9][0-9.]*(?:px|rem|em)?(?:[\s,;)]|$)`)},
	{"raw-duration", "css", regexp.MustCompile(`transition[a-z-]*:[^;]*\b(?:0?\.[0-9]+|[1-9][0-9.]*)m?s\b`)},
	{"transition-all", "css", regexp.MustCompile(`transition:\s*all\b`)},
	{"condensed-face", "css", regexp.MustCompile(`(?i)condensed`)},
	// Icons: Lucide from the sprite, no hand-drawn or emoji icons.
	{"inline-icon", "html", regexp.MustCompile(`<symbol\b|<svg[^>]*viewBox="0 0 24 24"`)},
	{"emoji", "text", regexp.MustCompile(`[\x{2600}-\x{27BF}\x{1F300}-\x{1FAFF}]`)},
	// Vocabulary: kernel terms stay out of labels and messages.
	{"vocabulary", "text", regexp.MustCompile(`(?i)\b(nftables|conntrack|nf_conntrack\w*|kernel|masquerade|netlink|eBPF|daemon|in sync|in effect)\b`)},
	// Taste: banned words and punctuation.
	{"taste-words", "text", regexp.MustCompile(`(?i)\b(elevate|unlock|unleash|empower|seamless|effortless|robust|powerful|cutting-edge|next-generation|world-class|best-in-class|state-of-the-art|leverage|synergy|delve|oops|something went wrong)\b`)},
	{"taste-punct", "text", regexp.MustCompile(`—|&mdash;|\.\.\.[^.\]]|[a-z]!\s*$`)},
	{"confirm-dialog", "js", regexp.MustCompile(`window\.confirm\(|[=(!&|?:,;{]\s*confirm\(|(?m)^\s*confirm\(`)}, // native confirm(); Feedback.confirm is the console's
}

// Files that may use kernel terms: the raw views (System › Diagnostics).
var vocabularyAllowed = map[string]bool{"diagnose.js": true}

// jsStrings matches string literals; text pieces are what users can read.
var jsStrings = regexp.MustCompile("'(?:[^'\\\\\\n]|\\\\.)*'|\"(?:[^\"\\\\\\n]|\\\\.)*\"|`(?:[^`\\\\]|\\\\.)*`")
var looksLikeText = regexp.MustCompile(`[A-Za-z]{3,} [A-Za-z]`)
var htmlTag = regexp.MustCompile(`<[^>]*>`)

func lintCount(name, body string) map[string]int {
	ext := filepath.Ext(name)
	counts := map[string]int{}
	var text []string
	switch ext {
	case ".js":
		for line := range strings.SplitSeq(body, "\n") {
			if t := strings.TrimSpace(line); strings.HasPrefix(t, "//") || strings.HasPrefix(t, "*") {
				continue
			}
			for _, s := range jsStrings.FindAllString(line, -1) {
				if looksLikeText.MatchString(s) {
					text = append(text, s)
				}
			}
		}
	case ".html":
		noScript := regexp.MustCompile(`(?s)<style.*?</style>|<script.*?</script>|<!--.*?-->`).ReplaceAllString(body, "")
		for line := range strings.SplitSeq(noScript, "\n") {
			text = append(text, htmlTag.ReplaceAllString(line, " "))
		}
	}
	for _, r := range lintRules {
		var n int
		switch r.files {
		case "css":
			if ext == ".css" {
				n = len(r.re.FindAllString(regexp.MustCompile(`(?s)/\*.*?\*/`).ReplaceAllString(body, ""), -1))
			}
		case "js":
			if ext == ".js" {
				n = len(r.re.FindAllString(body, -1))
			}
		case "html":
			if ext == ".html" || ext == ".js" {
				n = len(r.re.FindAllString(body, -1))
			}
		case "text":
			if r.name == "vocabulary" && vocabularyAllowed[filepath.Base(name)] {
				continue
			}
			for _, t := range text {
				n += len(r.re.FindAllString(t, -1))
			}
		}
		if n > 0 {
			counts[r.name] = n
		}
	}
	return counts
}

// lintFiles are the console's own pages, styles and scripts below
// assets/ (vendored files, fonts and brand files left out), as paths
// relative to assets/.
func lintFiles(t *testing.T) []string {
	var out []string
	err := fs.WalkDir(assetsFS, "assets", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel := strings.TrimPrefix(p, "assets/")
		if d.IsDir() {
			if rel == "vendor" || rel == "fonts" || rel == "brand" {
				return fs.SkipDir
			}
			return nil
		}
		if strings.HasSuffix(rel, ".css") || strings.HasSuffix(rel, ".js") || strings.HasSuffix(rel, ".html") {
			out = append(out, rel)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func TestDesignLints(t *testing.T) {
	got := map[string]map[string]int{}
	for _, n := range lintFiles(t) {
		if n == "tokens.css" {
			continue
		}
		b, err := assetsFS.ReadFile("assets/" + n)
		if err != nil {
			t.Fatal(err)
		}
		if c := lintCount(n, string(b)); len(c) > 0 {
			got[n] = c
		}
	}
	if updateLintBaseline {
		out, _ := json.MarshalIndent(got, "", "  ")
		if err := os.WriteFile("lint_baseline.json", append(out, '\n'), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	var base map[string]map[string]int
	if b, err := os.ReadFile("lint_baseline.json"); err == nil {
		if err := json.Unmarshal(b, &base); err != nil {
			t.Fatal(err)
		}
	}
	var worse, better []string
	for f, c := range got {
		for rule, n := range c {
			if allowed := base[f][rule]; n > allowed {
				worse = append(worse, fmt.Sprintf("%s: %s %d (allowed %d)", f, rule, n, allowed))
			} else if n < allowed {
				better = append(better, fmt.Sprintf("%s: %s %d < %d", f, rule, n, allowed))
			}
		}
	}
	for f, c := range base {
		for rule, allowed := range c {
			if got[f][rule] == 0 && allowed > 0 {
				better = append(better, fmt.Sprintf("%s: %s 0 < %d", f, rule, allowed))
			}
		}
	}
	sort.Strings(worse)
	sort.Strings(better)
	if len(better) > 0 {
		t.Logf("lower lint_baseline.json (TESTUDO_UPDATE_LINT_BASELINE=1 go test -run TestDesignLints ./internal/web/):\n  %s", strings.Join(better, "\n  "))
	}
	if len(worse) > 0 {
		t.Fatalf("design lints (docs/development/design-system/Review-gate.md):\n  %s", strings.Join(worse, "\n  "))
	}
}

// TestIconsInCatalogue: every sprite reference names an icon of the
// sprite's list (assets/vendor/lucide/icons.txt).
func TestIconsInCatalogue(t *testing.T) {
	list, err := assetsFS.ReadFile("assets/vendor/lucide/icons.txt")
	if err != nil {
		t.Fatal(err)
	}
	known := map[string]bool{}
	for l := range strings.SplitSeq(string(list), "\n") {
		if i := strings.IndexByte(l, '#'); i >= 0 {
			l = l[:i]
		}
		if l = strings.TrimSpace(l); l != "" {
			known[l] = true
		}
	}
	// The model's next actions name icons too (ui.json "actions").
	var ui struct {
		Forms []struct {
			Kind    string
			Actions []struct{ Icon string }
		}
	}
	if err := json.Unmarshal(schema.UIJSON, &ui); err != nil {
		t.Fatal(err)
	}
	for _, f := range ui.Forms {
		for _, a := range f.Actions {
			if !known[a.Icon] {
				t.Errorf("ui.json: %s action icon %q is not in assets/vendor/lucide/icons.txt", f.Kind, a.Icon)
			}
		}
	}
	sprite, _ := assetsFS.ReadFile("assets/vendor/lucide/sprite.svg")
	for n := range known {
		if !strings.Contains(string(sprite), `<symbol id="`+n+`"`) {
			t.Errorf("icons.txt lists %q but sprite.svg lacks it: run scripts/lucide-sprite.mjs", n)
		}
	}
	ref := regexp.MustCompile(`sprite\.svg#([a-z0-9-]+)|\bicon\(\s*'([a-z0-9-]+)'`)
	for _, f := range lintFiles(t) {
		b, _ := assetsFS.ReadFile("assets/" + f)
		for _, m := range ref.FindAllStringSubmatch(string(b), -1) {
			n := m[1] + m[2]
			if !known[n] {
				t.Errorf("%s uses icon %q, not in assets/vendor/lucide/icons.txt", f, n)
			}
		}
	}
}

// TestNoShadowedGlobals: a script that declares history, location,
// document or navigator and also uses the browser's object by that name
// calls its own declaration instead (netdev-pages.js's History tab was
// "function history", and every replaceState of the device pages threw).
func TestNoShadowedGlobals(t *testing.T) {
	files, err := filepath.Glob("assets/*.js")
	if err != nil {
		t.Fatal(err)
	}
	decl := regexp.MustCompile(`(?m)(?:function|const|let|var)\s+(history|location|document|navigator)\b`)
	for _, f := range files {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range decl.FindAllStringSubmatch(string(raw), -1) {
			use := regexp.MustCompile(`(?:^|[^.\w$])` + m[1] + `\.\w`)
			if use.MatchString(string(raw)) {
				t.Errorf("%s declares %s and uses the browser's %s: rename the declaration (or write window.%s)", f, m[1], m[1], m[1])
			}
		}
	}
}
