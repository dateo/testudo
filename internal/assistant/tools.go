package assistant

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strings"

	"github.com/noahzmr/testudo/internal/assistant/llm"
	"github.com/noahzmr/testudo/internal/model"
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

// ObjectHit is an object of the model a person may see, found by its name.
type ObjectHit struct {
	Kind model.Kind
	ID   string
	Name string
}

// navTools are the navigation tools (slice 2).
func navTools(nav *Navigation) []Tool {
	find := Tool{
		Name: "find_page",
		Description: "Find the console page for a question (where something is set or shown). Returns page IDs with their path, what each shows and the fields a filter may name; " +
			"with object, also the objects of that name the person may open. Put the page IDs (and object IDs) in answer.navigate.",
		Params: json.RawMessage(`{"type":"object","properties":{` +
			`"query":{"type":"string","description":"What the person wants to see or change, in their words"},` +
			`"kind":{"type":"string","description":"The kind of object if the question names one, such as filter_rule, host, dhcp_scope"},` +
			`"object":{"type":"string","description":"The name of an object the question names, such as web-01"}},` +
			`"required":["query"],"additionalProperties":false}`),
		Resource: "settings.assistant", Action: "view", Sensitivity: "none", Risk: "low", Intents: []string{"navigate"}, TextArgs: []string{"query", "object"},
		Run: func(ctx context.Context, t *turn, args json.RawMessage) (Result, error) {
			var a struct{ Query, Kind, Object string }
			if err := json.Unmarshal(args, &a); err != nil || strings.TrimSpace(a.Query) == "" {
				return Result{}, fmt.Errorf("find_page needs a query")
			}
			hits := nav.Search(a.Query+" "+strings.ReplaceAll(a.Kind, "_", " "), 8)
			if k, ok := model.Lookup(a.Kind); ok {
				if tg, ok := nav.OfKind(k.Kind); ok {
					hits = append([]Target{tg}, hits...)
				}
			}
			var b strings.Builder
			var ids []string
			seen := map[string]bool{}
			shown := 0
			for i, tg := range hits {
				if seen[tg.ID] || shown == 6 {
					continue
				}
				seen[tg.ID] = true
				if need := tg.Needs(t.p.Perms); need != "" {
					fmt.Fprintf(&b, "- not permitted: %s (%s) needs %s:view\n", tg.ID, strings.Join(tg.Path, " › "), need)
					if i == 0 {
						tg.Perm = need
						t.denied = append(t.denied, tg)
					}
					continue
				}
				shown++
				fmt.Fprintf(&b, "- %s | %s | %s\n", tg.ID, strings.Join(tg.Path, " › "), tg.Doc)
				if len(tg.Fields) > 0 {
					fmt.Fprintf(&b, "  filter fields: %s\n", strings.Join(someFields(tg.Fields, 30), ", "))
				}
				t.targets[tg.ID] = tg
				ids = append(ids, tg.ID)
			}
			if a.Object != "" && t.objects != nil {
				var kinds []model.Kind
				if k, ok := model.Lookup(a.Kind); ok {
					kinds = append(kinds, k.Kind)
				}
				for _, id := range ids {
					if tg := t.targets[id]; tg.Kind != "" && len(kinds) < 3 {
						kinds = append(kinds, tg.Kind)
					}
				}
				found := 0
				for _, k := range uniqKinds(kinds) {
					for _, o := range t.objects(t.p, k, a.Object, 5) {
						tg, ok := nav.OfKind(o.Kind)
						if !ok || found == 5 {
							continue
						}
						found++
						t.found["obj:"+o.ID] = o
						t.targets[tg.ID] = tg
						fmt.Fprintf(&b, "- object obj:%s | %s %q | on %s\n", o.ID, strings.ReplaceAll(string(o.Kind), "_", " "), o.Name, tg.ID)
						ids = append(ids, "obj:"+o.ID)
					}
				}
				if found == 0 {
					fmt.Fprintf(&b, "No object named %q that the person may open.\n", a.Object)
				}
			}
			if shown == 0 && len(t.denied) == 0 {
				b.WriteString("No page fits.\n")
			}
			return Result{ForModel: t.data("find_page", b.String()), IDs: ids, Label: fmt.Sprintf("Looked for the page for %q", a.Query)}, nil
		},
	}
	return []Tool{find}
}

func someFields(m map[string]bool, n int) []string {
	var out []string
	for f := range m {
		if f != "id" && f != "version" && !strings.HasSuffix(f, "_at") && !strings.HasSuffix(f, "_by") {
			out = append(out, f)
		}
	}
	sort.Strings(out)
	if len(out) > n {
		out = out[:n]
	}
	return out
}

func uniqKinds(ks []model.Kind) []model.Kind {
	seen := map[model.Kind]bool{}
	var out []model.Kind
	for _, k := range ks {
		if !seen[k] {
			seen[k] = true
			out = append(out, k)
		}
	}
	return out
}

// ForAll are the tools of several intents, the first intent's first, at
// most n.
func (r *Registry) ForAll(intents []string, n int) []Tool {
	var out []Tool
	seen := map[string]bool{}
	for _, i := range intents {
		for _, t := range r.For(i, n) {
			if !seen[t.Name] && len(out) < n {
				seen[t.Name] = true
				out = append(out, t)
			}
		}
	}
	return out
}

// intents route a question to its tools (AI2): deterministic, from the
// question's words. A question about something that does not work gets
// the troubleshooting tools first, then the pages; any other question the
// documentation and the pages. The smallest class gets the first intent's
// tools whole.
//
// Troubleshooting needs a trouble word and something of this
// installation: an address, a selected object, or words such as "my",
// "users", "host". Its core tools come first, then the documentation (a
// cause is often explained there), then the rest; so the smallest class
// gets the core five and the documentation.
func intents(q Question) []string {
	switch {
	case ddnsRe.MatchString(q.Text) && !proposeRe.MatchString(q.Text) && !navRe.MatchString(q.Text) && !howRe.MatchString(q.Text) &&
		!(whatRe.MatchString(q.Text) && !troubleRe.MatchString(q.Text)):
		// A name that follows a changing address (ADR 0035): its state on
		// this node first, then the documentation (the FAQ names every
		// cause), then the usual checks.
		return []string{"troubleshoot-names", "docs", "troubleshoot-core", "troubleshoot", "navigate"}
	case proposeRe.MatchString(q.Text):
		return []string{"propose", "troubleshoot-core", "docs", "explain", "navigate"}
	case navRe.MatchString(q.Text):
		return []string{"navigate", "docs", "troubleshoot"}
	case howRe.MatchString(q.Text):
		return []string{"docs", "navigate", "troubleshoot"}
	case whatRe.MatchString(q.Text) && !troubleRe.MatchString(q.Text) && (installRe.MatchString(q.Text) || q.Selection != ""):
		return []string{"explain", "docs", "troubleshoot", "navigate"}
	case troubleRe.MatchString(q.Text) && (installRe.MatchString(q.Text) || q.Selection != ""):
		return []string{"troubleshoot-core", "docs", "troubleshoot", "navigate"}
	}
	return []string{"docs", "navigate", "troubleshoot"}
}

// proposeRe: a request to change the firewall ("allow the finance group
// to reach the ERP", "block 203.0.113.0/24", "open port 443 to web-01").
var proposeRe = regexp.MustCompile(`(?i)^\s*(please\s+)?(allow|permit|block|deny|reject|drop|open (port|up)|close port|let |create (a |an )?(firewall |nac |network access )?(rule|policy)|add (a |an )?(firewall |nac |network access )?(rule|policy)|draft (a |an )?(rule|policy)|put .+ (on|in|into) (vlan|the role|role)|move .+ to vlan|give .+ (the )?role|quarantine|send .+ to registration|erlaube|sperre|blockiere|öffne port|lege .*(regel|vlan)|weise .* zu)`)

var howRe = regexp.MustCompile(`(?i)^\s*(how|wie)\b`)

// ddnsRe: a question about a name that should follow the line's address
// ("my name points at the old address", "dyndns does not update").
var ddnsRe = regexp.MustCompile(`(?i)(\bdyn(amic)?[ -]?dns\b|\bddns\b|\bdyndns\b|\bduckdns\b|\bpoints? (at|to) (the |an )?old\b|\bold (ip|address)\b|\b(ip|address) (has )?changed\b|\bhome line\b|\bnot updat(ed|ing)\b|\balte (ip|adresse)\b)`)

// whatRe: a question about something of this installation ("what does the
// rule … allow", "which rules use web-01") is answered from its objects.
var whatRe = regexp.MustCompile(`(?i)^\s*(what|which|was|welche)\b`)

var installRe = regexp.MustCompile(`(?i)(\b\d{1,3}(\.\d{1,3}){3}\b|\b[0-9a-f]{1,4}(:[0-9a-f]{0,4}){2,7}\b|\b(my|our|this|these|unser\w*|mein\w*|users?|clients?|building|office|host|server|printer|laptop|phone|device|wi-?fi|wlan|internet|gateway|vpn|shop|database|firewall)\b|\b[a-z][a-z0-9]*-\d+\b)`)

var navRe = regexp.MustCompile(`(?i)^\s*(where|which page|show me|open|go to|take me|wo |welche seite|zeig|öffne|geh)`)

var troubleRe = regexp.MustCompile(`(?i)\b(why|can'?t|cannot|can not|unable|reach|reachable|blocked|blocking|block|denied|dropp?(ed|ing)?|slow|lag|loss|timeout|times out|fails?|failing|broken|not work|doesn'?t work|isn'?t working|down|ping|connect|troubleshoot|diagnose|warum|erreich|blockiert|langsam|geht nicht|funktioniert nicht|kaputt)\b`)
