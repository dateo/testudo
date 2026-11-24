package model

import (
	"encoding/json"
	"errors"
	"os"
	"strings"
	"testing"
)

// TestListValues holds the server's rules to the vectors the console's
// ListInput is held to too (scripts/listvalues.mjs): one file, two sides.
func TestListValues(t *testing.T) {
	b, err := os.ReadFile("testdata/listvalues.json")
	if err != nil {
		t.Fatal(err)
	}
	var v struct {
		Rules     map[string]struct{ Good, Bad []string }
		Normalise []struct{ Type, Rule, In, Out string }
	}
	if err := json.Unmarshal(b, &v); err != nil {
		t.Fatal(err)
	}
	accepts := func(rule, s string) bool {
		if r, ok := CustomRules[rule]; ok {
			return r.check(s)
		}
		return validate().Var(s, rule) == nil
	}
	for rule, c := range v.Rules {
		for _, s := range c.Good {
			if !accepts(rule, s) {
				t.Errorf("%s rejects %q", rule, s)
			}
		}
		for _, s := range c.Bad {
			if accepts(rule, s) {
				t.Errorf("%s accepts %q", rule, s)
			}
		}
	}
	// What the console stores after normalising, the server must take.
	for _, n := range v.Normalise {
		if !accepts(n.Rule, n.Out) {
			t.Errorf("%s rejects the normalised %q (typed %q)", n.Rule, n.Out, n.In)
		}
	}
}

// TestListValueErrors: the server names a refused list value and its
// place, so the console marks that one chip.
func TestListValueErrors(t *testing.T) {
	p := &FirewallPolicy{Meta: Meta{ID: "00000000-0000-4000-8000-000000000001", Name: "p"}, AllowUDPPorts: []string{"53", "70000"}}
	err := Validate(p)
	var ve *ValidationError
	if !errors.As(err, &ve) {
		t.Fatalf("not a validation error: %v", err)
	}
	for _, f := range ve.Fields {
		if f.Field == "allow_udp_ports[1]" {
			if f.Value != "70000" || !strings.HasPrefix(f.Message, "70000 is not valid: expected port or port range") {
				t.Errorf("%+v", f)
			}
			return
		}
	}
	t.Errorf("no error for allow_udp_ports[1]: %+v", ve.Fields)
}

func TestAliasEntriesByType(t *testing.T) {
	id := "00000000-0000-4000-8000-000000000002"
	for _, c := range []struct {
		typ      string
		good, bd []string
	}{
		{"network", []string{"10.0.0.0/8", "10.0.0.1", "2001:db8::/32"}, []string{"10.0.0.0/33", "nas.example", "10.0.0.1-10.0.0.5"}},
		{"port", []string{"443", "8000-8100"}, []string{"70000", "https"}},
		{"geoip", []string{"DE", "at"}, []string{"DEU", "D1", "Germany"}},
		{"identity", []string{"alice", "group:ops", "CORP\\bob"}, []string{"group:", "a b"}},
	} {
		for _, g := range c.good {
			if fe := (&Alias{Meta: Meta{ID: id, Name: "a"}, Type: c.typ, Entries: []string{g}}).Rules(); len(fe) > 0 {
				t.Errorf("%s refuses %q: %+v", c.typ, g, fe)
			}
		}
		for _, b := range c.bd {
			fe := (&Alias{Meta: Meta{ID: id, Name: "a"}, Type: c.typ, Entries: []string{"x", b}[1:]}).Rules()
			if len(fe) != 1 || fe[0].Field != "entries[0]" || fe[0].Value != b {
				t.Errorf("%s takes %q: %+v", c.typ, b, fe)
			}
		}
	}
}
