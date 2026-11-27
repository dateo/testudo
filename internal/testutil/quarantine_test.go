package testutil

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

var (
	goQuarantine = regexp.MustCompile(`testutil\.Quarantine\(t, "([^"]*)"\)`)
	e2eFixme     = regexp.MustCompile(`test\.fixme\([^,]*,\s*'([^']*)'\)`)
	issueRef     = regexp.MustCompile(`#\d+|https://\S+/issues/\d+`)
)

// Every quarantined test names an issue and is listed in
// docs/development/testing/quarantine.md.
func TestQuarantineIsListed(t *testing.T) {
	root := "../.."
	list, err := os.ReadFile(filepath.Join(root, "docs/development/testing/quarantine.md"))
	if err != nil {
		t.Fatal(err)
	}
	err = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && path != root && (strings.HasPrefix(d.Name(), ".") || d.Name() == "node_modules" || d.Name() == "testdata") {
			return filepath.SkipDir
		}
		if d.IsDir() || filepath.Base(path) == "quarantine_test.go" || filepath.Base(path) == "quarantine.go" {
			return nil
		}
		var re *regexp.Regexp
		switch {
		case strings.HasSuffix(path, "_test.go"):
			re = goQuarantine
		case strings.HasSuffix(path, ".spec.ts") || strings.HasSuffix(path, ".spec.js"):
			re = e2eFixme
		default:
			return nil
		}
		src, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		for _, m := range re.FindAllStringSubmatch(string(src), -1) {
			rel, _ := filepath.Rel(root, path)
			if !issueRef.MatchString(m[1]) {
				t.Errorf("%s: quarantine %q names no issue (#123 or an issue URL)", rel, m[1])
			}
			if !strings.Contains(string(list), m[1]) {
				t.Errorf("%s: quarantine %q is not in docs/development/testing/quarantine.md", rel, m[1])
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
