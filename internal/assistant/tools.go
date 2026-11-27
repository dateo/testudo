package assistant

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/noahzmr/testudo/internal/assistant/llm"
)

// Tool is one thing the assistant may do for a person (ADR 0034, AI2). It
// declares the permission it needs, the most sensitive data it returns
// and its risk; a tool without them is not registered.
type Tool struct {
	Name        string
	Description string
	Params      json.RawMessage
	Resource    string // the permission resource
	Action      string // and action
	Sensitivity string // none, personal or secret: the most its results hold
	Risk        string // low, medium or high
	Intents     []string
	// TextArgs are arguments that carry the person's words; the audit log
	// keeps them only where the site opts in (AI6).
	TextArgs []string
	Run      func(ctx context.Context, t *turn, args json.RawMessage) (Result, error)
}

// Result is what a tool returns: the text the model reads (wrapped as
// data), the IDs it returned (which may be cited) and a short label for
// the person.
type Result struct {
	ForModel string
	IDs      []string
	Label    string
}

// Registry holds the tools.
type Registry struct{ tools map[string]Tool }

// NewRegistry checks and holds tools.
func NewRegistry(ts ...Tool) (*Registry, error) {
	r := &Registry{tools: map[string]Tool{}}
	for _, t := range ts {
		if t.Name == "" || t.Resource == "" || t.Action == "" || t.Run == nil || len(t.Params) == 0 {
			return nil, fmt.Errorf("tool %q lacks a name, permission, parameters or function", t.Name)
		}
		switch t.Sensitivity {
		case "none", "personal", "secret":
		default:
			return nil, fmt.Errorf("tool %s: sensitivity %q", t.Name, t.Sensitivity)
		}
		switch t.Risk {
		case "low", "medium", "high":
		default:
			return nil, fmt.Errorf("tool %s: risk %q", t.Name, t.Risk)
		}
		if t.Sensitivity == "secret" {
			return nil, fmt.Errorf("tool %s returns secrets: no tool may", t.Name)
		}
		if _, dup := r.tools[t.Name]; dup {
			return nil, fmt.Errorf("tool %s twice", t.Name)
		}
		r.tools[t.Name] = t
	}
	return r, nil
}

// For are the tools of an intent, at most n, in a stable order.
func (r *Registry) For(intent string, n int) []Tool {
	var out []Tool
	for _, t := range r.tools {
		for _, i := range t.Intents {
			if i == intent {
				out = append(out, t)
				break
			}
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	if len(out) > n {
		out = out[:n]
	}
	return out
}

// Get is a tool by name.
func (r *Registry) Get(name string) (Tool, bool) { t, ok := r.tools[name]; return t, ok }

func (t Tool) def() llm.Tool {
	return llm.Tool{Type: "function", Function: llm.FunctionDef{Name: t.Name, Description: t.Description, Parameters: t.Params}}
}

// digest is what a turn keeps of a tool call: never the result's body.
type digest struct {
	Tool   string          `json:"tool"`
	Args   json.RawMessage `json:"args,omitempty"`
	IDs    []string        `json:"ids,omitempty"`
	Size   int             `json:"size"`
	Hash   string          `json:"hash,omitempty"`
	Label  string          `json:"label"`
	Error  string          `json:"error,omitempty"`
	Denied string          `json:"denied,omitempty"`
	MS     int64           `json:"ms"`
}

func hashOf(s string) string {
	h := sha256.Sum256([]byte(s))
	return hex.EncodeToString(h[:6])
}

// docsTools are the documentation tools (slice 1). The bundle is the
// product's documentation: anyone who may ask the assistant may read it.
func docsTools(lib *Library) []Tool {
	search := Tool{
		Name:        "docs_search",
		Description: "Find documentation concepts about a question. Returns concept IDs, titles and descriptions; read one with docs_get before citing it.",
		Params:      json.RawMessage(`{"type":"object","properties":{"query":{"type":"string","description":"The question or its key words"}},"required":["query"],"additionalProperties":false}`),
		Resource:    "settings.assistant", Action: "view", Sensitivity: "none", Risk: "low", Intents: []string{"docs"}, TextArgs: []string{"query"},
		Run: func(ctx context.Context, t *turn, args json.RawMessage) (Result, error) {
			var a struct {
				Query string `json:"query"`
			}
			if err := json.Unmarshal(args, &a); err != nil || strings.TrimSpace(a.Query) == "" {
				return Result{}, fmt.Errorf("docs_search needs a query")
			}
			hits := lib.Search(a.Query, 8)
			var b strings.Builder
			var ids []string
			for _, h := range hits {
				fmt.Fprintf(&b, "- %s: %s. %s\n", h.ID, h.Title, h.Description)
				ids = append(ids, h.ID)
			}
			if len(hits) == 0 {
				b.WriteString("No concept fits.\n")
			}
			return Result{ForModel: t.data("docs_search", b.String()), IDs: ids, Label: fmt.Sprintf("Searched the documentation for %q", a.Query)}, nil
		},
	}
	get := Tool{
		Name:        "docs_get",
		Description: "Read a documentation concept by its ID (from docs_search). Only concepts read this way may be cited.",
		Params:      json.RawMessage(`{"type":"object","properties":{"id":{"type":"string","description":"The concept ID such as architecture/config-pipeline"}},"required":["id"],"additionalProperties":false}`),
		Resource:    "settings.assistant", Action: "view", Sensitivity: "none", Risk: "low", Intents: []string{"docs"},
		Run: func(ctx context.Context, t *turn, args json.RawMessage) (Result, error) {
			var a struct {
				ID string `json:"id"`
			}
			if err := json.Unmarshal(args, &a); err != nil || a.ID == "" {
				return Result{}, fmt.Errorf("docs_get needs an id")
			}
			p, ok := lib.Get(a.ID, t.limits.docChars)
			if !ok {
				return Result{ForModel: t.data("docs_get", "No concept "+a.ID+". Use an ID from docs_search."), Label: "Looked for " + a.ID}, nil
			}
			t.read[p.ID] = p
			head := fmt.Sprintf("Concept %s: %s (%s; %s", p.ID, p.Title, p.Type, strings.ReplaceAll(p.Trust, "_", " "))
			if p.Stale {
				head += "; older than its code"
			}
			head += ")\n\n"
			body := p.Body
			if p.Truncated {
				body += "\n[cut here]"
			}
			return Result{ForModel: t.data("docs:"+p.ID, head+body), IDs: []string{p.ID}, Label: "Read " + p.Title}, nil
		},
	}
	return []Tool{search, get}
}

// auditArgs are a call's arguments as the audit log keeps them: the
// person's words replaced unless the site keeps them.
func (t Tool) auditArgs(args json.RawMessage, keepText bool) json.RawMessage {
	if keepText || len(t.TextArgs) == 0 || len(args) == 0 {
		return args
	}
	var m map[string]any
	if json.Unmarshal(args, &m) != nil {
		return nil
	}
	for _, k := range t.TextArgs {
		if _, ok := m[k]; ok {
			m[k] = "[words of the question]"
		}
	}
	b, _ := json.Marshal(m)
	return b
}
