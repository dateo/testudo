package assistant

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/noahzmr/testudo/internal/assistant/navsrc"
)

// TestNavCurrent: nav.json is what navgen makes of today's console.
func TestNavCurrent(t *testing.T) {
	ih, err := os.ReadFile(filepath.Join("..", "web", "assets", "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	cj, err := os.ReadFile(filepath.Join("..", "web", "assets", "config.js"))
	if err != nil {
		t.Fatal(err)
	}
	n, err := navsrc.Generate(string(ih), string(cj))
	if err != nil {
		t.Fatal(err)
	}
	b, _ := json.MarshalIndent(n, "", "  ")
	if !bytes.Equal(append(b, '\n'), navJSON) {
		t.Fatal("nav.json is not current: go generate ./internal/assistant")
	}
}

var routeRe = regexp.MustCompile(`^#/[a-z0-9][a-z0-9/-]*$`)

// TestNavTargets: every target has an address, a path and words to find
// it by; every live view and extra tab says what it shows; every synonym
// names a target.
func TestNavTargets(t *testing.T) {
	n, err := LoadNavigation()
	if err != nil {
		t.Fatal(err)
	}
	if len(n.Targets) < 120 {
		t.Fatalf("%d targets", len(n.Targets))
	}
	for _, tg := range n.Targets {
		if !routeRe.MatchString(tg.Route) || len(tg.Path) == 0 || len(tg.words) == 0 {
			t.Errorf("%s: route %q, path %v, %d words", tg.ID, tg.Route, tg.Path, len(tg.words))
		}
		if strings.TrimSpace(tg.Doc) == "" {
			t.Errorf("%s says nothing about what it shows: add it to viewDocs", tg.ID)
		}
	}
	for id := range synonyms {
		if _, ok := n.Get(id); !ok {
			t.Errorf("synonyms name %s, which is no target", id)
		}
	}
	for k := range viewDocs {
		id := "page:live/" + k
		if strings.HasPrefix(k, "section:") {
			continue
		}
		if _, ok := n.Get(id); !ok {
			if _, ok := n.Get("page:" + k); !ok {
				t.Errorf("viewDocs has %s, which the console no longer has", k)
			}
		}
	}
}

// TestNavSearch: common questions find their page first or second.
func TestNavSearch(t *testing.T) {
	n, err := LoadNavigation()
	if err != nil {
		t.Fatal(err)
	}
	for q, want := range map[string]string{
		"Where do I change DHCP for VLAN 30?":        "page:dhcp-scopes",
		"Show me rules that allow traffic to web-01": "page:filter-rules",
		"How do I set up a port forward?":            "page:nat-rules",
		"Why can't host A reach B?":                  "page:live/diagnose",
		"Where are the WireGuard peers?":             "page:wg-peers",
		"Which certificates expire soon?":            "page:certificates",
		"Wo ändere ich die NAT-Regeln?":              "page:nat-rules",
		"Where is the audit log?":                    "page:audit",
	} {
		hits := n.Search(q, 3)
		ok := false
		for i, h := range hits {
			if h.ID == want && i < 2 {
				ok = true
			}
		}
		if !ok {
			var got []string
			for _, h := range hits {
				got = append(got, h.ID)
			}
			t.Errorf("%q: %v, want %s first or second", q, got, want)
		}
	}
}

// TestNavLink: the query is built from fields the kind has; anything else
// is dropped, and nothing but terms reaches the address.
func TestNavLink(t *testing.T) {
	n, _ := LoadNavigation()
	fr, ok := n.Get("page:filter-rules")
	if !ok {
		t.Fatal("no filter rules page")
	}
	route, q, dropped := fr.Link(`action:accept to_addresses:web-01 bogus:1 <script> javascript:alert(1)`, "")
	if route != "#/filter-rules" || !strings.Contains(q, "action%3Aaccept") || strings.Contains(q, "bogus") || strings.Contains(q, "script") {
		t.Fatalf("route %q query %q", route, q)
	}
	if len(dropped) != 2 {
		t.Fatalf("dropped %v", dropped)
	}
	_, q, _ = fr.Link("", "3f1c")
	if q != "open=3f1c" {
		t.Fatalf("query %q", q)
	}
	topo, ok := n.Get("page:live/topology?view=physical")
	if !ok {
		t.Fatal("no physical topology")
	}
	if r, q, _ := topo.Link("sw-01", ""); r != "#/live/topology" || q != "q=sw-01&view=physical" {
		t.Fatalf("%s?%s", r, q)
	}
}
