package nac

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestPEAPCheck: each missing piece is named in order, and the group only
// matters under systemd.
func TestPEAPCheck(t *testing.T) {
	root := t.TempDir()
	put := func(path, data string) {
		full := filepath.Join(root, path)
		os.MkdirAll(filepath.Dir(full), 0o755)
		if err := os.WriteFile(full, []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want := func(h PEAPHost, part string) {
		t.Helper()
		got := h.Check().Problem
		if (part == "") != (got == "") || !strings.Contains(got, part) {
			t.Fatalf("problem %q, want one with %q", got, part)
		}
	}
	h := PEAPHost{Root: root, Systemd: true}
	want(h, "ntlm_auth is not installed")
	put("/usr/bin/ntlm_auth", "")
	want(h, "winbind is not running")
	put("/var/lib/samba/winbindd_privileged/pipe", "")
	put("/etc/group", "winbindd_priv:x:998:\ntestudo-radius:x:997:\n")
	want(h, "not in winbindd_priv")
	want(PEAPHost{Root: root}, "")
	put("/etc/group", "winbindd_priv:x:998:someone, testudo-radius\n")
	want(h, "")
}
