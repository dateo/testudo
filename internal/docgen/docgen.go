// Package docgen keeps docs/ a valid Open Knowledge Format bundle (prompt
// 18, docs/development/documentation-audit.md): it writes the index.md of
// every directory and the root log.md, and checks every concept: its
// frontmatter, its type against docs/okf-types.md, its description and
// its links.
package docgen

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

// Concept is one Markdown file of the bundle with its frontmatter.
type Concept struct {
	Path        string // relative to the bundle root, with "/"
	Type        string
	Title       string
	Description string
	Status      string
	Question    string // FAQ concepts: the question as people ask it
	Generated   map[string]any
	Verified    []map[string]any // who checked it against the code, and when
	StaleAfter  string           // set when its code changed after it
	Body        string
	Err         error // the frontmatter does not parse
}

var fmRe = regexp.MustCompile(`(?s)^---\n(.*?)\n---\n?`)

// reserved files are not concepts (OKF §3.1).
func reserved(name string) bool { return name == "index.md" || name == "log.md" }

// Load reads every concept under root.
func Load(root string) ([]Concept, error) { return LoadFS(os.DirFS(root)) }

// LoadFS reads every concept of a bundle held in fsys, such as the one
// embedded in the binary (package docs).
func LoadFS(fsys fs.FS) ([]Concept, error) {
	var out []Concept
	err := fs.WalkDir(fsys, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(p, ".md") || reserved(d.Name()) {
			return nil
		}
		b, err := fs.ReadFile(fsys, p)
		if err != nil {
			return err
		}
		out = append(out, parse(p, string(b)))
		return nil
	})
	sort.Slice(out, func(i, j int) bool { return out[i].Path < out[j].Path })
	return out, err
}

func parse(rel, text string) Concept {
	c := Concept{Path: rel}
	m := fmRe.FindStringSubmatch(text)
	if m == nil {
		c.Err = fmt.Errorf("no frontmatter")
		c.Body = text
		return c
	}
	c.Body = text[len(m[0]):]
	var fm struct {
		Type        string           `yaml:"type"`
		Title       string           `yaml:"title"`
		Description string           `yaml:"description"`
		Status      string           `yaml:"status"`
		Question    string           `yaml:"question"`
		Generated   map[string]any   `yaml:"generated"`
		Verified    []map[string]any `yaml:"verified"`
		StaleAfter  string           `yaml:"stale_after"`
	}
	if err := yaml.Unmarshal([]byte(m[1]), &fm); err != nil {
		c.Err = fmt.Errorf("frontmatter: %w", err)
		return c
	}
	c.Type, c.Title, c.Description, c.Status, c.Question, c.Generated = fm.Type, fm.Title, fm.Description, fm.Status, fm.Question, fm.Generated
	c.Verified, c.StaleAfter = fm.Verified, fm.StaleAfter
	return c
}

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
		if by, _ := c.Generated["by"].(string); by == "" && c.Status != "deprecated" {
			add(c.Path, "no generated.by: say who wrote it (process:docgen, docs-agent/<n> or human:<id>)")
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
