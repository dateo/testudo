package docgen

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

// The evaluation set (prompt 18, step 2.10): questions people ask, the
// answer and the concepts that hold it, in development/doc-eval.yaml. A
// plain BM25 retriever over the bundle stands in for whatever an assistant
// uses: when it cannot find a question's concept in its top five, the
// concept is badly titled, badly described or missing.

// EvalFile is where the set lives, relative to the bundle.
const EvalFile = "development/doc-eval.yaml"

// The thresholds of the check.
const (
	EvalMinQuestions = 150
	EvalTopK         = 5
	EvalMinRecall    = 0.90
)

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

// EvalResult is the outcome of running the set.
type EvalResult struct {
	Questions, Found int
	Misses           []string // "q012: <question> -> got a, b, c"
}

// Recall is the share of questions with a concept of theirs in the top k.
func (r EvalResult) Recall() float64 {
	if r.Questions == 0 {
		return 0
	}
	return float64(r.Found) / float64(r.Questions)
}

// RunEval runs every question against the index.
func RunEval(cs []Concept, qs []EvalQuestion) EvalResult {
	ix := NewIndex(cs)
	r := EvalResult{Questions: len(qs)}
	for _, q := range qs {
		got := ix.Search(q.Question, EvalTopK)
		ok := false
		for _, g := range got {
			for _, want := range q.Concepts {
				if g == want {
					ok = true
				}
			}
		}
		if ok {
			r.Found++
		} else {
			r.Misses = append(r.Misses, fmt.Sprintf("%s: %s -> %s", q.ID, q.Question, strings.Join(got, ", ")))
		}
	}
	return r
}

// evalProblems: too few questions, a question without its answer or
// concepts, a concept that is gone, a Technology concept no question asks
// about, and a recall under the threshold.
func evalProblems(root string, cs []Concept) ([]Problem, error) {
	qs, err := LoadEval(root)
	if err != nil {
		return nil, err
	}
	var out []Problem
	add := func(f string, a ...any) { out = append(out, Problem{EvalFile, fmt.Sprintf(f, a...)}) }
	if len(qs) < EvalMinQuestions {
		add("%d questions; at least %d", len(qs), EvalMinQuestions)
	}
	have := map[string]Concept{}
	for _, c := range cs {
		have[ConceptID(c.Path)] = c
	}
	asked := map[string]bool{}
	seen := map[string]bool{}
	for _, q := range qs {
		if q.ID == "" || seen[q.ID] {
			add("a question without an ID of its own: %q", q.Question)
		}
		seen[q.ID] = true
		if strings.TrimSpace(q.Question) == "" || strings.TrimSpace(q.Answer) == "" || len(q.Concepts) == 0 {
			add("%s: a question needs its question, answer and concepts", q.ID)
		}
		for _, id := range q.Concepts {
			c, ok := have[id]
			if !ok || c.Status == "deprecated" {
				add("%s: concept %s is not in the bundle", q.ID, id)
			}
			asked[id] = true
		}
	}
	for _, c := range cs {
		if c.Type == "Technology" && !asked[ConceptID(c.Path)] {
			add("no question asks about the technology %s", ConceptID(c.Path))
		}
	}
	r := RunEval(cs, qs)
	if r.Recall() < EvalMinRecall {
		add("retrieval finds a concept of %d of %d questions in the top %d (%.1f %%, needs %.0f %%); misses:\n  %s",
			r.Found, r.Questions, EvalTopK, 100*r.Recall(), 100*EvalMinRecall, strings.Join(r.Misses, "\n  "))
	}
	return out, nil
}
