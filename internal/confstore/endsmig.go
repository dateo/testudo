package confstore

import (
	"encoding/json"

	"github.com/noahzmr/testudo/internal/model"
)

// Schema 3 adds the filter rule's optional end time (ADR O7,
// docs/decisions/0021-overview-dashboards.md). Nothing is converted; the step
// exists so a cluster lets no member write the field before every member
// reads it.
func init() {
	RegisterMigration(2, func(_ model.Kind, obj json.RawMessage) (json.RawMessage, error) { return obj, nil })
}
