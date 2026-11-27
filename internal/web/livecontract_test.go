package web

import (
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
)

// The live-update contract (docs/decisions/0028-ui-state.md, U2 and U3): live
// data and model changes update what a view shows in place; only
// navigation draws a view again. These tests read the console's scripts.

func consoleScripts(t *testing.T) map[string]string {
	t.Helper()
	files, err := filepath.Glob("assets/*.js")
	if err != nil {
		t.Fatal(err)
	}
	more, _ := filepath.Glob("assets/components/*.js")
	out := map[string]string{}
	for _, f := range append(files, more...) {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		out[filepath.Base(f)] = string(b)
	}
	return out
}

var routeCall = regexp.MustCompile(`(^|[^.\w])route\(`)

// Every call of route() is navigation or the operator's own action, and
// says which with a "// nav:" comment on its line or the line above.
func TestOnlyNavigationDrawsAViewAgain(t *testing.T) {
	var marked []string
	for name, src := range consoleScripts(t) {
		lines := strings.Split(src, "\n")
		for i, line := range lines {
			code, _, _ := strings.Cut(line, "//")
			if !routeCall.MatchString(code) || strings.Contains(code, "function route(") {
				continue
			}
			why := ""
			if _, c, ok := strings.Cut(line, "// nav:"); ok {
				why = c
			} else if i > 0 {
				if _, c, ok := strings.Cut(lines[i-1], "// nav:"); ok {
					why = c
				}
			}
			if strings.TrimSpace(why) == "" {
				t.Errorf("%s:%d calls route() without a \"// nav:\" reason: live data and model changes must not draw a view again", name, i+1)
				continue
			}
			marked = append(marked, name+": "+strings.TrimSpace(why))
		}
	}
	sort.Strings(marked)
	t.Logf("route() called for navigation (%d):\n  %s", len(marked), strings.Join(marked, "\n  "))
}

// body returns the text of the function literal or block that starts at
// the first "{" at or after i.
func body(src string, i int) string {
	start := strings.IndexByte(src[i:], '{')
	if start < 0 {
		return ""
	}
	start += i
	depth := 0
	for j := start; j < len(src); j++ {
		switch src[j] {
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				return src[start : j+1]
			}
		}
	}
	return src[start:]
}

// What a live subscriber or a model-change handler must not do: draw the
// view again, empty a container, or set markup. An exception names its
// reason with "// live-contract:" on the line.
var redraws = regexp.MustCompile(`(^|[^.\w])route\(|\.replaceChildren\(|\.innerHTML\s*=|\bmount\(|\bfill\(\s*main\b`)

func TestLiveHandlersUpdateInPlace(t *testing.T) {
	type site struct{ file, what string }
	var checked []site
	var allowed []string
	for name, src := range consoleScripts(t) {
		var bodies []site
		for _, m := range regexp.MustCompile(`onLive\(`).FindAllStringIndex(src, -1) {
			bodies = append(bodies, site{name, body(src, m[1])})
		}
		for _, fn := range []string{"function onChange(", "function refreshShown(", "es.addEventListener('apply'"} {
			if i := strings.Index(src, fn); i >= 0 {
				bodies = append(bodies, site{name, body(src, i+len(fn))})
			}
		}
		for _, b := range bodies {
			checked = append(checked, b)
			for _, line := range strings.Split(b.what, "\n") {
				if !redraws.MatchString(line) {
					continue
				}
				if _, why, ok := strings.Cut(line, "// live-contract:"); ok && strings.TrimSpace(why) != "" {
					allowed = append(allowed, name+": "+strings.TrimSpace(why))
					continue
				}
				if _, why, ok := strings.Cut(line, "// nav:"); ok && strings.TrimSpace(why) != "" {
					continue
				}
				t.Errorf("%s: a live or change handler redraws: %s", name, strings.TrimSpace(line))
			}
		}
	}
	if len(checked) < 8 {
		t.Fatalf("found only %d live and change handlers; the test no longer sees them", len(checked))
	}
	sort.Strings(allowed)
	t.Logf("%d handlers checked; exceptions (%d):\n  %s", len(checked), len(allowed), strings.Join(allowed, "\n  "))
}
