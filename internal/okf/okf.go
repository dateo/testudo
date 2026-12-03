// Package okf reads an OKF documentation bundle: its concepts with their
// frontmatter, and a BM25 index over them. docs-check (internal/docgen)
// and the assistant (internal/assistant) share it.
package okf

import (
	"fmt"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

// Concept is one Markdown file of the bundle with its frontmatter.
type Concept struct {
	Path        string // relative to the bundle root, with "/"
	Type        string
	Title       string
	Description string
	Status      string
	Tags        []string
	Timestamp   string // the last meaningful change, ISO 8601 with offset
	Sources     []Source
	Question    string // FAQ concepts: the question as people ask it
	Generated   map[string]any
	Verified    []map[string]any // who checked it against the code, and when
	StaleAfter  string           // set when its code changed after it
	Body        string
	Err         error // the frontmatter does not parse
}

// Source is one entry of a concept's sources (OKF §5.1).
type Source struct {
	ID       string `yaml:"id"`
	Resource string `yaml:"resource"`
	Title    string `yaml:"title"`
}

// FrontmatterRe matches a concept's frontmatter.
var FrontmatterRe = regexp.MustCompile(`(?s)^---\n(.*?)\n---\n?`)

// Reserved files are not concepts (OKF §3.1).
func Reserved(name string) bool { return name == "index.md" || name == "log.md" }

// LoadFS reads every concept of a bundle held in fsys, such as the one
// embedded in the binary (package docs).
func LoadFS(fsys fs.FS) ([]Concept, error) {
	var out []Concept
	err := fs.WalkDir(fsys, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(p, ".md") || Reserved(d.Name()) {
			return nil
		}
		b, err := fs.ReadFile(fsys, p)
		if err != nil {
			return err
		}
		out = append(out, Parse(p, string(b)))
		return nil
	})
	sort.Slice(out, func(i, j int) bool { return out[i].Path < out[j].Path })
	return out, err
}

// Parse reads one concept's text.
func Parse(rel, text string) Concept {
	c := Concept{Path: rel}
	m := FrontmatterRe.FindStringSubmatch(text)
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
		Tags        []string         `yaml:"tags"`
		Timestamp   any              `yaml:"timestamp"`
		Sources     []Source         `yaml:"sources"`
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
	c.Tags, c.Sources = fm.Tags, fm.Sources
	switch t := fm.Timestamp.(type) {
	case string:
		c.Timestamp = t
	case time.Time:
		c.Timestamp = t.Format(time.RFC3339)
	}
	return c
}

// ConceptID is a concept's ID: its path without .md.
func ConceptID(path string) string { return strings.TrimSuffix(path, ".md") }

var wordRe = regexp.MustCompile(`[a-z0-9]+`)

var stop = map[string]bool{}

func init() {
	for _, w := range strings.Fields(`a an and are as at be but by can do does for from has have how i if in into is it its
		my no not of on or our so than that the their them then there these this those to too was we what when where which
		who why will with would you your me us via also only each every one all any more most other some such`) {
		stop[w] = true
	}
}

// stem is a light suffix stripper: enough for "rules" to meet "rule" and
// "replicates" to meet "replicated".
func stem(w string) string {
	w = suffix(w)
	if len(w) > 4 && strings.HasSuffix(w, "e") {
		w = w[:len(w)-1]
	}
	return w
}

func suffix(w string) string {
	switch {
	case len(w) > 5 && strings.HasSuffix(w, "ies"):
		return w[:len(w)-3] + "y"
	case len(w) > 5 && strings.HasSuffix(w, "ing"):
		return w[:len(w)-3]
	case len(w) > 4 && strings.HasSuffix(w, "ed"):
		return w[:len(w)-2]
	case len(w) > 3 && strings.HasSuffix(w, "s") && !strings.HasSuffix(w, "ss"):
		return w[:len(w)-1]
	}
	return w
}

func tokens(s string) []string {
	var out []string
	for _, w := range wordRe.FindAllString(strings.ToLower(s), -1) {
		if !stop[w] {
			out = append(out, stem(w))
		}
	}
	return out
}

// Index is a BM25 index over a bundle's concepts.
type Index struct {
	ids  []string
	tf   []map[string]float64
	lens []float64
	df   map[string]int
	avg  float64
}

// NewIndex indexes every concept but the deprecated stubs. The title and
// an FAQ's question count three times, the description twice.
func NewIndex(cs []Concept) *Index {
	ix := &Index{df: map[string]int{}}
	var total float64
	for _, c := range cs {
		if c.Err != nil || c.Status == "deprecated" {
			continue
		}
		tf := map[string]float64{}
		addAll := func(s string, w float64) {
			for _, t := range tokens(s) {
				tf[t] += w
			}
		}
		addAll(c.Title, 3)
		addAll(c.Question, 3)
		addAll(c.Description, 2)
		addAll(strings.ReplaceAll(ConceptID(c.Path), "/", " "), 1)
		addAll(c.Body, 1)
		var n float64
		for t, v := range tf {
			n += v
			ix.df[t]++
		}
		ix.ids = append(ix.ids, ConceptID(c.Path))
		ix.tf = append(ix.tf, tf)
		ix.lens = append(ix.lens, n)
		total += n
	}
	if len(ix.ids) > 0 {
		ix.avg = total / float64(len(ix.ids))
	}
	return ix
}

// Search returns the IDs of the k best concepts for a question.
func (ix *Index) Search(q string, k int) []string {
	const k1, b = 1.2, 0.75
	n := float64(len(ix.ids))
	type hit struct {
		id    string
		score float64
	}
	var hits []hit
	qt := tokens(q)
	for i, tf := range ix.tf {
		var s float64
		for _, t := range qt {
			f := tf[t]
			if f == 0 {
				continue
			}
			df := float64(ix.df[t])
			idf := math.Log(1 + (n-df+0.5)/(df+0.5))
			s += idf * f * (k1 + 1) / (f + k1*(1-b+b*ix.lens[i]/ix.avg))
		}
		if s > 0 {
			hits = append(hits, hit{ix.ids[i], s})
		}
	}
	sort.Slice(hits, func(i, j int) bool {
		if hits[i].score != hits[j].score {
			return hits[i].score > hits[j].score
		}
		return hits[i].id < hits[j].id
	})
	var out []string
	for i := 0; i < len(hits) && i < k; i++ {
		out = append(out, hits[i].id)
	}
	return out
}

// EvalFile is where the set lives, relative to the bundle.
const EvalFile = "development/doc-eval.yaml"

// EvalQuestion is one entry of the set.
type EvalQuestion struct {
	ID       string   `yaml:"id"`
	Question string   `yaml:"question"`
	Answer   string   `yaml:"answer"`
	Concepts []string `yaml:"concepts"`
}

// LoadEval reads the set.
func LoadEval(root string) ([]EvalQuestion, error) {
	b, err := os.ReadFile(filepath.Join(root, EvalFile))
	if err != nil {
		return nil, err
	}
	var f struct {
		Questions []EvalQuestion `yaml:"questions"`
	}
	if err := yaml.Unmarshal(b, &f); err != nil {
		return nil, fmt.Errorf("%s: %w", EvalFile, err)
	}
	return f.Questions, nil
}
