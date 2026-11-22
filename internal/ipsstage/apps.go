package ipsstage

import (
	"fmt"
	"sort"

	"github.com/noahzmr/testudo/internal/confstore"
	"github.com/noahzmr/testudo/internal/ips"
	"github.com/noahzmr/testudo/internal/model"
)

// appRules are the enabled application rules that apply to the node, with
// their aliases resolved to addresses.
func appRules(st *confstore.State, site, node string) ([]ips.AppRule, error) {
	aliases := map[string]*model.Alias{}
	for _, o := range st.List(model.KindAlias) {
		if !model.AppliesTo(o, site, node) {
			continue
		}
		eff, _, err := model.Effective(o, site, node)
		if err != nil {
			return nil, err
		}
		aliases[o.GetMeta().ID] = eff.(*model.Alias)
	}
	var out []ips.AppRule
	for _, o := range st.List(model.KindAppRule) {
		if !model.AppliesTo(o, site, node) {
			continue
		}
		eff, _, err := model.Effective(o, site, node)
		if err != nil {
			return nil, err
		}
		r := eff.(*model.AppRule)
		if !r.Enabled {
			continue
		}
		src, err := addresses(aliases, r.Source, r.SourceNets)
		if err != nil {
			return nil, fmt.Errorf("application rule %s: %w", r.Name, err)
		}
		dst, err := addresses(aliases, r.Destination, r.DestinationNets)
		if err != nil {
			return nil, fmt.Errorf("application rule %s: %w", r.Name, err)
		}
		out = append(out, ips.AppRule{Name: r.Name, Accept: r.Action == "accept", Applications: r.Applications,
			ServerNames: r.ServerNames, Source: src, Destination: dst})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

// addresses resolves host and network aliases, nested ones too, and adds
// the networks given directly. Aliases filled at run time are refused:
// Suricata's rules hold addresses as they were written.
func addresses(aliases map[string]*model.Alias, refs []model.Ref[model.Alias], nets []string) ([]string, error) {
	out := append([]string(nil), nets...)
	seen := map[string]bool{}
	var walk func(id string) error
	walk = func(id string) error {
		a := aliases[id]
		if a == nil {
			return fmt.Errorf("alias %s is not there", id)
		}
		if seen[id] {
			return nil
		}
		seen[id] = true
		switch a.Type {
		case "host", "network":
			out = append(out, a.Entries...)
		default:
			return fmt.Errorf("alias %s is a %s alias; application rules take host and network aliases", a.Name, a.Type)
		}
		for _, m := range a.Members {
			if err := walk(m.ID); err != nil {
				return err
			}
		}
		return nil
	}
	for _, r := range refs {
		if err := walk(r.ID); err != nil {
			return nil, err
		}
	}
	sort.Strings(out)
	return out, nil
}
