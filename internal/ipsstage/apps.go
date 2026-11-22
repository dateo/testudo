package ipsstage

import (
	"fmt"
	"sort"
	"strings"

	"github.com/noahzmr/testudo/internal/confstore"
	"github.com/noahzmr/testudo/internal/ips"
	"github.com/noahzmr/testudo/internal/model"
)

// appRules are the enabled application rules that apply to the node, with
// their aliases resolved to addresses, and the address sets of the sides
// that take aliases filled at run time.
func appRules(st *confstore.State, site, node string) ([]ips.AppRule, []ips.AddressSet, error) {
	aliases := map[string]*model.Alias{}
	for _, o := range st.List(model.KindAlias) {
		if !model.AppliesTo(o, site, node) {
			continue
		}
		eff, _, err := model.Effective(o, site, node)
		if err != nil {
			return nil, nil, err
		}
		aliases[o.GetMeta().ID] = eff.(*model.Alias)
	}
	var rules []*model.AppRule
	for _, o := range st.List(model.KindAppRule) {
		if !model.AppliesTo(o, site, node) {
			continue
		}
		eff, _, err := model.Effective(o, site, node)
		if err != nil {
			return nil, nil, err
		}
		if r := eff.(*model.AppRule); r.Enabled {
			rules = append(rules, r)
		}
	}
	sort.Slice(rules, func(i, j int) bool { return rules[i].Name < rules[j].Name })
	var out []ips.AppRule
	var sets []ips.AddressSet
	byKey := map[string]string{}
	side := func(refs []model.Ref[model.Alias], nets []string) (static []string, set string, err error) {
		static, runtime, err := addresses(aliases, refs, nets)
		if err != nil || len(runtime) == 0 {
			return static, "", err
		}
		key := strings.Join(static, ",") + "|" + strings.Join(runtime, ",")
		if name, ok := byKey[key]; ok {
			return nil, name, nil
		}
		if len(sets) == ips.MaxAddressSets {
			return nil, "", fmt.Errorf("the application rules take more than %d sets of addresses with run-time aliases", ips.MaxAddressSets)
		}
		name := fmt.Sprintf("set%d", len(sets)+1)
		byKey[key] = name
		sets = append(sets, ips.AddressSet{Name: name, Static: static, Aliases: runtime})
		return nil, name, nil
	}
	for _, r := range rules {
		a := ips.AppRule{Name: r.Name, Accept: r.Action == "accept", Applications: r.Applications, ServerNames: r.ServerNames}
		var err error
		if a.Source, a.SourceSet, err = side(r.Source, r.SourceNets); err != nil {
			return nil, nil, fmt.Errorf("application rule %s: %w", r.Name, err)
		}
		if a.Destination, a.DestinationSet, err = side(r.Destination, r.DestinationNets); err != nil {
			return nil, nil, fmt.Errorf("application rule %s: %w", r.Name, err)
		}
		out = append(out, a)
	}
	return out, sets, nil
}

// addresses resolves aliases, nested ones too, and adds the networks given
// directly: the addresses of host and network aliases, and the IDs of the
// aliases filled at run time (URL tables, GeoIP, users, intelligence).
func addresses(aliases map[string]*model.Alias, refs []model.Ref[model.Alias], nets []string) (static, runtime []string, err error) {
	static = append(static, nets...)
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
			static = append(static, a.Entries...)
		case "url_table", "geoip", "identity", "intel":
			runtime = append(runtime, a.ID)
		default:
			return fmt.Errorf("alias %s is a %s alias; application rules take aliases of addresses", a.Name, a.Type)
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
			return nil, nil, err
		}
	}
	sort.Strings(static)
	sort.Strings(runtime)
	return static, runtime, nil
}
