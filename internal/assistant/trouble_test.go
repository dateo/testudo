package assistant

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/noahzmr/testudo/internal/assistant/llm"
	"github.com/noahzmr/testudo/internal/confstore"
	"github.com/noahzmr/testudo/internal/model"
)

func TestIntents(t *testing.T) {
	for q, want := range map[string]string{
		"Where do I change DHCP for VLAN 30?":                    "navigate",
		"How do I make an internal web server reachable?":        "docs",
		"Why did we choose Traefik over a native proxy?":         "docs",
		"Why can my laptop 10.1.0.25 not reach web-01?":          "troubleshoot-core",
		"Users in building B say the internet is slow":           "troubleshoot-core",
		"Which rules use the host web-01?":                       "explain",
		"What does the rule lan-to-web on our firewall allow?":   "explain",
		"What is a policy set?":                                  "docs",
		"Warum ist das Internet bei unseren Nutzern so langsam?": "troubleshoot-core",
		"Allow the office to reach db-01 on 5432":                "propose",
		"Put printers on VLAN 30 by MAC":                         "propose",
		"Give the finance group the staff role":                  "propose",
		"Quarantine devices with MAC prefix de:ad:be":            "propose",
	} {
		if got := intents(Question{Text: q})[0]; got != want {
			t.Errorf("%q: %s, want %s", q, got, want)
		}
	}
	if got := intents(Question{Text: "Why does it fail?", Selection: "Host web-01"})[0]; got != "troubleshoot-core" {
		t.Errorf("a trouble question about a selected object: %s", got)
	}
}

func fixtureReads(t *testing.T) *Reads {
	t.Helper()
	st, err := confstore.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	for _, e := range []model.Entity{
		&model.Zone{Meta: model.Meta{Name: "lan"}, DefaultAction: "drop"},
		&model.Host{Meta: model.Meta{Name: "web-01", Description: "The intranet"}, Addresses: []string{"10.2.0.10"}},
	} {
		if _, err := st.Create(context.Background(), "t", e); err != nil {
			t.Fatal(err)
		}
	}
	return &Reads{State: st.Current}
}

// steps plays tool calls one per round, then answers with ans built from
// the last tool output.
func steps(calls []llm.ToolCall, ans func(last string) map[string]any) llm.Func {
	return func(r llm.Request) (llm.Response, error) {
		n := 0
		for _, m := range r.Messages {
			if m.Role == "tool" {
				n++
			}
		}
		if n < len(calls) {
			return llm.Response{Message: llm.Message{ToolCalls: []llm.ToolCall{calls[n]}}}, nil
		}
		return llm.Response{Message: llm.Message{ToolCalls: []llm.ToolCall{call("answer", ans(r.Messages[len(r.Messages)-1].Content))}}}, nil
	}
}

func TestReadToolsActAsThePerson(t *testing.T) {
	q := "Why can my laptop not reach web-01?"
	m := steps([]llm.ToolCall{call("search_objects", map[string]string{"query": "web-01"})}, func(last string) map[string]any {
		id := ""
		if i := strings.Index(last, "- obj:"); i >= 0 {
			id = strings.Fields(last[i+2:])[0]
		}
		return map[string]any{"text": "web-01 is in the configuration.", "evidence": []string{id, "obj:made-up"}}
	})
	s, au, _ := service(t, local(), m)
	s.Reads = fixtureReads(t)
	tr, err := s.Ask(context.Background(), alice, "", Question{Text: q}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(tr.A2UI, `"EvidenceList"`) || !strings.Contains(tr.A2UI, "host web-01") {
		t.Fatalf("no evidence for web-01: %s", tr.A2UI)
	}
	if !strings.Contains(tr.A2UI, "Not verified") {
		t.Fatal("a made-up ID was not marked")
	}
	if !strings.Contains(au.all(), `"tool":"search_objects"`) {
		t.Fatal("the tool call was not audited")
	}

	// A person who may not see hosts finds nothing.
	bob := Principal{UserID: "u-bob", Name: "bob", Perms: []string{"settings.assistant:view", "services:read"}}
	tr, err = s.Ask(context.Background(), bob, "", Question{Text: q}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(tr.A2UI, "host web-01") {
		t.Fatal("bob was shown a host he may not see")
	}
}

func TestADiagnosisNeedsTheFirewallsRead(t *testing.T) {
	m := steps([]llm.ToolCall{call("policy_lookup", map[string]any{"src": "10.1.0.25", "dst": "10.2.0.10", "port": 443})}, func(last string) map[string]any {
		return map[string]any{"text": "The firewall blocks it.", "diagnosis": "lookup:1"}
	})
	s, _, _ := service(t, local(), m)
	s.Reads = fixtureReads(t)
	bob := Principal{UserID: "u-bob", Name: "bob", Perms: []string{"settings.assistant:view", "services:read"}}
	tr, err := s.Ask(context.Background(), bob, "", Question{Text: "Why can my laptop 10.1.0.25 not reach 10.2.0.10?"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(tr.Steps, `"denied":"firewall.filter_rule:view"`) {
		t.Fatalf("policy_lookup was not refused: %s", tr.Steps)
	}
	if strings.Contains(tr.A2UI, `"DiagnoseResult"`) {
		t.Fatal("a diagnosis without a check")
	}
	if !strings.Contains(tr.A2UI, "No evidence") {
		t.Fatalf("a trouble answer without evidence is not marked: %s", tr.A2UI)
	}
}

func TestAToolNotOfferedIsNotRun(t *testing.T) {
	// A documentation question offers no read tools; a model that calls
	// one anyway is told there is none, and nothing is read.
	m := steps([]llm.ToolCall{call("search_objects", map[string]string{"query": "web-01"})}, func(last string) map[string]any {
		return map[string]any{"text": fmt.Sprint(strings.Contains(last, "There is no tool"))}
	})
	s, _, _ := service(t, local(), m)
	s.Reads = fixtureReads(t)
	tr, err := s.Ask(context.Background(), alice, "", Question{Text: "How do I make a server reachable?"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(tr.Answer, "true") || strings.Contains(tr.A2UI, "web-01") {
		t.Fatalf("answer %q: the tool ran", tr.Answer)
	}
}

// TestDynamicDNSQuestions: a name that does not follow the line goes to
// dynamic_dns_state first; how dynamic DNS works goes to the documentation
// (ADR 0035).
func TestDynamicDNSQuestions(t *testing.T) {
	for q, want := range map[string]string{
		"My name points at the old address":            "troubleshoot-names",
		"Why does dyndns not update home.example.org?": "troubleshoot-names",
		"Our IP changed and the NetBox name is wrong":  "troubleshoot-names",
		"How do I set up dynamic DNS for a home line?": "docs",
		"What is dynamic DNS?":                         "docs",
		"Where do I change the dynamic DNS provider?":  "navigate",
	} {
		if got := intents(Question{Text: q})[0]; got != want {
			t.Errorf("%q: %s, want %s", q, got, want)
		}
	}
}
