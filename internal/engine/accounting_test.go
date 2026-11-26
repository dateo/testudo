package engine

import (
	"os"
	"path/filepath"
	"testing"
)

func TestAccountingState(t *testing.T) {
	old := accountingPath
	t.Cleanup(func() { accountingPath = old })
	accountingPath = filepath.Join(t.TempDir(), "acct")
	if _, known := accountingState(); known {
		t.Error("a missing setting (no connection tracking) is known")
	}
	for v, want := range map[string]bool{"1\n": true, "0\n": false} {
		if err := os.WriteFile(accountingPath, []byte(v), 0o644); err != nil {
			t.Fatal(err)
		}
		if on, known := accountingState(); !known || on != want {
			t.Errorf("%q: on %v known %v", v, on, known)
		}
	}
}
