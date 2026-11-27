package assistant

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/noahzmr/testudo/internal/a2ui"
	"github.com/noahzmr/testudo/internal/assistant/llm"
	"github.com/noahzmr/testudo/internal/model"
)

// navScript answers like a small model: find_page with the question, then
// answer with what nav returns given the tool's output.
func navScript(findArgs map[string]string, nav func(out string) []map[string]string) llm.Func {
	return func(r llm.Request) (llm.Response, error) {
		last := r.Messages[len(r.Messages)-1]
		if last.Role == "user" {
			return llm.Response{Message: llm.Message{ToolCalls: []llm.ToolCall{call("find_page", findArgs)}}}, nil
		}
		return llm.Response{Message: llm.Message{ToolCalls: []llm.ToolCall{call("answer", map[string]any{"text": "That is set on this page.", "navigate": nav(last.Content)})}}}, nil
	}
}

// buttons are the NavigateButtons of a turn's surface, and its banners' titles.
func buttons(t *testing.T, a2 string) ([]map[string]any, []string) {
	t.Helper()
	var msgs []a2ui.Message
	if err := json.Unmarshal([]byte(a2), &msgs); err != nil || len(msgs) != 1 {
		t.Fatalf("surface %s: %v", a2, err)
	}
	var nbs []map[string]any
	var banners []string
	for _, c := range msgs[0].CreateSurface.Components {
		switch c.Type {
		case "NavigateButton":
			nbs = append(nbs, c.Props)
		case "Banner":
			banners = append(banners, c.Props["title"].(string))
		}
	}
	return nbs, banners
}

func TestANavigationAnswer(t *testing.T) {
	m := navScript(map[string]string{"query": "rules that allow traffic to web-01", "kind": "filter_rule"}, func(string) []map[string]string {
		return []map[string]string{{"page": "page:filter-rules", "filter": "action:accept web-01 password:x"}}
	})
	s, au, _ := service(t, local(), m)
	tr, err := s.Ask(context.Background(), alice, "", Question{Text: "Show me rules that allow traffic to web-01"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	nbs, banners := buttons(t, tr.A2UI)
	if len(nbs) != 1 || nbs[0]["route"] != "#/filter-rules" || nbs[0]["primary"] != true {
		t.Fatalf("buttons %v", nbs)
	}
	if q := nbs[0]["query"].(string); !strings.Contains(q, "action%3Aaccept") || !strings.Contains(q, "web-01") || strings.Contains(q, "password") {
		t.Fatalf("query %q", q)
	}
	if len(banners) != 0 {
		t.Fatalf("banners %v: a navigation answer needs no sources", banners)
	}
	if strings.Contains(au.all(), "web-01") {
		t.Fatal("the person's words reached the audit log without the site's opt-in")
	}
}

func TestAPageNotShownIsLeftOut(t *testing.T) {
	m := navScript(map[string]string{"query": "dhcp for vlan 30"}, func(string) []map[string]string {
		return []map[string]string{{"page": "page:roles"}, {"page": "page:dhcp-scopes", "filter": "vlan 30"}}
	})
	s, _, _ := service(t, local(), m)
	tr, err := s.Ask(context.Background(), alice, "", Question{Text: "Where do I change DHCP for VLAN 30?"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	nbs, banners := buttons(t, tr.A2UI)
	if len(nbs) != 1 || nbs[0]["route"] != "#/dhcp-scopes" {
		t.Fatalf("buttons %v", nbs)
	}
	if len(banners) != 1 || banners[0] != "Not verified" {
		t.Fatalf("banners %v", banners)
	}
}

func TestAnObjectOpensItsPage(t *testing.T) {
	m := navScript(map[string]string{"query": "open host web-01", "kind": "host", "object": "web-01"}, func(out string) []map[string]string {
		id := ""
		for _, l := range strings.Split(out, "\n") {
			if strings.HasPrefix(l, "- object ") {
				id = strings.Fields(l)[2]
			}
		}
		return []map[string]string{{"page": "page:hosts", "object": id}}
	})
	s, _, _ := service(t, local(), m)
	var asked []string
	s.Objects = func(p Principal, k model.Kind, name string, max int) []ObjectHit {
		asked = append(asked, p.Name+":"+string(k)+":"+name)
		if k == model.KindHost {
			return []ObjectHit{{Kind: model.KindHost, ID: "3f1c", Name: "web-01"}}
		}
		return nil
	}
	tr, err := s.Ask(context.Background(), alice, "", Question{Text: "Open host web-01"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	nbs, _ := buttons(t, tr.A2UI)
	if len(nbs) != 1 || nbs[0]["route"] != "#/hosts" || nbs[0]["query"] != "open=3f1c" || nbs[0]["title"] != "web-01" {
		t.Fatalf("buttons %v", nbs)
	}
	if len(asked) == 0 || !strings.HasPrefix(asked[0], "alice:host:web-01") {
		t.Fatalf("objects were looked up as %v, not as the person", asked)
	}
}

func TestAPageThePersonMayNotOpen(t *testing.T) {
	m := navScript(map[string]string{"query": "firewall filter rules", "kind": "filter_rule"}, func(out string) []map[string]string {
		if strings.Contains(out, "- page:filter-rules |") {
			return []map[string]string{{"page": "page:filter-rules"}}
		}
		return nil
	})
	s, _, _ := service(t, local(), m)
	bob := Principal{UserID: "u-bob", Name: "bob", Perms: []string{"settings.assistant:view", "services:read"}}
	tr, err := s.Ask(context.Background(), bob, "", Question{Text: "Where are the firewall rules?"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	nbs, banners := buttons(t, tr.A2UI)
	if len(nbs) != 0 {
		t.Fatalf("buttons %v for a page bob may not open", nbs)
	}
	if len(banners) != 1 || banners[0] != "Not permitted" {
		t.Fatalf("banners %v", banners)
	}
	if !strings.Contains(tr.A2UI, "Firewall · Filter rule") {
		t.Fatalf("the note does not name the permission: %s", tr.A2UI)
	}
}
