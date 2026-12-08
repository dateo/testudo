package confstore

import (
	"encoding/json"

	"github.com/dateo/testudo/internal/model"
)

// Schema 7 to 8 (docs/decisions/0045-grants-in-force-together.md): grants
// combine, and exclusivity is opt-in. A resource that was not combinable
// cut its holder's standing access; it keeps that meaning as
// pauses_standing. A grant may now wait without an end; the ones from
// before all have one.
func init() { RegisterMigration(7, migratePausesStanding) }

func migratePausesStanding(kind model.Kind, object json.RawMessage) (json.RawMessage, error) {
	if kind != model.KindAccessResource {
		return object, nil
	}
	var o map[string]json.RawMessage
	if err := json.Unmarshal(object, &o); err != nil {
		return nil, err
	}
	var combinable bool
	if raw, ok := o["combinable"]; ok {
		if err := json.Unmarshal(raw, &combinable); err != nil {
			return nil, err
		}
	}
	delete(o, "combinable")
	if !combinable {
		o["pauses_standing"] = json.RawMessage("true")
	}
	return json.Marshal(o)
}
