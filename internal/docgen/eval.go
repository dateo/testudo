package docgen

import (
	"fmt"
	"github.com/noahzmr/testudo/internal/okf"
	"strings"
)

// The evaluation set (prompt 18, step 2.10): questions people ask, the
// answer and the concepts that hold it, in development/doc-eval.yaml. A
// plain BM25 retriever over the bundle stands in for whatever an assistant
// uses: when it cannot find a question's concept in its top five, the
// concept is badly titled, badly described or missing.

// EvalFile is where the set lives, relative to the bundle.
const EvalFile = okf.EvalFile

// The thresholds of the check.
const (
	EvalMinQuestions = 150
	EvalTopK         = 5
	EvalMinRecall    = 0.90
)

// EvalQuestion is one entry of the set.
type EvalQuestion = okf.EvalQuestion

// LoadEval reads the set.
func LoadEval(root string) ([]EvalQuestion, error) { return okf.LoadEval(root) }

// ConceptID is a concept's ID: its path without .md.
func ConceptID(path string) string { return okf.ConceptID(path) }

// Index is a BM25 index over a bundle's concepts.
type Index = okf.Index

// NewIndex indexes every concept but the deprecated stubs.
func NewIndex(cs []Concept) *Index { return okf.NewIndex(cs) }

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
