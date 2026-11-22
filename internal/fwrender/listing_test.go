package fwrender

import (
	"strings"
	"testing"
)

// TestListingMatchesTheRenderedText: every rule line of the golden ruleset
// is in the listing, in its chain and order, with its owner and verdict.
func TestListingMatchesTheRenderedText(t *testing.T) {
	text := full(t).render(opts())
	l := ParseListing(text)
	if l.Policies["input"] != "drop" || l.Policies["output"] != "accept" {
		t.Errorf("policies: %v", l.Policies)
	}
	var rules int
	for _, raw := range strings.Split(text, "\n") {
		if strings.HasPrefix(raw, "\t\t") && !strings.HasPrefix(raw, "\t\ttype ") && !strings.HasPrefix(raw, "\t\telements") &&
			!strings.HasPrefix(raw, "\t\tflags") && !strings.HasPrefix(raw, "\t\thook") && !strings.HasPrefix(raw, "\t\tdevices") &&
			!strings.HasPrefix(raw, "\t\tprotocol") && !strings.HasPrefix(raw, "\t\tl3proto") && !strings.HasPrefix(raw, "\t\tpolicy =") &&
			!strings.HasPrefix(raw, "\t\tauto-merge") && !strings.HasPrefix(raw, "\t\ttimeout") && raw != "\t\t}" {
			rules++
		}
	}
	if len(l.Lines) != rules {
		t.Errorf("listing has %d rules, the text %d", len(l.Lines), rules)
	}
	seen := map[string]bool{}
	for i, ln := range l.Lines {
		if ln.Comment == "" {
			t.Errorf("rule without an owner: %s %q", ln.Chain, ln.Text)
		}
		if i > 0 && l.Lines[i-1].Chain == ln.Chain && l.Lines[i-1].Pos != ln.Pos-1 {
			t.Errorf("positions not consecutive at %d", i)
		}
		seen[ln.Chain+" "+ln.Comment+" "+ln.Action] = true
	}
	for _, want := range []string{
		"input defaults:established accept", "input defaults:management accept", "input defaults:log-drops log",
		"input wg_tunnel:" + id(24) + " accept", "forward defaults:dnat accept", "forward " + id(50) + " drop",
	} {
		if !seen[want] {
			t.Errorf("listing lacks %q", want)
		}
	}
}
