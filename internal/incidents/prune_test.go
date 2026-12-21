package incidents

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// The bundles on disk stay bounded, by count and by size, the newest kept;
// other files in the directory are not the store's to remove.
func TestPruneKeepsTheNewestBundles(t *testing.T) {
	dir := t.TempDir()
	for i := range 10 {
		name := fmt.Sprintf("inc-20261221-0700%02d-abcd%04d.json", i, i)
		if err := os.WriteFile(filepath.Join(dir, name), make([]byte, 100), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(dir, "notes.txt"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	left := func() []string {
		entries, _ := os.ReadDir(dir)
		var out []string
		for _, e := range entries {
			out = append(out, e.Name())
		}
		return out
	}

	prune(dir, 4, 1<<20)
	got := left()
	if len(got) != 5 || !slices.Contains(got, "notes.txt") || !slices.Contains(got, "inc-20261221-070009-abcd0009.json") ||
		slices.Contains(got, "inc-20261221-070005-abcd0005.json") {
		t.Fatalf("by count: %v", got)
	}
	// 250 bytes hold two bundles of 100.
	prune(dir, 4, 250)
	if got := left(); len(got) != 3 || !slices.Contains(got, "inc-20261221-070008-abcd0008.json") {
		t.Fatalf("by size: %v", got)
	}
	// The newest stays even when it alone is over the size.
	prune(dir, 4, 10)
	if got := left(); len(got) != 2 || !slices.Contains(got, "inc-20261221-070009-abcd0009.json") {
		t.Fatalf("the newest: %v", got)
	}
}
