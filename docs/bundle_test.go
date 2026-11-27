package docs

import (
	"io/fs"
	"testing"
)

// The embedded bundle holds the concepts the assistant cites.
func TestBundleHoldsTheConcepts(t *testing.T) {
	n := 0
	_ = fs.WalkDir(Bundle, ".", func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			n++
		}
		return nil
	})
	if n < 500 {
		t.Fatalf("only %d files embedded", n)
	}
	if _, err := fs.ReadFile(Bundle, "architecture/config-pipeline.md"); err != nil {
		t.Fatal(err)
	}
}
