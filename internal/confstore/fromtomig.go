package confstore

import (
	"encoding/json"

	"github.com/noahzmr/testudo/internal/model"
)

// Schema 3 to 4 (ADR P2, docs/design/policy/adr-policy.md): a firewall
// rule and a policy set instance match From and To blocks instead of a
// direction and two zones. The conversion is the one the API applies to
// a request in the old form (model.LegacyZones): in is To This firewall,
// out is From This firewall, source and destination become from_addresses
// and to_addresses; the zone the old direction never rendered is dropped,
// so the kernel's rules stay the same.
func init() { RegisterMigration(3, migrateFromTo) }

func migrateFromTo(kind model.Kind, object json.RawMessage) (json.RawMessage, error) {
	switch kind {
	case model.KindFilterRule:
		var r model.FilterRule
		if err := json.Unmarshal(object, &r); err != nil {
			return nil, err
		}
		return json.Marshal(&r)
	case model.KindPolicySetInstance:
		var i model.PolicySetInstance
		if err := json.Unmarshal(object, &i); err != nil {
			return nil, err
		}
		return json.Marshal(&i)
	}
	return object, nil
}
