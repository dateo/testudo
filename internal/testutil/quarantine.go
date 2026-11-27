// Package testutil holds what tests of many packages share.
package testutil

import (
	"os"
	"testing"
)

// Quarantine skips a test that fails now and then, until the issue that
// tracks it is fixed (docs/decisions/0027-test-architecture.md, T2). Every quarantined
// test is listed in docs/development/testing/quarantine.md with its issue, which a test
// checks; TESTUDO_QUARANTINE=run runs them anyway. Tests are never retried.
func Quarantine(t testing.TB, issue string) {
	t.Helper()
	if issue == "" {
		t.Fatal("testutil.Quarantine needs the issue that tracks the flaky test")
	}
	if os.Getenv("TESTUDO_QUARANTINE") == "run" {
		return
	}
	t.Skipf("quarantined until %s is fixed (docs/development/testing/quarantine.md)", issue)
}
