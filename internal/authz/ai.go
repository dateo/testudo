package authz

import (
	"github.com/noahzmr/testudo/internal/model"
	"github.com/noahzmr/testudo/internal/perm"
)

// AI principals (docs/decisions/0031-annotations-and-permissions.md, P4): an AI
// feature acts for a person. What it may do is the person's permissions,
// narrowed by what the kind and its fields expose to AI (the annotation
// tags) and by the feature's risk ceiling. Secrets never reach it
// (model.Redact with model.ForAI); personal data only with the person's
// view.personal.

// Feature is one AI feature: its name for the audit, the highest risk of
// kind it may touch, and whether it may propose changes at all.
type Feature struct {
	Name       string
	MaxRisk    string // low, medium or high
	MayPropose bool
}

var riskRank = map[string]int{"low": 1, "medium": 2, "high": 3}

// AIDecision adds to a decision that a person must apply the proposal:
// an AI feature proposes a change to a high-risk kind, never applies it.
type AIDecision struct {
	Decision
	NeedsPerson bool
}

// DecideAI decides a request an AI feature makes for a person holding
// perms, on objects of kind k. Viewing needs the kind exposed to AI;
// anything else is a proposal, which needs the feature to propose, the
// kind to take proposals, the risk within the feature's ceiling, and
// every changed field group to hold only fields that take proposals.
func DecideAI(perms []string, f Feature, k model.KindInfo, r Request, siteOf perm.SiteOf) AIDecision {
	deny := func(why string) AIDecision { return AIDecision{Decision: Decision{Reason: why}} }
	d := k.Desc
	if d.AI == "none" || d.AI == "" {
		return deny(string(k.Kind) + " is not shown to AI features")
	}
	if riskRank[d.Risk] > riskRank[f.MaxRisk] {
		return deny(f.Name + " may not touch " + d.Risk + "-risk " + string(k.Kind))
	}
	if r.Action != "view" && r.Action != "view.personal" {
		if !f.MayPropose || d.AI != "read+propose" {
			return deny(f.Name + " may not propose changes to " + string(k.Kind))
		}
		for _, g := range r.Groups {
			if !groupProposable(k.Kind, g) {
				return deny("the " + g + " fields of " + string(k.Kind) + " do not take proposals")
			}
		}
	}
	base := Decide(perms, r, siteOf)
	if !base.Allow {
		return AIDecision{Decision: Decision{Reason: "the person " + base.Reason}}
	}
	return AIDecision{Decision: base, NeedsPerson: r.Action != "view" && r.Action != "view.personal" && d.Risk == "high"}
}

// groupProposable: every field of the group takes proposals
// (ai:"read,propose").
func groupProposable(k model.Kind, group string) bool {
	any := false
	for _, a := range model.Annotations() {
		if a.Kind != k || a.Note.PermGroup != group {
			continue
		}
		any = true
		if a.Note.AI != "read,propose" {
			return false
		}
	}
	return any
}
