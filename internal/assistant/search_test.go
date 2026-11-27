package assistant

import (
	"testing"

	"github.com/noahzmr/testudo/internal/docgen"
)

// The documentation's evaluation set (prompt 18): what docs_search shows
// the model (eight concepts) holds an answer's concept for at least 90 %
// of the questions. Builders' pages (design system, research, audits,
// history) are left out of the library and hold none of them.
func TestSearchFindsTheEvaluationConcepts(t *testing.T) {
	qs, err := docgen.LoadEval("../../docs")
	if err != nil {
		t.Fatal(err)
	}
	found := 0
	for _, q := range qs {
		hit := false
		for _, h := range library(t).Search(q.Question, 8) {
			for _, c := range q.Concepts {
				hit = hit || h.ID == c
			}
		}
		if hit {
			found++
		}
	}
	if r := float64(found) / float64(len(qs)); r < 0.9 {
		t.Fatalf("docs_search finds a concept for %d of %d questions (%.0f %%)", found, len(qs), 100*r)
	}
}
