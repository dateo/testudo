package model

import (
	"errors"
	"strings"
	"testing"
)

func steps(s ...AccessStep) *AccessPolicy {
	return &AccessPolicy{Meta: Meta{ID: "00000000-0000-4000-8000-000000000001", Name: "p", Scope: ScopeGlobal},
		Resource: Ref[AccessResource]{ID: "00000000-0000-4000-8000-000000000002"}, Steps: s}
}

var (
	who   = AccessStep{Type: StepWho, Everyone: true}
	grant = AccessStep{Type: StepGrant, MaxDuration: "4h"}
	yes   = true
	no    = false
)

func outcomes(ev Evaluation) string {
	var o []string
	for _, s := range ev.Steps {
		o = append(o, s.Type+"="+s.Outcome)
	}
	return strings.Join(o, " ")
}

// TestWorkflowSteps: the steps decide in order; a guard skips its own
// step (a second factor for local and LDAP sign-ins, none after OIDC);
// a switched-off step is not checked; the first failed step stops the
// rest.
func TestWorkflowSteps(t *testing.T) {
	p := steps(who,
		AccessStep{Type: StepSignedInThrough, Sources: []string{"oidc", "ldap", "local"}},
		AccessStep{Type: StepSecondFactor, When: &StepGuard{SignedInThrough: []string{"local", "ldap"}}},
		grant)
	for _, c := range []struct {
		facts              AccessFacts
		want               string
		admitted, standing bool
	}{
		{AccessFacts{Source: "oidc"}, "who=pass signed_in_through=pass second_factor=skip grant=pass", true, true},
		{AccessFacts{Source: "local"}, "who=pass signed_in_through=pass second_factor=pending grant=pass", true, false},
		{AccessFacts{Source: "local", MFA: &yes}, "who=pass signed_in_through=pass second_factor=pass grant=pass", true, true},
		{AccessFacts{Source: "ldap", MFA: &no}, "who=pass signed_in_through=pass second_factor=fail", false, false},
		{AccessFacts{Source: "radius"}, "who=pass signed_in_through=fail", false, false},
	} {
		ev := p.Evaluate(c.facts)
		if got := outcomes(ev); got != c.want || ev.Admitted() != c.admitted || ev.Standing() != c.standing {
			t.Errorf("%s: %s admitted=%v standing=%v, want %s admitted=%v standing=%v",
				c.facts.Source, got, ev.Admitted(), ev.Standing(), c.want, c.admitted, c.standing)
		}
	}
	if got := p.Evaluate(AccessFacts{Source: "oidc"}).Path(); got != "who, signed_in_through, second_factor skipped (signed in through oidc), grant" {
		t.Errorf("path for the log: %s", got)
	}
	ap := steps(who, AccessStep{Type: StepApproval, Disabled: true}, grant)
	if ev := ap.Evaluate(AccessFacts{Source: "local"}); !ev.Standing() || outcomes(ev) != "who=pass approval=off grant=pass" {
		t.Errorf("switched-off approval: %s", outcomes(ev))
	}
	ap.Steps[1].Disabled = false
	if ev := ap.Evaluate(AccessFacts{Source: "local"}); ev.Standing() || !ev.NeedsApproval {
		t.Errorf("approval: %s", outcomes(ev))
	}
	if ev := ap.Evaluate(AccessFacts{Source: "local", Approved: true}); !ev.Standing() {
		t.Errorf("approved: %s", outcomes(ev))
	}
}

// TestWorkflowRules: who first, grant last, one step of a type, no guard
// or switch on who and grant, and only the fields a step's type has.
func TestWorkflowRules(t *testing.T) {
	ok := steps(who, AccessStep{Type: StepFrom, Zones: []Ref[Zone]{{ID: "00000000-0000-4000-8000-000000000003"}}},
		AccessStep{Type: StepSecondFactor, When: &StepGuard{SignedInThrough: []string{"local"}}}, grant)
	if err := Validate(ok); err != nil {
		t.Fatalf("valid workflow refused: %v", err)
	}
	for name, c := range map[string]struct {
		p    *AccessPolicy
		rule string
	}{
		"who not first":      {steps(AccessStep{Type: StepApproval}, who, grant), "who_first"},
		"no grant":           {steps(who, AccessStep{Type: StepApproval}), "grant_last"},
		"twice":              {steps(who, AccessStep{Type: StepApproval}, AccessStep{Type: StepApproval}, grant), "once"},
		"guarded who":        {steps(AccessStep{Type: StepWho, Everyone: true, When: &StepGuard{SignedInThrough: []string{"oidc"}}}, grant), "no_guard"},
		"grant switched off": {steps(who, AccessStep{Type: StepGrant, MaxDuration: "1h", Disabled: true}), "always_on"},
		"users on approval":  {steps(who, AccessStep{Type: StepApproval, Everyone: true}, grant), "unused"},
		"no sources":         {steps(who, AccessStep{Type: StepSignedInThrough}, grant), "required"},
		"from this firewall": {steps(who, AccessStep{Type: StepFrom, Zones: []Ref[Zone]{{ID: ThisFirewall}}}, grant), "this_firewall"},
		"grant without time": {steps(who, AccessStep{Type: StepGrant}), "required"},
	} {
		var ve *ValidationError
		if err := Validate(c.p); !errors.As(err, &ve) || !hasRule(ve, c.rule) {
			t.Errorf("%s: %v, want rule %s", name, err, c.rule)
		}
	}
}

func hasRule(ve *ValidationError, rule string) bool {
	for _, f := range ve.Fields {
		if f.Rule == rule {
			return true
		}
	}
	return false
}

// TestWorkflowElse: a guarded step with an otherwise branch gives the
// people its guard leaves out that branch's check instead of a skip: a
// second factor for local sign-ins, an approval for everyone else.
func TestWorkflowElse(t *testing.T) {
	p := steps(who,
		AccessStep{Type: StepSecondFactor, When: &StepGuard{SignedInThrough: []string{"local"}}, Else: &ElseStep{Type: StepApproval}},
		grant)
	if err := Validate(p); err != nil {
		t.Fatalf("valid workflow refused: %v", err)
	}
	for _, c := range []struct {
		facts    AccessFacts
		want     string
		branch   string
		standing bool
	}{
		{AccessFacts{Source: "local", MFA: &yes}, "who=pass second_factor=pass grant=pass", "", true},
		{AccessFacts{Source: "oidc"}, "who=pass approval=pending grant=pass", "else", false},
		{AccessFacts{Source: "oidc", Approved: true}, "who=pass approval=pass grant=pass", "else", true},
	} {
		ev := p.Evaluate(c.facts)
		if got := outcomes(ev); got != c.want || ev.Steps[1].Branch != c.branch || ev.Standing() != c.standing {
			t.Errorf("%s: %s branch=%q standing=%v, want %s branch=%q standing=%v",
				c.facts.Source, got, ev.Steps[1].Branch, ev.Standing(), c.want, c.branch, c.standing)
		}
	}
	if ev := p.Evaluate(AccessFacts{Source: "oidc"}); !ev.NeedsApproval || ev.NeedsMFA {
		t.Errorf("the other branch asks for an approval, not a second factor: %+v", ev)
	}
	if got := p.Evaluate(AccessFacts{Source: "oidc"}).Path(); got != "who, approval (otherwise) pending, grant" {
		t.Errorf("path for the log: %s", got)
	}
	// signed_in_through as the other branch fails those it does not name.
	q := steps(who, AccessStep{Type: StepApproval, When: &StepGuard{SignedInThrough: []string{"local"}}, Else: &ElseStep{Type: StepSignedInThrough, Sources: []string{"oidc"}}}, grant)
	if got := outcomes(q.Evaluate(AccessFacts{Source: "ldap"})); got != "who=pass signed_in_through=fail" {
		t.Errorf("ldap through the other branch: %s", got)
	}

	guard := &StepGuard{SignedInThrough: []string{"local"}}
	for name, c := range map[string]struct {
		p    *AccessPolicy
		rule string
	}{
		"no guard":      {steps(who, AccessStep{Type: StepSecondFactor, Else: &ElseStep{Type: StepApproval}}, grant), "needs_guard"},
		"same check":    {steps(who, AccessStep{Type: StepApproval, When: guard, Else: &ElseStep{Type: StepApproval}}, grant), "else_same"},
		"twice":         {steps(who, AccessStep{Type: StepSecondFactor, When: guard, Else: &ElseStep{Type: StepApproval}}, AccessStep{Type: StepApproval}, grant), "once"},
		"no sources":    {steps(who, AccessStep{Type: StepApproval, When: guard, Else: &ElseStep{Type: StepSignedInThrough}}, grant), "required"},
		"stray sources": {steps(who, AccessStep{Type: StepSecondFactor, When: guard, Else: &ElseStep{Type: StepApproval, Sources: []string{"oidc"}}}, grant), "unused"},
		"not a branch":  {steps(who, AccessStep{Type: StepSecondFactor, When: guard, Else: &ElseStep{Type: StepDevice}}, grant), "oneof"},
	} {
		var ve *ValidationError
		if err := Validate(c.p); !errors.As(err, &ve) || !hasRule(ve, c.rule) {
			t.Errorf("%s: %v, want rule %s", name, err, c.rule)
		}
	}
}
