package assistant

import (
	"io/fs"
	"strings"

	"github.com/noahzmr/testudo/internal/docgen"
)

// Library is the documentation the assistant reads and cites: the OKF
// bundle embedded in the binary (package docs), searched with the same
// BM25 index docs-check evaluates (ADR 0034, AI2: no vector store).
type Library struct {
	byID  map[string]docgen.Concept
	index *docgen.Index
}

// notForAnswers are parts of the bundle written for those who build
// Testudo, not those who run it: design-system cards, research reports,
// audits and history. They would crowd out the product's concepts.
var notForAnswers = []string{"development/design-system/", "ai/", "references/history/", "references/audits/"}

// NewLibrary indexes a bundle.
func NewLibrary(fsys fs.FS) (*Library, error) {
	all, err := docgen.LoadFS(fsys)
	if err != nil {
		return nil, err
	}
	var cs []docgen.Concept
	for _, c := range all {
		keep := c.Err == nil
		for _, p := range notForAnswers {
			if strings.HasPrefix(c.Path, p) {
				keep = false
			}
		}
		if keep {
			cs = append(cs, c)
		}
	}
	l := &Library{byID: map[string]docgen.Concept{}, index: docgen.NewIndex(cs)}
	for _, c := range cs {
		l.byID[docgen.ConceptID(c.Path)] = c
	}
	return l, nil
}

// Hit is a search result.
type Hit struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Type        string `json:"type"`
}

// Search returns the k concepts that fit a question best.
func (l *Library) Search(q string, k int) []Hit {
	var out []Hit
	for _, id := range l.index.Search(q, k) {
		c := l.byID[id]
		out = append(out, Hit{ID: id, Title: c.Title, Description: c.Description, Type: c.Type})
	}
	return out
}

// Page is a concept as the assistant reads it.
type Page struct {
	ID        string
	Title     string
	Type      string
	Trust     string // verified or not_reviewed
	Stale     bool   // its code changed after it
	Body      string
	Truncated bool
}

// Get reads a concept, its body cut to max characters.
func (l *Library) Get(id string, max int) (Page, bool) {
	id = strings.TrimSuffix(strings.TrimPrefix(strings.TrimPrefix(id, "docs:"), "/"), ".md")
	c, ok := l.byID[id]
	if !ok {
		return Page{}, false
	}
	p := Page{ID: id, Title: c.Title, Type: c.Type, Trust: "not_reviewed", Stale: c.StaleAfter != "", Body: strings.TrimSpace(c.Body)}
	if len(c.Verified) > 0 {
		p.Trust = "verified"
	}
	if r := []rune(p.Body); max > 0 && len(r) > max {
		p.Body, p.Truncated = string(r[:max]), true
	}
	return p, true
}
