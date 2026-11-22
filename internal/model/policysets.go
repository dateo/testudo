package model

// Shared policy sets (ADR 0009): a named, ordered set of rules written
// once, placed in several places. An instance binds the set's open parts
// (zones, and the sources and destinations a rule leaves empty) and stays
// linked: editing the set updates every instance's rules in one change.

const (
	KindPolicySet         Kind = "policy_set"
	KindPolicySetInstance Kind = "policy_set_instance"
)

func init() {
	register("policy-sets", "Policy set", "firewall/policy-sets", allLevels, func() Entity { return &PolicySet{} })
	register("policy-set-instances", "Policy set instance", "firewall/policy-set-instances", allLevels, func() Entity { return &PolicySetInstance{} })
}

// PolicySetRule is one rule of a set. Empty sources or destinations are the
// instance's.
type PolicySetRule struct {
	Name        string   `json:"name" yaml:"name" validate:"required,objname" ui:"label=Name,order=1"`
	Action      string   `json:"action" yaml:"action" validate:"required,oneof=accept drop reject" ui:"label=Action,widget=select,order=2"`
	Protocol    string   `json:"protocol" yaml:"protocol" validate:"required,oneof=any tcp udp icmp icmpv6" ui:"label=Protocol,widget=select,order=3"`
	Services    []ObjRef `json:"services,omitempty" yaml:"services,omitempty" validate:"max=16" ui:"label=Services,widget=ref-picker,ref=service|service_group,role=matches_ports,order=4"`
	Ports       []string `json:"ports,omitempty" yaml:"ports,omitempty" validate:"max=64,dive,portrange" ui:"label=Ports,widget=list,order=5"`
	Source      []ObjRef `json:"source,omitempty" yaml:"source,omitempty" validate:"max=64" ui:"label=Source,widget=ref-picker,ref=alias|host|host_group,role=matches_from,order=6,help=Empty: the instance's sources"`
	Destination []ObjRef `json:"destination,omitempty" yaml:"destination,omitempty" validate:"max=64" ui:"label=Destination,widget=ref-picker,ref=alias|host|host_group,role=matches_to,order=7,help=Empty: the instance's destinations"`
	Log         bool     `json:"log,omitempty" yaml:"log,omitempty" validate:"-" ui:"label=Log matches,order=8"`
}

// PolicySet is the rules, in order.
type PolicySet struct {
	Meta  `yaml:",inline"`
	Rules []PolicySetRule `json:"rules" yaml:"rules" validate:"required,min=1,max=64,dive" ui:"label=Rules,order=10"`
	Tags  []string        `json:"tags,omitempty" yaml:"tags,omitempty" validate:"max=16,dive,objname" ui:"label=Tags,widget=list,order=20"`
}

func (PolicySet) Kind() Kind { return KindPolicySet }

// PolicySetInstance places a set: the direction and zones of its rules,
// the sources and destinations its rules leave open, and where in the
// order its rules start.
type PolicySetInstance struct {
	Meta            `yaml:",inline"`
	Set             Ref[PolicySet] `json:"set" yaml:"set" validate:"required" ui:"label=Policy set,widget=ref-picker,ref=policy_set,role=uses,order=10"`
	Enabled         bool           `json:"enabled" yaml:"enabled" validate:"-" ui:"label=Enabled,order=5"`
	Direction       string         `json:"direction" yaml:"direction" validate:"required,oneof=in out forward" ui:"label=Direction,widget=select,order=20"`
	SourceZone      Ref[Zone]      `json:"source_zone,omitzero" yaml:"source_zone,omitempty" validate:"-" ui:"label=Source zone,widget=ref-picker,ref=zone,role=matches_from,order=30"`
	DestinationZone Ref[Zone]      `json:"destination_zone,omitzero" yaml:"destination_zone,omitempty" validate:"-" ui:"label=Destination zone,widget=ref-picker,ref=zone,role=matches_to,order=40"`
	Source          []ObjRef       `json:"source,omitempty" yaml:"source,omitempty" validate:"max=64" ui:"label=Sources,widget=ref-picker,ref=alias|host|host_group,role=matches_from,order=50"`
	Destination     []ObjRef       `json:"destination,omitempty" yaml:"destination,omitempty" validate:"max=64" ui:"label=Destinations,widget=ref-picker,ref=alias|host|host_group,role=matches_to,order=60"`
	Sequence        int            `json:"sequence" yaml:"sequence" validate:"min=0,max=1000000" ui:"label=Order,order=70,help=Where its rules start among the filter rules; they take this and the next numbers"`
}

func (PolicySetInstance) Kind() Kind { return KindPolicySetInstance }

// Expand is the filter rules an instance stands for, in order: one per
// rule of the set, made with the instance. The IDs come from the instance
// and the rule's place, so the same expansion gives the same IDs.
func (i *PolicySetInstance) Expand(set *PolicySet, id func(instance string, n int) string) []*FilterRule {
	var out []*FilterRule
	for n, r := range set.Rules {
		src, dst := r.Source, r.Destination
		if len(src) == 0 {
			src = i.Source
		}
		if len(dst) == 0 {
			dst = i.Destination
		}
		out = append(out, &FilterRule{
			Meta: Meta{ID: id(i.ID, n), Name: i.Name + "-" + r.Name, Scope: i.Scope, Description: "From policy set " + set.Name + "; change the set, not this rule.",
				Labels: map[string]string{"policy_set": set.Name}, MadeWith: &OwnerRef{Kind: KindPolicySetInstance, ID: i.ID}},
			Sequence: i.Sequence + n, Enabled: i.Enabled, Action: r.Action, Direction: i.Direction,
			SourceZone: i.SourceZone, DestinationZone: i.DestinationZone, Protocol: r.Protocol,
			Source: append([]ObjRef(nil), src...), Destination: append([]ObjRef(nil), dst...),
			Ports: append([]string(nil), r.Ports...), PortAliases: append([]ObjRef(nil), r.Services...), Log: r.Log,
		})
	}
	return out
}
