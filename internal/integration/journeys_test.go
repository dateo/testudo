// Package integration holds the gate of docs/integration/journeys.md:
// every journey names a test, and every test it names exists.
package integration

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

const root = "../.."

// journeyRow is a row of the summary table.
type journeyRow struct{ id, state, tests string }

func journeyRows(t *testing.T) []journeyRow {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(root, "docs/integration/journeys.md"))
	if err != nil {
		t.Fatal(err)
	}
	var out []journeyRow
	for _, l := range strings.Split(string(b), "\n") {
		m := regexp.MustCompile(`^\| ((?:J|F)\d+) \|[^|]*\| ([^|]*) \| ([^|]*) \|$`).FindStringSubmatch(l)
		if m != nil {
			out = append(out, journeyRow{m[1], strings.TrimSpace(m[2]), strings.TrimSpace(m[3])})
		}
	}
	if len(out) < 10 {
		t.Fatalf("the summary table has %d journeys", len(out))
	}
	return out
}

// testIndex is every Go test function and every browser spec.
func testIndex(t *testing.T) (map[string]bool, map[string]bool) {
	t.Helper()
	funcs, specs := map[string]bool{}, map[string]bool{}
	re := regexp.MustCompile(`(?m)^func (Test\w+)\(`)
	_ = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() && (d.Name() == "node_modules" || d.Name() == ".git" || d.Name() == "test-results") {
			return filepath.SkipDir
		}
		switch {
		case strings.HasSuffix(p, "_test.go"):
			b, _ := os.ReadFile(p)
			for _, m := range re.FindAllStringSubmatch(string(b), -1) {
				funcs[m[1]] = true
			}
		case strings.HasSuffix(p, ".spec.mjs"):
			rel, _ := filepath.Rel(root, p)
			specs[filepath.ToSlash(rel)] = true
		}
		return nil
	})
	return funcs, specs
}

// noTestYet are the journeys that have no test because nothing exists to
// call yet (docs/integration/journeys.md says why). The list may only
// shrink.
var noTestYet = map[string]bool{"F2": true, "F3": true, "F4": true, "F5": true}

func TestEveryJourneyHasATest(t *testing.T) {
	funcs, specs := testIndex(t)
	named := regexp.MustCompile("`([^`]+)`")
	for _, r := range journeyRows(t) {
		var tests []string
		for _, m := range named.FindAllStringSubmatch(r.tests, -1) {
			tests = append(tests, m[1])
		}
		if len(tests) == 0 {
			if !noTestYet[r.id] {
				t.Errorf("%s names no test: every journey has one (or is listed in noTestYet with the reason in the map)", r.id)
			}
			continue
		}
		if noTestYet[r.id] {
			t.Errorf("%s has a test now: remove it from noTestYet", r.id)
		}
		for _, name := range tests {
			switch {
			case strings.HasSuffix(name, ".spec.mjs"):
				if !specs[name] {
					t.Errorf("%s names %s, which does not exist", r.id, name)
				}
			default:
				// "pkg.TestX" or "TestX"; "…TestX" abbreviates the package.
				fn := name[strings.LastIndex(name, ".")+1:]
				fn = strings.TrimPrefix(fn, "…")
				if !strings.HasPrefix(fn, "Test") || !funcs[fn] {
					t.Errorf("%s names %s, which is not a test function", r.id, name)
				}
			}
		}
	}
}
