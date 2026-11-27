// Package goldencase runs a renderer over cases laid out as files
// (docs/decisions/0027-test-architecture.md, T1 layer 2):
//
//	testdata/cases/<case>/model.yaml   the model: kind -> list of objects
//	testdata/cases/<case>/out/<file>   what the renderer must produce
//
// A case's outputs are compared file by file; a file the renderer no longer
// produces, or one it produces that has no expected file, fails too. Run
// the tests with -update (the flag of package golden) to rewrite every
// out/ directory.
package goldencase

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"

	"github.com/noahzmr/testudo/internal/confstore"
	"github.com/noahzmr/testudo/internal/model"
	"github.com/noahzmr/testudo/internal/testutil/golden"
)

// Render turns one case's model into its output files (name -> content).
type Render func(t *testing.T, st *confstore.State) map[string][]byte

// Run runs render over every case under testdata/cases.
func Run(t *testing.T, render Render) {
	t.Helper()
	dirs, err := filepath.Glob(filepath.Join("testdata", "cases", "*"))
	if err != nil {
		t.Fatal(err)
	}
	if len(dirs) == 0 {
		t.Fatal("no cases under testdata/cases")
	}
	for _, dir := range dirs {
		t.Run(filepath.Base(dir), func(t *testing.T) {
			st := Load(t, filepath.Join(dir, "model.yaml"))
			check(t, filepath.Join(dir, "out"), render(t, st))
		})
	}
}

// Load builds a model from a YAML file of kind -> objects, created in the
// file's order of kinds as listed (referenced objects first).
func Load(t *testing.T, path string) *confstore.State {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var doc yaml.Node
	if err := yaml.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("%s: %v", path, err)
	}
	if len(doc.Content) == 0 || doc.Content[0].Kind != yaml.MappingNode {
		t.Fatalf("%s: a mapping of kind to objects", path)
	}
	s, err := confstore.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	m := doc.Content[0]
	for i := 0; i+1 < len(m.Content); i += 2 {
		kind := model.Kind(m.Content[i].Value)
		var objs []any
		if err := m.Content[i+1].Decode(&objs); err != nil {
			t.Fatalf("%s: %s: %v", path, kind, err)
		}
		for _, o := range objs {
			js, err := json.Marshal(o)
			if err != nil {
				t.Fatalf("%s: %s: %v", path, kind, err)
			}
			e, err := model.Decode(kind, js)
			if err != nil {
				t.Fatalf("%s: %s: %v", path, kind, err)
			}
			if _, err := s.Create(context.Background(), "test", e); err != nil {
				t.Fatalf("%s: create %s %q: %v", path, kind, e.GetMeta().Name, err)
			}
		}
	}
	return s.Current()
}

func check(t *testing.T, dir string, got map[string][]byte) {
	t.Helper()
	if golden.Updating() {
		_ = os.RemoveAll(dir)
		for name, b := range got {
			p := filepath.Join(dir, name)
			if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(p, b, 0o644); err != nil {
				t.Fatal(err)
			}
		}
		return
	}
	want := map[string]bool{}
	_ = filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			rel, _ := filepath.Rel(dir, p)
			want[filepath.ToSlash(rel)] = true
		}
		return nil
	})
	var names []string
	for n := range got {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		exp, err := os.ReadFile(filepath.Join(dir, n))
		if err != nil {
			t.Errorf("%s is produced but has no expected file (run with -update after reviewing)", n)
			continue
		}
		delete(want, n)
		if string(exp) != string(got[n]) {
			t.Errorf("%s differs (run with -update after reviewing):\n%s", filepath.Join(dir, n), firstDiff(string(exp), string(got[n])))
		}
	}
	for n := range want {
		t.Errorf("%s is expected but no longer produced", n)
	}
}

func firstDiff(want, got string) string {
	w, g := strings.Split(want, "\n"), strings.Split(got, "\n")
	for i := 0; i < len(w) || i < len(g); i++ {
		var a, b string
		if i < len(w) {
			a = w[i]
		}
		if i < len(g) {
			b = g[i]
		}
		if a != b {
			return "line " + itoa(i+1) + ":\n- " + a + "\n+ " + b
		}
	}
	return ""
}

func itoa(n int) string {
	b, _ := json.Marshal(n)
	return string(b)
}
