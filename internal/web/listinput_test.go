package web

import (
	"io/fs"
	"os/exec"
	"regexp"
	"strings"
	"testing"
)

// TestListValuesInTheConsole runs the console's list rules against the
// vectors the server is held to (model.TestListValues), when node is
// installed.
func TestListValuesInTheConsole(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is not installed")
	}
	out, err := exec.Command(node, "../../scripts/listvalues.mjs").CombinedOutput()
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
}

// TestNoOnePerLine: no list field asks for "one per line" any more (ADR
// P1); every list is a ListInput, ordered list, key-value editor or the
// large-list summary. (A list field without a type cannot be generated:
// schema.ParseUITag refuses widget=list without list=.)
func TestNoOnePerLine(t *testing.T) {
	bad := regexp.MustCompile(`(?i)one (value )?per line|key=value, one`)
	err := fs.WalkDir(assetsFS, "assets", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !(strings.HasSuffix(p, ".js") || strings.HasSuffix(p, ".html")) || strings.Contains(p, "/vendor/") {
			return err
		}
		b, err := fs.ReadFile(assetsFS, p)
		if err != nil {
			return err
		}
		if loc := bad.FindIndex(b); loc != nil {
			t.Errorf("%s still asks for a list one per line: %q", p, b[loc[0]:loc[1]])
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
