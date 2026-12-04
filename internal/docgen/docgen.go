// Package docgen keeps docs/ a valid Open Knowledge Format bundle (prompt
// 18, docs/development/documentation-audit.md): it writes the index.md of
// every directory and the root log.md, and checks every concept: its
// frontmatter, its type against docs/okf-types.md, its description and
// its links.
package docgen

import (
	"bytes"
	"fmt"
	"github.com/dateo/testudo/internal/okf"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

// Concept is one Markdown file of the bundle with its frontmatter.
type Concept = okf.Concept

var fmRe = okf.FrontmatterRe

func reserved(name string) bool { return okf.Reserved(name) }

// Load reads every concept under root.
func Load(root string) ([]Concept, error) { return okf.LoadFS(os.DirFS(root)) }

// LoadFS reads every concept of a bundle held in an fs.FS.
func LoadFS(fsys fs.FS) ([]Concept, error) { return okf.LoadFS(fsys) }

func parse(rel, text string) Concept { return okf.Parse(rel, text) }

// Types are the type values docs/okf-types.md allows.
func Types(root string) (map[string]bool, error) {
	b, err := os.ReadFile(filepath.Join(root, "okf-types.md"))
	if err != nil {
		return nil, err
	}
	out := map[string]bool{}
	for _, m := range regexp.MustCompile("(?m)^\\| `([^`]+)` \\|").FindAllStringSubmatch(string(b), -1) {
		out[m[1]] = true
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("okf-types.md lists no type")
	}
	return out, nil
}

// dirDescriptions say what the bundle's directories hold.
var dirDescriptions = map[string]string{
	"overview":                             "What Testudo is, its principles, and who makes it",
	"architecture":                         "Components, boundaries, and the data and control flows between them",
	"features":                             "Every area of the console and every wizard: what it does and how to use it",
	"how-to":                               "The steps of one task each",
	"tutorials":                            "Learning paths from zero to a result",
	"user":                                 "User guides: working with the console, page by page, with screenshots",
	"explanations":                         "The networking and security background Testudo builds on",
	"technologies":                         "Every external technology and tool Testudo uses",
	"technologies/daemons":                 "The daemons and host tools Testudo configures or runs",
	"technologies/go":                      "The Go modules Testudo builds with",
	"technologies/frontend":                "The libraries and fonts the console embeds",
	"technologies/tools":                   "The tools that build, test and document Testudo",
	"components":                           "The Go packages and services",
	"model":                                "The kinds of the configuration model (generated)",
	"api":                                  "The routes of the API (generated)",
	"permissions":                          "The permission catalogue (generated)",
	"logs":                                 "The categories of the log store",
	"cli":                                  "The commands of the CLI and the TUI",
	"operations":                           "Install, upgrade, back up, run in HA, monitor, troubleshoot",
	"operations/runbooks":                  "What to do when something is broken",
	"development":                          "Contributing, tests, the design system, releases",
	"development/design-system":            "The console's design system: rules and components",
	"development/design-system/components": "The specification of each UI component",
	"development/testing":                  "How Testudo is tested, the gates and the journey map",
	"decisions":                            "Architecture decisions (ADRs)",
	"faq":                                  "Questions users ask, one per concept",
	"glossary":                             "Terms, one per concept",
	"diagrams":                             "Diagram sources and their rendered pages",
	"references":                           "Material the docs rely on: audits, history and mirrors",
	"references/audits":                    "Audits of earlier rounds, kept for their findings",
	"references/history":                   "Build history: phases and design rounds, no longer current",
}

// Indexes are the index.md files of every directory that holds concepts,
// by their path relative to root.
func Indexes(root string, cs []Concept) map[string]string {
	byDir := map[string][]Concept{}
	dirs := map[string]bool{".": true}
	for _, c := range cs {
		d := path.Dir(c.Path)
		byDir[d] = append(byDir[d], c)
		for x := d; x != "."; x = path.Dir(x) {
			dirs[x] = true
		}
	}
	out := map[string]string{}
	for d := range dirs {
		var b bytes.Buffer
		if d == "." {
			b.WriteString("---\nokf_version: \"0.2\"\n---\n\n")
		}
		var subs []string
		for x := range dirs {
			if x != "." && path.Dir(x) == d {
				subs = append(subs, x)
			}
		}
		sort.Strings(subs)
		if len(subs) > 0 {
			b.WriteString("# Directories\n\n")
			for _, s := range subs {
				desc := dirDescriptions[s]
				if desc == "" {
					desc = fmt.Sprintf("%d concepts", count(cs, s))
				}
				fmt.Fprintf(&b, "* [%s](%s/) - %s\n", path.Base(s), path.Base(s), desc)
			}
			b.WriteString("\n")
		}
		groups := map[string][]Concept{}
		var moved []Concept
		for _, c := range byDir[d] {
			if c.Status == "deprecated" && strings.HasPrefix(c.Title, "Moved: ") {
				moved = append(moved, c)
				continue
			}
			t := c.Type
			if t == "" {
				t = "Untyped"
			}
			groups[t] = append(groups[t], c)
		}
		var types []string
		for t := range groups {
			types = append(types, t)
		}
		sort.Strings(types)
		for _, t := range types {
			fmt.Fprintf(&b, "# %s\n\n", t)
			for _, c := range groups[t] {
				fmt.Fprintf(&b, "* [%s](%s) - %s\n", title(c), path.Base(c.Path), oneLine(c.Description))
			}
			b.WriteString("\n")
		}
		if len(moved) > 0 {
			b.WriteString("# Moved\n\n")
			for _, c := range moved {
				fmt.Fprintf(&b, "* [%s](%s) - %s\n", strings.TrimPrefix(title(c), "Moved: "), path.Base(c.Path), oneLine(c.Description))
			}
			b.WriteString("\n")
		}
		out[path.Join(d, "index.md")] = strings.TrimRight(b.String(), "\n") + "\n"
	}
	return out
}

func count(cs []Concept, dir string) int {
	n := 0
	for _, c := range cs {
		if strings.HasPrefix(c.Path, dir+"/") {
			n++
		}
	}
	return n
}

func title(c Concept) string {
	if c.Title != "" {
		return c.Title
	}
	return strings.TrimSuffix(path.Base(c.Path), ".md")
}

func oneLine(s string) string { return strings.Join(strings.Fields(s), " ") }

// Problem is one thing the check found.
type Problem struct{ Path, Message string }

func (p Problem) String() string { return p.Path + ": " + p.Message }

var linkRe = regexp.MustCompile(`\]\(([^)\s]+)\)`)

// Check finds what makes the bundle invalid or the docs untrustworthy.
func Check(root string) ([]Problem, error) {
	cs, err := Load(root)
	if err != nil {
		return nil, err
	}
	types, err := Types(root)
	if err != nil {
		return nil, err
	}
	out := embedProblems(root)
	add := func(p, f string, a ...any) { out = append(out, Problem{p, fmt.Sprintf(f, a...)}) }
	for _, c := range cs {
		switch {
		case c.Err != nil:
			add(c.Path, "%v", c.Err)
			continue
		case c.Type == "":
			add(c.Path, "no type")
		case !types[c.Type]:
			add(c.Path, "type %q is not in okf-types.md", c.Type)
		}
		if c.Title == "" {
			add(c.Path, "no title")
		}
		if c.Type == "FAQ" && strings.TrimSpace(c.Question) == "" {
			add(c.Path, "an FAQ without its question: frontmatter")
		}
		if strings.TrimSpace(c.Description) == "" {
			add(c.Path, "no description")
		}
		if by, _ := c.Generated["by"].(string); by == "" {
			add(c.Path, "no generated.by: say who wrote it (process:docgen, docs-agent/<n> or human:<id>)")
		}
		if c.Generated["at"] == nil {
			add(c.Path, "no generated.at: when it last changed")
		}
		for _, m := range metaProblems(c) {
			add(c.Path, "%s", m)
		}
		for _, m := range linkRe.FindAllStringSubmatch(c.Body, -1) {
			if p := brokenLink(root, c.Path, m[1]); p != "" {
				add(c.Path, "broken link %s", p)
			}
		}
		// No information only in a picture: a diagram comes with its text
		// equivalent.
		if (strings.Contains(c.Body, "```mermaid") || strings.Contains(c.Body, "diagrams/rendered/")) && !strings.Contains(c.Body, "**In words") &&
			c.Status != "deprecated" {
			add(c.Path, "a diagram without its text equivalent (a paragraph starting with **In words**)")
		}
	}
	// The generated concepts follow the code: only in the repository's
	// bundle, where the code is.
	if _, err := os.Stat(filepath.Join(root, "..", "internal/model/schema/perm.json")); err == nil {
		stale, err := staleGenerated(root)
		if err != nil {
			return nil, err
		}
		for _, p := range stale {
			add(p, "generated and not current: run make docs")
		}
		// The evaluation set finds its concepts.
		ep, err := evalProblems(root, cs)
		if err != nil {
			return nil, err
		}
		out = append(out, ep...)
		// Every dependency has its Technology concept, with current facts.
		fp, err := factProblems(root, cs)
		if err != nil {
			return nil, err
		}
		out = append(out, fp...)
		// Every navigation entry and wizard has its Feature concept.
		miss, err := missingFeatures(filepath.Join(root, ".."), cs)
		if err != nil {
			return nil, err
		}
		for _, m := range miss {
			add("features", "no Feature concept titled %q (a navigation entry or wizard of the console)", m)
		}
		// The README and llms.txt beside the bundle link into it.
		for _, f := range []string{"README.md", "llms.txt"} {
			b, err := os.ReadFile(filepath.Join(root, "..", f))
			if err != nil {
				add("../"+f, "missing")
				continue
			}
			for _, m := range linkRe.FindAllStringSubmatch(string(b), -1) {
				if p := brokenLink(filepath.Join(root, ".."), f, m[1]); p != "" {
					add("../"+f, "broken link %s", p)
				}
			}
		}
	}
	for p, want := range Indexes(root, cs) {
		got, err := os.ReadFile(filepath.Join(root, p))
		if err != nil || string(got) != want {
			add(p, "not current: run make docs")
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].String() < out[j].String() })
	return out, nil
}

// statuses are the lifecycle values of OKF §5.4.
var statuses = map[string]bool{"draft": true, "stable": true, "deprecated": true}

// metaProblems are what a concept's frontmatter lacks beyond type, title
// and generated (docs/okf-types.md, Conventions): a one-sentence
// description, tags, status, timestamp, and a # Citations section that
// names every entry of its sources.
func metaProblems(c Concept) []string {
	var out []string
	if strings.TrimSpace(c.Description) != "" && Sentences(c.Description) > 1 {
		out = append(out, "the description has more than one sentence")
	}
	if len(c.Tags) == 0 {
		out = append(out, "no tags")
	}
	switch {
	case c.Status == "":
		out = append(out, "no status (draft, stable or deprecated)")
	case !statuses[c.Status]:
		out = append(out, fmt.Sprintf("status %q is not draft, stable or deprecated", c.Status))
	}
	if c.Timestamp == "" {
		out = append(out, "no timestamp")
	} else if _, err := time.Parse(time.RFC3339, c.Timestamp); err != nil {
		out = append(out, fmt.Sprintf("timestamp %q is not an ISO 8601 time with its offset", c.Timestamp))
	}
	if len(c.Sources) > 0 {
		cit, ok := Citations(c.Body)
		if !ok {
			out = append(out, "sources without a # Citations section")
		} else {
			for _, s := range c.Sources {
				if s.Resource == "" {
					out = append(out, fmt.Sprintf("source %q without a resource", s.ID))
				} else if !strings.Contains(cit, s.Resource) {
					out = append(out, fmt.Sprintf("# Citations does not cite %s", s.Resource))
				}
			}
		}
	}
	return out
}

var citationsRe = regexp.MustCompile(`(?m)^# Citations[ \t]*$`)

// Citations is the text of a body's # Citations section, up to the next
// top-level heading, and whether it has one.
func Citations(body string) (string, bool) {
	loc := citationsRe.FindStringIndex(body)
	if loc == nil {
		return "", false
	}
	rest := body[loc[1]:]
	if i := regexp.MustCompile(`(?m)^# `).FindStringIndex(rest); i != nil {
		rest = rest[:i[0]]
	}
	return rest, true
}

var (
	sentenceEnd = regexp.MustCompile("([A-Za-z0-9_.]*)[.!?][\"')\\]]*\\s+[A-Z0-9\"(`]")
	abbrevs     = map[string]bool{"e.g": true, "i.e": true, "etc": true, "vs": true, "cf": true, "approx": true, "no": true, "No": true}
)

// Sentences counts the sentences of a text, roughly: a full stop, question
// or exclamation mark followed by a capital, a digit or a quote starts the
// next one, except after e.g., i.e., etc. and the like.
func Sentences(s string) int {
	s = oneLine(s)
	n := 1
	for _, m := range sentenceEnd.FindAllStringSubmatch(s, -1) {
		if !abbrevs[m[1]] {
			n++
		}
	}
	return n
}

// brokenLink is the target of a relative link that does not exist ("" when
// it does, or the link is not a relative file link).
func brokenLink(root, from, target string) string {
	if regexp.MustCompile(`^[a-z][a-z0-9+.-]*:`).MatchString(target) || strings.HasPrefix(target, "#") {
		return ""
	}
	p, _, _ := strings.Cut(target, "#")
	if p == "" {
		return ""
	}
	var abs string
	if strings.HasPrefix(p, "/") {
		abs = filepath.Join(root, p) // bundle-absolute
	} else {
		abs = filepath.Join(root, path.Dir(from), p)
	}
	if _, err := os.Stat(abs); err != nil {
		return target
	}
	return ""
}

// WriteIndexes writes every index.md, removing those of directories that
// no longer hold concepts, and the embed file (EmbedFile).
func WriteIndexes(root string) error {
	cs, err := Load(root)
	if err != nil {
		return err
	}
	want := Indexes(root, cs)
	_ = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && d.Name() == "index.md" {
			rel, _ := filepath.Rel(root, p)
			if _, ok := want[filepath.ToSlash(rel)]; !ok {
				_ = os.Remove(p)
			}
		}
		return nil
	})
	for p, text := range want {
		if err := os.WriteFile(filepath.Join(root, p), []byte(text), 0o644); err != nil {
			return err
		}
	}
	return WriteEmbed(root)
}
