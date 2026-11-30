package radbuild

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestExpected(t *testing.T) {
	for _, target := range []string{"ubuntu-24.04", "debian-12", "debian-13"} {
		m, ok := Expected(target)
		if !ok || m.Version != "3.2.10" || m.Target != target || m.Files["sbin/radiusd"] == "" || len(m.Files) < 20 {
			t.Errorf("embedded manifest for %s: %v %s", target, ok, m.Version)
		}
	}
}

// TestVerify builds a fake installation from the manifest's names: wrong
// content is refused, naming the file.
func TestVerify(t *testing.T) {
	dir := t.TempDir()
	if err := Verify(dir); err != ErrNotInstalled {
		t.Fatalf("empty: %v", err)
	}
	m, _ := Expected("ubuntu-24.04")
	for p := range m.Files {
		os.MkdirAll(filepath.Join(dir, filepath.Dir(p)), 0o755)
		os.WriteFile(filepath.Join(dir, p), []byte("not the build"), 0o644)
	}
	raw, _ := manifests.ReadFile("manifest-ubuntu-24.04.json")
	os.WriteFile(filepath.Join(dir, "manifest.json"), raw, 0o644)
	err := Verify(dir)
	if err == nil || !strings.Contains(err.Error(), "differs") {
		t.Fatalf("tampered: %v", err)
	}
}
