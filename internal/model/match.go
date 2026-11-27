package model

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

// Match is one entry of a firewall rule's source, destination or services
// (docs/decisions/0020-design-system-rollout.md, D6): a reference to an object, or a value
// typed in (an address or network for an address side, a port or port
// range for services). Negate makes an address entry "not …": the rule
// matches only traffic outside it; services cannot be negated.
//
// JSON: {"ref":"<uuid>"} or {"literal":"10.20.0.0/24"}, with
// "negate":true. A plain string is read as a reference, the form schema 1
// stored.
type Match struct {
	Ref     string `json:"ref,omitempty" yaml:"ref,omitempty" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"The object the term names (a host, group, alias or service); empty for a literal."`
	Literal string `json:"literal,omitempty" yaml:"literal,omitempty" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"A value typed in the rule instead of an object, such as an address or a port."`
	Negate  bool   `json:"negate,omitempty" yaml:"negate,omitempty" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"Matches everything but this term."`
}

func (m Match) TargetKind() Kind { return "" }
func (m Match) TargetID() string { return m.Ref }
func (m Match) IsZero() bool     { return m.Ref == "" && m.Literal == "" }

func (m *Match) UnmarshalJSON(b []byte) error {
	var s string
	if json.Unmarshal(b, &s) == nil {
		*m = Match{Ref: s}
		return nil
	}
	type plain Match
	var p plain
	if err := json.Unmarshal(b, &p); err != nil {
		return err
	}
	*m = Match(p)
	return nil
}

// RefMatches makes references entries.
func RefMatches(ids ...string) []Match {
	out := make([]Match, 0, len(ids))
	for _, id := range ids {
		out = append(out, Match{Ref: id})
	}
	return out
}

// LiteralMatches makes typed values entries.
func LiteralMatches(vs ...string) []Match {
	out := make([]Match, 0, len(vs))
	for _, v := range vs {
		out = append(out, Match{Literal: v})
	}
	return out
}

// SplitMatches returns the referenced IDs and the typed values of the
// entries that are not negated.
func SplitMatches(ms []Match) (refs, literals []string) {
	for _, m := range ms {
		switch {
		case m.Negate:
		case m.Ref != "":
			refs = append(refs, m.Ref)
		case m.Literal != "":
			literals = append(literals, m.Literal)
		}
	}
	return refs, literals
}

// SplitNegated returns the referenced IDs and the typed values of the
// negated entries ("not …").
func SplitNegated(ms []Match) (refs, literals []string) {
	for _, m := range ms {
		switch {
		case !m.Negate:
		case m.Ref != "":
			refs = append(refs, m.Ref)
		case m.Literal != "":
			literals = append(literals, m.Literal)
		}
	}
	return refs, literals
}

// MatchRefs returns the referenced objects as ObjRefs.
func MatchRefs(ms []Match) []ObjRef {
	refs, _ := SplitMatches(ms)
	out := make([]ObjRef, 0, len(refs))
	for _, id := range refs {
		out = append(out, ObjRef{ID: id})
	}
	return out
}

// checkMatches is the rules of one rule side: each entry is a reference or
// a literal, not both; literals are addresses or networks (ports for
// services); no negation yet.
func checkMatches(field string, ms []Match, ports bool) []FieldError {
	var out []FieldError
	for i, m := range ms {
		path := fmt.Sprintf("%s[%d]", field, i)
		switch {
		case m.Ref != "" && m.Literal != "":
			out = append(out, FieldError{Field: path, Rule: "match", Message: "either an object or a typed value, not both"})
		case m.IsZero():
			out = append(out, FieldError{Field: path, Rule: "match", Message: "empty entry"})
		case m.Literal != "" && ports && !validPortLiteral(m.Literal):
			out = append(out, FieldError{Field: path, Rule: "portrange", Message: "expected a port or a port range such as 8000-8100"})
		case m.Literal != "" && !ports && !validCIDROrIP(m.Literal):
			out = append(out, FieldError{Field: path, Rule: "cidr_or_ip", Message: "expected an address or a network in CIDR form"})
		}
		if m.Negate && ports {
			out = append(out, FieldError{Field: path + ".negate", Rule: "negate", Message: "services cannot be negated; name the services the rule is for"})
		}
	}
	return out
}

func validPortLiteral(s string) bool {
	lo, hi, rng := strings.Cut(s, "-")
	a, err := strconv.Atoi(lo)
	if err != nil || a < 1 || a > 65535 {
		return false
	}
	if !rng {
		return true
	}
	b, err := strconv.Atoi(hi)
	return err == nil && b >= a && b <= 65535
}

// Ports are the rule's typed ports and port ranges (its services' literal
// entries).
func (r *FilterRule) PortList() []string { _, p := SplitMatches(r.Services); return p }

// ServiceRefs are the services, service groups and port aliases the rule
// names.
func (r *FilterRule) ServiceRefs() []ObjRef { return MatchRefs(r.Services) }

// SourceParts are the source's objects and typed networks.
func (r *FilterRule) SourceParts() (refs []ObjRef, nets []string) {
	_, nets = SplitMatches(r.FromAddresses)
	return MatchRefs(r.FromAddresses), nets
}

// SourceNegated and DestinationNegated are the sides' "not" entries.
func (r *FilterRule) SourceNegated() (refs []ObjRef, nets []string) {
	ids, nets := SplitNegated(r.FromAddresses)
	return idRefs(ids), nets
}

func (r *FilterRule) DestinationNegated() (refs []ObjRef, nets []string) {
	ids, nets := SplitNegated(r.ToAddresses)
	return idRefs(ids), nets
}

// Negates reports whether a side of the rule has a "not" entry.
func (r *FilterRule) Negates() bool {
	for _, m := range append(append([]Match(nil), r.FromAddresses...), r.ToAddresses...) {
		if m.Negate {
			return true
		}
	}
	return false
}

func idRefs(ids []string) []ObjRef {
	out := make([]ObjRef, 0, len(ids))
	for _, id := range ids {
		out = append(out, ObjRef{ID: id})
	}
	return out
}

// DestinationParts are the destination's objects and typed networks.
func (r *FilterRule) DestinationParts() (refs []ObjRef, nets []string) {
	_, nets = SplitMatches(r.ToAddresses)
	return MatchRefs(r.ToAddresses), nets
}
