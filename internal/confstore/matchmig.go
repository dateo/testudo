package confstore

import (
	"encoding/json"

	"github.com/noahzmr/testudo/internal/model"
)

// Schema 1 to 2 (docs/decisions/0020-design-system-rollout.md, D6): a firewall rule's
// objects and typed values become one list per side. source and
// source_nets become source, destination and destination_nets become
// destination, port_aliases and ports become services; references first,
// typed values after, so the rule matches exactly what it matched before.
// Other kinds pass unchanged.
func init() { RegisterMigration(1, migrateRuleMatches) }

func migrateRuleMatches(kind model.Kind, object json.RawMessage) (json.RawMessage, error) {
	if kind != model.KindFilterRule {
		return object, nil
	}
	var o map[string]json.RawMessage
	if err := json.Unmarshal(object, &o); err != nil {
		return nil, err
	}
	merge := func(to, refs, lits string) error {
		var out []model.Match
		var ids, vals []string
		if b, ok := o[refs]; ok {
			if err := json.Unmarshal(b, &ids); err != nil {
				return err
			}
		}
		if b, ok := o[lits]; ok {
			if err := json.Unmarshal(b, &vals); err != nil {
				return err
			}
		}
		out = append(model.RefMatches(ids...), model.LiteralMatches(vals...)...)
		delete(o, lits)
		if refs != to {
			delete(o, refs)
		}
		if len(out) == 0 {
			delete(o, to)
			return nil
		}
		b, err := json.Marshal(out)
		o[to] = b
		return err
	}
	for _, m := range [][3]string{{"source", "source", "source_nets"}, {"destination", "destination", "destination_nets"}, {"services", "port_aliases", "ports"}} {
		if err := merge(m[0], m[1], m[2]); err != nil {
			return nil, err
		}
	}
	return json.Marshal(o)
}
