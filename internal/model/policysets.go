package model

import (
	"bytes"
	"encoding/json"
)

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
	Name        string   `json:"name" yaml:"name" validate:"required,objname" ui:"label=Name,order=1" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"The rule's name within the set; placements name their rules after it."`
	Action      string   `json:"action" yaml:"action" validate:"required,oneof=accept drop reject" ui:"label=Action,widget=select,order=2" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"What the rule does with a match: accept, drop or reject."`
	Protocol    string   `json:"protocol" yaml:"protocol" validate:"required,oneof=any tcp udp icmp icmpv6" ui:"label=Protocol,widget=select,order=3" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"The protocol matched: any, tcp, udp, icmp or icmpv6."`
	Services    []ObjRef `json:"services,omitempty" yaml:"services,omitempty" validate:"max=16" ui:"label=Services,widget=ref-picker,ref=service|service_group,role=matches_ports,order=4" ref:"role=matches_ports" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"Services matched besides the ports."`
	Ports       []string `json:"ports,omitempty" yaml:"ports,omitempty" validate:"max=64,dive,portrange" ui:"label=Ports,widget=list,list=port-range,order=5" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" format:"port-range" doc:"Destination ports matched; empty matches any."`
	Source      []ObjRef `json:"source,omitempty" yaml:"source,omitempty" validate:"max=64" ui:"label=Source,widget=ref-picker,ref=alias|host|host_group,role=matches_from,order=6,help=Empty: the instance's sources" doc:"Empty: the instance's sources." ref:"role=matches_from" sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	Destination []ObjRef `json:"destination,omitempty" yaml:"destination,omitempty" validate:"max=64" ui:"label=Destination,widget=ref-picker,ref=alias|host|host_group,role=matches_to,order=7,help=Empty: the instance's destinations" doc:"Empty: the instance's destinations." ref:"role=matches_to" sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	Log         bool     `json:"log,omitempty" yaml:"log,omitempty" validate:"-" ui:"label=Log matches,order=8" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"Logs every packet the rule matches."`
}

// PolicySet is the rules, in order.
type PolicySet struct {
	_     KindDesc `kind:"name=policy_set,label=Policy set,group=firewall,perm=firewall.policy_set,ai=read+propose,risk=medium" doc:"PolicySet is the rules, in order."`
	Meta  `yaml:",inline"`
	Rules []PolicySetRule `json:"rules" yaml:"rules" validate:"required,min=1,max=64,dive" ui:"label=Rules,order=10" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"The rules of the set, in order."`
	Tags  []string        `json:"tags,omitempty" yaml:"tags,omitempty" validate:"max=16,dive,objname" ui:"label=Tags,widget=list,list=text,order=20" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"Words for grouping and filtering policy sets."`
}

func (PolicySet) Kind() Kind { return KindPolicySet }

// PolicySetInstance places a set: the From and To zones of its rules,
// the sources and destinations its rules leave open, and where in the
// order its rules start.
type PolicySetInstance struct {
	_           KindDesc `kind:"name=policy_set_instance,label=Policy set instance,group=firewall,perm=firewall.policy_set_instance,ai=read+propose,risk=medium" doc:"PolicySetInstance places a set: the From and To zones of its rules, the sources and destinations its rules leave open, and where in the order its rules start."`
	Meta        `yaml:",inline"`
	Set         Ref[PolicySet] `json:"set" yaml:"set" validate:"required" ui:"label=Policy set,widget=ref-picker,ref=policy_set,role=uses,order=10" ref:"role=uses" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"The policy set placed."`
	Enabled     bool           `json:"enabled" yaml:"enabled" validate:"-" ui:"label=Enabled,order=5" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"A disabled placement makes no rules."`
	FromZones   []Ref[Zone]    `json:"from_zones,omitempty" yaml:"from_zones,omitempty" validate:"max=32" ui:"label=From zones,widget=ref-picker,ref=zone,role=matches_from,order=30,help=Empty is any zone; This firewall for traffic the firewall sends" doc:"Empty is any zone; This firewall for traffic the firewall sends." ref:"role=matches_from" sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	ToZones     []Ref[Zone]    `json:"to_zones,omitempty" yaml:"to_zones,omitempty" validate:"max=32" ui:"label=To zones,widget=ref-picker,ref=zone,role=matches_to,order=40,help=Empty is any zone; This firewall for traffic addressed to the firewall" doc:"Empty is any zone; This firewall for traffic addressed to the firewall." ref:"role=matches_to" sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	Source      []ObjRef       `json:"source,omitempty" yaml:"source,omitempty" validate:"max=64" ui:"label=Sources,widget=ref-picker,ref=alias|host|host_group,role=matches_from,order=50" ref:"role=matches_from" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"The sources the set's rules are placed for."`
	Destination []ObjRef       `json:"destination,omitempty" yaml:"destination,omitempty" validate:"max=64" ui:"label=Destinations,widget=ref-picker,ref=alias|host|host_group,role=matches_to,order=60" ref:"role=matches_to" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"The destinations the set's rules are placed for."`
	Sequence    int            `json:"sequence" yaml:"sequence" validate:"min=0,max=1000000" ui:"label=Order,order=70,help=Where its rules start among the filter rules; they take this and the next numbers" doc:"Where its rules start among the filter rules; they take this and the next numbers." sensitive:"none" perm:"field=general" audit:"diff" ai:"read" unit:"none"`
}

func (PolicySetInstance) Kind() Kind { return KindPolicySetInstance }

// UnmarshalJSON also reads an instance of schema 3, placed by direction and
// two zones (ADR P2), for one release.
func (i *PolicySetInstance) UnmarshalJSON(b []byte) error {
	type plain PolicySetInstance
	var aux struct {
		plain
		Direction       string    `json:"direction"`
		SourceZone      Ref[Zone] `json:"source_zone"`
		DestinationZone Ref[Zone] `json:"destination_zone"`
	}
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&aux); err != nil {
		return err
	}
	*i = PolicySetInstance(aux.plain)
	if aux.Direction != "" || aux.SourceZone.ID != "" || aux.DestinationZone.ID != "" {
		from, to := LegacyZones(aux.Direction, aux.SourceZone, aux.DestinationZone)
		if len(i.FromZones) == 0 {
			i.FromZones = from
		}
		if len(i.ToZones) == 0 {
			i.ToZones = to
		}
	}
	return nil
}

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
			Sequence: i.Sequence + n, Enabled: i.Enabled, Action: r.Action,
			FromZones: i.FromZones, ToZones: i.ToZones, Protocol: r.Protocol,
			FromAddresses: RefMatches(ObjIDs(src)...), ToAddresses: RefMatches(ObjIDs(dst)...),
			Services: append(RefMatches(ObjIDs(r.Services)...), LiteralMatches(r.Ports...)...), Log: r.Log,
		})
	}
	return out
}
