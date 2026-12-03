package docgen

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/dateo/testudo/internal/logstore"
	"github.com/dateo/testudo/internal/model"
)

func bundle(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	files["okf-types.md"] = "---\ntype: Reference\ntitle: T\ndescription: d\ntags: [t]\nstatus: stable\ntimestamp: \"2026-11-27T00:00:00Z\"\ngenerated: { by: docs-agent/1, at: 2026-11-27T00:00:00Z }\n---\n\n| `Reference` | x |\n| `Feature` | y |\n"
	for p, s := range files {
		full := filepath.Join(root, p)
		_ = os.MkdirAll(filepath.Dir(full), 0o755)
		if err := os.WriteFile(full, []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

const good = "---\ntype: Feature\ntitle: Alerts\ndescription: What alerts are.\ntags: [t]\nstatus: stable\ntimestamp: \"2026-11-27T00:00:00Z\"\ngenerated: { by: docs-agent/1, at: 2026-11-27T00:00:00Z }\n---\n\n# Alerts\n\nSee [the types](../okf-types.md).\n"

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
		"alerts.md":          "---\ntype: Reference\ntitle: \"Moved: Alerts\"\ndescription: Moved.\nstatus: deprecated\ntags: [moved]\ntimestamp: \"2026-11-27T00:00:00Z\"\ngenerated: { by: docs-agent/1, at: 2026-11-27T00:00:00Z }\n---\n\nMoved to [x](features/alerts.md).\n",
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

// A written concept is stale when its code changed after it, not when a
// documentation commit touched the code; marking sets and clears
// stale_after; a move without a stub is found.
func TestFreshness(t *testing.T) {
	repo := t.TempDir()
	git := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = repo
		cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@example.invalid",
			"GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@example.invalid")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	w := func(p, s string) {
		t.Helper()
		_ = os.MkdirAll(filepath.Dir(filepath.Join(repo, p)), 0o755)
		if err := os.WriteFile(filepath.Join(repo, p), []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	commit := func(msg, date string) {
		t.Helper()
		git("add", "-A")
		cmd := exec.Command("git", "commit", "-q", "-m", msg)
		cmd.Dir = repo
		cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@example.invalid",
			"GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@example.invalid", "GIT_AUTHOR_DATE="+date, "GIT_COMMITTER_DATE="+date)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("commit: %v\n%s", err, out)
		}
	}
	git("init", "-q")
	concept := "---\ntype: Explanation\ntitle: T\ndescription: D.\nsources:\n  - id: c\n    resource: \"" + repoURL + "internal/x/x.go\"\ngenerated: { by: human:a }\n---\n\n# T\n"
	w("internal/x/x.go", "package x\n")
	w("docs/explanations/t.md", concept)
	w("docs/old.md", concept)
	commit("first", "2026-01-01T00:00:00Z")
	root := filepath.Join(repo, "docs")
	if st, _ := StaleConcepts(root); len(st) != 0 {
		t.Fatalf("fresh concepts reported: %v", st)
	}
	w("internal/x/x.go", "package x\n\n// A comment.\n")
	commit("docs: a comment", "2026-01-02T00:00:00Z")
	if st, _ := StaleConcepts(root); len(st) != 0 {
		t.Fatalf("a docs commit made a concept stale: %v", st)
	}
	w("internal/x/x.go", "package x\n\nconst Y = 1\n")
	commit("feat: y", "2026-01-03T00:00:00Z")
	st, err := StaleConcepts(root)
	if err != nil || len(st) != 2 || st[0].Path != "explanations/t.md" || st[0].Source != "internal/x/x.go" {
		t.Fatalf("stale: %v %v", st, err)
	}
	if err := MarkStale(root, st[:1], time.Date(2026, 1, 4, 0, 0, 0, 0, time.UTC)); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(filepath.Join(root, "explanations/t.md"))
	if !strings.Contains(string(b), "stale_after: 2026-01-04T00:00:00Z\ngenerated:") {
		t.Fatalf("not marked:\n%s", b)
	}
	if err := MarkStale(root, nil, time.Now()); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(filepath.Join(root, "explanations/t.md")); strings.Contains(string(b), "stale_after") {
		t.Fatalf("not cleared:\n%s", b)
	}
	git("tag", "base")
	_ = os.Remove(filepath.Join(root, "old.md"))
	commit("docs: drop old", "2026-01-05T00:00:00Z")
	if m, err := MovedWithoutStub(root, "base"); err != nil || len(m) != 1 || m[0] != "docs/old.md" {
		t.Fatalf("moved without stub: %v %v", m, err)
	}
}

func TestCheckWantsTheOKFConventions(t *testing.T) {
	root := bundle(t, map[string]string{
		"features/bare.md": "---\ntype: Feature\ntitle: X\ndescription: One. Two.\nstatus: accepted\ngenerated: { by: human:a }\n---\n",
		"features/when.md": "---\ntype: Feature\ntitle: X\ndescription: d, e.g. this one.\ntags: [x]\nstatus: draft\ntimestamp: yesterday\n" +
			"generated: { by: human:a, at: 2026-11-27T00:00:00Z }\n---\n",
		"features/cites.md": "---\ntype: Feature\ntitle: X\ndescription: d.\ntags: [x]\nstatus: draft\ntimestamp: \"2026-11-27T00:00:00Z\"\n" +
			"sources:\n  - id: a\n    resource: \"https://example.com/a\"\n  - id: b\n    resource: \"https://example.com/b\"\n" +
			"generated: { by: human:a, at: 2026-11-27T00:00:00Z }\n---\n\nSee.[^a]\n\n# Citations\n\n- `a`: [a](https://example.com/a)\n\n[^a]: A\n",
		"features/none.md": "---\ntype: Feature\ntitle: X\ndescription: d.\ntags: [x]\nstatus: draft\ntimestamp: \"2026-11-27T00:00:00Z\"\n" +
			"sources:\n  - id: a\n    resource: \"https://example.com/a\"\ngenerated: { by: human:a, at: 2026-11-27T00:00:00Z }\n---\n\nSee.[^a]\n\n[^a]: A\n",
	})
	ps, err := Check(root)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]bool{}
	for _, p := range ps {
		got[p.String()] = true
	}
	for _, want := range []string{
		"features/bare.md: the description has more than one sentence", "features/bare.md: no tags", "features/bare.md: no timestamp",
		`features/bare.md: status "accepted" is not draft, stable or deprecated`, "features/bare.md: no generated.at: when it last changed",
		`features/when.md: timestamp "yesterday" is not an ISO 8601 time with its offset`,
		"features/cites.md: # Citations does not cite https://example.com/b", "features/none.md: sources without a # Citations section",
	} {
		if !got[want] {
			t.Errorf("missing %q in %v", want, ps)
		}
	}
	if got["features/when.md: the description has more than one sentence"] {
		t.Error("e.g. ended a sentence")
	}
}

func TestSentences(t *testing.T) {
	for s, want := range map[string]int{"One.": 1, "One. Two.": 2, "Uses v1.2.3 and e.g. this. Fine.": 2, "What? Yes.": 2, "a.b and c": 1} {
		if got := Sentences(s); got != want {
			t.Errorf("Sentences(%q) = %d, want %d", s, got, want)
		}
	}
}
