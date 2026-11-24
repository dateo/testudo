package confstore

import (
	"encoding/json"

	"github.com/noahzmr/testudo/internal/model"
)

// Schema 4 to 5 (ADR I2, docs/design/identity/adr-identity-rules.md): a
// group's one claim value becomes a mapping from any identity provider,
// the conversion the API applies to a request in the old form.
func init() { RegisterMigration(4, migrateGroupMappings) }

func migrateGroupMappings(kind model.Kind, object json.RawMessage) (json.RawMessage, error) {
	if kind != model.KindGroup {
		return object, nil
	}
	var g model.Group
	if err := json.Unmarshal(object, &g); err != nil {
		return nil, err
	}
	return json.Marshal(&g)
}
