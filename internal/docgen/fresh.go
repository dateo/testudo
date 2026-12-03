package docgen

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Freshness (prompt 18): a written concept lists the code it describes in
// its sources. When that code changed after the concept did, the concept
// is stale: `docgen stale` lists it (what a pull request shows), and
// `docgen stale -mark` writes stale_after into its frontmatter, removed
// again once the concept is changed after its code. Generated concepts are
// never stale: docs-check regenerates them. A commit whose subject starts
// with "docs" changes documentation only (a comment, a path in one), so the
// code it touches does not make concepts stale; one whose subject starts
// with "docs(okf):" changes only frontmatter and citations, so it does not
// make the concepts it touches fresh either.

const repoURL = "https://github.com/dateo/testudo/blob/main/"

// Stale is a written concept whose sources changed after it.
type Stale struct {
	Path    string    // the concept, relative to the bundle
	Source  string    // the newest source that changed after it
	Changed time.Time // when that source changed
	Since   time.Time // when the concept last changed
}

// metaPrefix starts the subject of a commit that changes only the
// frontmatter of concepts (tags, status, timestamp, a # Citations list of
// their sources): it makes no concept fresher and no code newer.
const metaPrefix = "docs(okf):"

// lastChanges is when each file of the repository last changed: its last
// commit that is not a documentation commit, or now for a file with
// uncommitted changes. A concept's own changes count whatever the commit.
func lastChanges(repo string) (map[string]time.Time, error) {
	cmd := exec.Command("git", "log", "--format=@%ct %s", "--name-only", "--no-renames")
	cmd.Dir = repo
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("git log: %w", err)
	}
	last := map[string]time.Time{}
	var at time.Time
	docsOnly, metaOnly := false, false
	sc := bufio.NewScanner(bytes.NewReader(out))
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	for sc.Scan() {
		l := sc.Text()
		switch {
		case strings.HasPrefix(l, "@"):
			stamp, subject, _ := strings.Cut(l[1:], " ")
			n, _ := strconv.ParseInt(stamp, 10, 64)
			at = time.Unix(n, 0).UTC()
			docsOnly = strings.HasPrefix(subject, "docs:") || strings.HasPrefix(subject, "docs(")
			metaOnly = strings.HasPrefix(subject, metaPrefix)
		case l != "":
			if metaOnly || docsOnly && !strings.HasPrefix(l, "docs/") {
				continue
			}
			if _, ok := last[l]; !ok { // the log is newest first
				last[l] = at
			}
		}
	}
	st := exec.Command("git", "status", "--porcelain", "--untracked-files=all")
	st.Dir = repo
	if out, err := st.Output(); err == nil {
		now := time.Now().UTC()
		for _, l := range strings.Split(string(out), "\n") {
			if len(l) > 3 {
				f := strings.TrimSpace(l[3:])
				if i := strings.Index(f, " -> "); i >= 0 {
					f = f[i+4:]
				}
				last[f] = now
			}
		}
	}
	return last, nil
}

var sourceRe = regexp.MustCompile(`(?m)^\s+resource: "?(` + regexp.QuoteMeta(repoURL) + `[^"\s]+)"?\s*$`)

// codeSources are the repository paths a concept names as its sources.
func codeSources(root, path string) []string {
	b, err := os.ReadFile(filepath.Join(root, path))
	if err != nil {
		return nil
	}
	fm := fmRe.Find(b)
	var out []string
	for _, m := range sourceRe.FindAllSubmatch(fm, -1) {
		out = append(out, strings.TrimPrefix(string(m[1]), repoURL))
	}
	return out
}

// changedAt is when a source last changed; a directory (ending in "/") by
// its newest file.
func changedAt(last map[string]time.Time, src string) time.Time {
	if !strings.HasSuffix(src, "/") {
		return last[src]
	}
	var t time.Time
	for f, at := range last {
		if strings.HasPrefix(f, src) && at.After(t) {
			t = at
		}
	}
	return t
}

// StaleConcepts are the written concepts whose code changed after them.
func StaleConcepts(root string) ([]Stale, error) {
	cs, err := Load(root)
	if err != nil {
		return nil, err
	}
	repo := filepath.Join(root, "..")
	last, err := lastChanges(repo)
	if err != nil {
		return nil, err
	}
	bundle, _ := filepath.Rel(repo, root)
	var out []Stale
	for _, c := range cs {
		by, _ := c.Generated["by"].(string)
		if c.Err != nil || c.Status == "deprecated" || strings.HasPrefix(by, "process:") {
			continue
		}
		since := last[filepath.ToSlash(filepath.Join(bundle, c.Path))]
		if since.IsZero() {
			continue
		}
		var worst Stale
		for _, src := range codeSources(root, c.Path) {
			if strings.HasPrefix(src, filepath.ToSlash(bundle)+"/") {
				continue // another concept: its own freshness counts
			}
			if at := changedAt(last, src); at.After(since) && at.After(worst.Changed) {
				worst = Stale{Path: c.Path, Source: src, Changed: at, Since: since}
			}
		}
		if worst.Path != "" {
			out = append(out, worst)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Path < out[j].Path })
	return out, nil
}

var staleAfterRe = regexp.MustCompile(`(?m)^stale_after: .*\n`)

// MarkStale writes stale_after into the stale concepts that have none, and
// takes it out of those that are current again.
func MarkStale(root string, stale []Stale, now time.Time) error {
	is := map[string]bool{}
	for _, s := range stale {
		is[s.Path] = true
	}
	cs, err := Load(root)
	if err != nil {
		return err
	}
	for _, c := range cs {
		p := filepath.Join(root, c.Path)
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		fm := fmRe.FindIndex(b)
		if fm == nil {
			continue
		}
		head, rest := string(b[:fm[1]]), string(b[fm[1]:])
		has := staleAfterRe.MatchString(head)
		var n string
		switch {
		case is[c.Path] && !has:
			n = strings.Replace(head, "\ngenerated:", "\nstale_after: "+now.UTC().Format(time.RFC3339)+"\ngenerated:", 1) + rest
		case !is[c.Path] && has:
			n = staleAfterRe.ReplaceAllString(head, "") + rest
		default:
			continue
		}
		if err := os.WriteFile(p, []byte(n), 0o644); err != nil {
			return err
		}
	}
	return nil
}

// LongConcepts are the written concepts over the word budget (chatbot
// readiness: one focused concept, ideally under about 1,500 words).
func LongConcepts(root string, words int) ([]string, error) {
	cs, err := Load(root)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, c := range cs {
		by, _ := c.Generated["by"].(string)
		if c.Status == "deprecated" || strings.HasPrefix(by, "process:") || strings.HasPrefix(c.Path, "references/") {
			continue
		}
		if n := len(strings.Fields(c.Body)); n > words {
			out = append(out, fmt.Sprintf("%s (%d words)", c.Path, n))
		}
	}
	sort.Strings(out)
	return out, nil
}

// MovedWithoutStub are the concepts deleted or renamed since a git ref
// that left no deprecated stub at their old path (stable concept IDs).
func MovedWithoutStub(root, since string) ([]string, error) {
	repo := filepath.Join(root, "..")
	bundle, _ := filepath.Rel(repo, root)
	cmd := exec.Command("git", "diff", "--name-status", "-M", "--diff-filter=DR", since, "--", filepath.ToSlash(bundle))
	cmd.Dir = repo
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("git diff %s: %w", since, err)
	}
	var missing []string
	for _, l := range strings.Split(string(out), "\n") {
		f := strings.Split(l, "\t")
		if len(f) < 2 || !strings.HasSuffix(f[1], ".md") || reserved(filepath.Base(f[1])) {
			continue
		}
		old := f[1]
		b, err := os.ReadFile(filepath.Join(repo, old))
		if err != nil || !strings.Contains(string(fmRe.Find(b)), "status: deprecated") {
			missing = append(missing, old)
		}
	}
	return missing, nil
}
