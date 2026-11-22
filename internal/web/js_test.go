package web

import (
	"os/exec"
	"path/filepath"
	"testing"
)

// TestConsoleScripts runs the unit tests of the console's scripts
// (jstest/*.test.cjs) with Node's test runner. The console itself needs no
// Node; only these tests do, so they are skipped where it is missing.
func TestConsoleScripts(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is not installed")
	}
	files, err := filepath.Glob("jstest/*.test.cjs")
	if err != nil || len(files) == 0 {
		t.Fatalf("no script tests found: %v", err)
	}
	out, err := exec.Command(node, append([]string{"--test"}, files...)...).CombinedOutput()
	if err != nil {
		t.Fatalf("script tests failed: %v\n%s", err, out)
	}
}
