package docgen

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/noahzmr/testudo/internal/logstore"
	"github.com/noahzmr/testudo/internal/model"
)

func bundle(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	files["okf-types.md"] = "---\ntype: Reference\ntitle: T\ndescription: d\ngenerated: { by: docs-agent/1 }\n---\n\n| `Reference` | x |\n| `Feature` | y |\n"
	for p, s := range files {
		full := filepath.Join(root, p)
		_ = os.MkdirAll(filepath.Dir(full), 0o755)
		if err := os.WriteFile(full, []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

const good = "---\ntype: Feature\ntitle: Alerts\ndescription: What alerts are.\ngenerated: { by: docs-agent/1, at: 2026-11-27T00:00:00Z }\n---\n\n# Alerts\n\nSee [the types](../okf-types.md).\n"

func TestCheckFindsWhatIsWrong(t *testing.T) {
	root := bundle(t, map[string]string{
		"features/alerts.md": good,
		"features/bad.md":    "# No frontmatter\n",
		"features/odd.md":    "---\ntype: Recipe\ntitle: X\ndescription: d\ngenerated: { by: human:a }\n---\n",
		"features/empty.md":  "---\ntype: Feature\ntitle: X\ngenerated: { by: human:a }\n---\n[gone](gone.md) [web](https://example.com) [here](#top)\n",
		"faq/q.md":           "---\ntype: FAQ\ntitle: Why?\ndescription: d\ngenerated: { by: human:a }\n---\n",
	})
	ps, err := Check(root)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]bool{}
	for _, p := range ps {
		got[p.String()] = true
	}
	for _, want := range []string{"features/bad.md: no frontmatter", `features/odd.md: type "Recipe" is not in okf-types.md`,
		"features/empty.md: no description", "features/empty.md: broken link gone.md", "faq/q.md: an FAQ without its question: frontmatter", "index.md: not current: run make docs"} {
		if !got[want] {
			t.Errorf("missing %q in %v", want, ps)
		}
	}
	for p := range got {
		if strings.HasPrefix(p, "features/alerts.md") {
			t.Errorf("a good concept reported: %s", p)
		}
	}
}

func TestIndexesAndAWrittenBundleChecksClean(t *testing.T) {
	root := bundle(t, map[string]string{
		"features/alerts.md": good,
		"alerts.md":          "---\ntype: Reference\ntitle: \"Moved: Alerts\"\ndescription: Moved.\nstatus: deprecated\n---\n\nMoved to [x](features/alerts.md).\n",
	})
	if err := WriteIndexes(root); err != nil {
		t.Fatal(err)
	}
	idx, _ := os.ReadFile(filepath.Join(root, "index.md"))
	for _, want := range []string{"okf_version: \"0.2\"", "* [features](features/) - Every area", "# Moved\n\n* [Alerts](alerts.md) - Moved."} {
		if !strings.Contains(string(idx), want) {
			t.Errorf("root index lacks %q:\n%s", want, idx)
		}
	}
	sub, _ := os.ReadFile(filepath.Join(root, "features/index.md"))
	if !strings.Contains(string(sub), "# Feature\n\n* [Alerts](alerts.md) - What alerts are.") || strings.HasPrefix(string(sub), "---") {
		t.Errorf("features index:\n%s", sub)
	}
	if ps, _ := Check(root); len(ps) != 0 {
		t.Fatalf("problems: %v", ps)
	}
}

func TestLog(t *testing.T) {
	root := t.TempDir()
	cs := []Concept{{Path: "features/alerts.md", Title: "Alerts"}}
	es := LogEntries("A\tdocs/features/alerts.md\nD\tdocs/old.md\nM\tdocs/index.md\nR100\tdocs/alerts.md\tdocs/features/alerts.md\n", cs)
	if len(es) != 3 || es[0] != "**Creation**: [Alerts](features/alerts.md)" || es[1] != "**Removal**: old.md" || !strings.HasPrefix(es[2], "**Move**: alerts.md to") {
		t.Fatalf("%q", es)
	}
	if err := AppendLog(root, "2026-11-26", es[:1]); err != nil {
		t.Fatal(err)
	}
	_ = AppendLog(root, "2026-11-27", es[1:2])
	_ = AppendLog(root, "2026-11-27", es[1:2]) // twice: once
	b, _ := os.ReadFile(filepath.Join(root, "log.md"))
	want := "# Documentation log\n\n## 2026-11-27\n* **Removal**: old.md\n\n## 2026-11-26\n* **Creation**: [Alerts](features/alerts.md)\n"
	if string(b) != want {
		t.Fatalf("log.md:\n%s", b)
	}
}

// Every kind, permission resource, log category and command has its
// generated concept, and the repository's bundle checks clean.
func TestGeneratedCoverTheCode(t *testing.T) {
	fs, err := generated("../../docs")
	if err != nil {
		t.Fatal(err)
	}
	n := map[string]int{}
	paths := map[string]bool{}
	for _, f := range fs {
		n[strings.Split(f.path, "/")[0]]++
		if paths[f.path] {
			t.Errorf("two concepts at %s", f.path)
		}
		paths[f.path] = true
	}
	if n["model"] != len(model.Kinds()) || n["logs"] != len(logstore.Categories) || n["permissions"] < len(model.Kinds()) {
		t.Errorf("counts: %v", n)
	}
	for _, want := range []string{"cli/discover.md", "cli/user.md", "cli/web.md", "api/hosts.md", "api/hosts-related.md", "api/console-snapshot.md"} {
		if !paths[want] {
			t.Errorf("no %s", want)
		}
	}
	ps, err := Check("../../docs")
	if err != nil || len(ps) > 0 {
		t.Fatalf("the bundle: %v %v", err, ps)
	}
}

// A dependency without its Technology concept, a key named twice, a key
// that is no dependency and facts that are not current all fail the check;
// WriteFacts makes the facts current.
func TestTechnologyFacts(t *testing.T) {
	repo := t.TempDir()
	root := filepath.Join(repo, "docs")
	w := func(p, s string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(filepath.Join(repo, p)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(repo, p), []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	w("go.mod", "module x\n\ngo 1.25\n\nrequire (\n\texample.com/a v1.2.3\n\texample.com/b v0.1.0\n\texample.com/c v1.0.0 // indirect\n)\n")
	w("packaging/debian/control.in", "Package: x\nDepends: libc6 (>= 2.36), nftables\n")
	tech := func(keys string) string {
		return "---\ntype: Technology\ntitle: T\ndescription: D.\ntech: " + keys + "\ngenerated: { by: docs-agent/1 }\n---\n\n# T\n\n<!-- facts -->\n<!-- /facts -->\n"
	}
	w("docs/technologies/a.md", tech("go:example.com/a, deb:nftables"))
	w("docs/technologies/b.md", tech("go:example.com/a, go:example.com/nope, other:thing"))
	cs, err := Load(root)
	if err != nil {
		t.Fatal(err)
	}
	ps, err := factProblems(root, cs)
	if err != nil {
		t.Fatal(err)
	}
	got := fmt.Sprint(ps)
	for _, want := range []string{"tech: go:example.com/a is named by technologies/a.md too", "go:example.com/nope is no dependency",
		"no Technology concept names example.com/b", "technologies/a.md: facts not current"} {
		if !strings.Contains(got, want) {
			t.Errorf("no %q in %s", want, got)
		}
	}
	if strings.Contains(got, "example.com/c") || strings.Contains(got, "libc6") || strings.Contains(got, "other:thing") {
		t.Errorf("indirect modules, libc6 and other: keys are no problem: %s", got)
	}
	if err := WriteFacts(root); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(filepath.Join(root, "technologies/a.md"))
	if !strings.Contains(string(b), "| `example.com/a` | v1.2.3 |") || !strings.Contains(string(b), "| `nftables` | the distribution's |") {
		t.Errorf("facts:\n%s", b)
	}
	ps, _ = factProblems(root, cs)
	if strings.Contains(fmt.Sprint(ps), "technologies/a.md: facts not current") {
		t.Errorf("still not current: %v", ps)
	}
}

// The retriever ranks the concept that is about a question first, and the
// evaluation check names a concept that is gone, a technology nobody asks
// about and a set that is too small.
func TestEvalRetrievesAndChecks(t *testing.T) {
	cs := []Concept{
		{Path: "explanations/nat.md", Type: "Explanation", Title: "Network address translation", Description: "Source NAT, masquerade and port forwards.", Body: "Rewrites addresses."},
		{Path: "technologies/kea.md", Type: "Technology", Title: "Kea DHCP", Description: "The DHCP server that hands out leases.", Body: "Leases."},
		{Path: "technologies/unbound.md", Type: "Technology", Title: "Unbound", Description: "The DNS resolver.", Body: "Names."},
		{Path: "old.md", Type: "Reference", Title: "DHCP leases of old", Description: "Moved.", Status: "deprecated"},
	}
	ix := NewIndex(cs)
	if got := ix.Search("Which server hands out DHCP leases?", 5); len(got) == 0 || got[0] != "technologies/kea" {
		t.Errorf("search: %v", got)
	}
	if got := ix.Search("What does masquerading do?", 1); len(got) != 1 || got[0] != "explanations/nat" {
		t.Errorf("stemmed search: %v", got)
	}
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "development"), 0o755); err != nil {
		t.Fatal(err)
	}
	set := "questions:\n  - id: q1\n    question: Which server hands out DHCP leases?\n    answer: Kea.\n    concepts: [technologies/kea]\n" +
		"  - id: q2\n    question: What is gone?\n    answer: x\n    concepts: [gone/away]\n"
	if err := os.WriteFile(filepath.Join(root, EvalFile), []byte(set), 0o644); err != nil {
		t.Fatal(err)
	}
	ps, err := evalProblems(root, cs)
	if err != nil {
		t.Fatal(err)
	}
	got := fmt.Sprint(ps)
	for _, want := range []string{"2 questions; at least 150", "q2: concept gone/away is not in the bundle",
		"no question asks about the technology technologies/unbound", "retrieval finds a concept of 1 of 2 questions"} {
		if !strings.Contains(got, want) {
			t.Errorf("no %q in %s", want, got)
		}
	}
}
