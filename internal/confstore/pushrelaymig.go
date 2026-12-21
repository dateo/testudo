package confstore

import (
	"encoding/json"

	"github.com/dateo/testudo/internal/model"
)

// Schema 9 to 10 (ADR 0042, M2): nodes push through the relay that holds
// the app's APNs key, so the node settings lose their own APNs key, team,
// topic and key credential. The credential object itself stays until an
// administrator deletes it; push needs the relay's URL set again.
func init() { RegisterMigration(9, migratePushRelay) }

func migratePushRelay(kind model.Kind, object json.RawMessage) (json.RawMessage, error) {
	if kind != model.KindNodeSettings {
		return object, nil
	}
	var o map[string]json.RawMessage
	if err := json.Unmarshal(object, &o); err != nil {
		return nil, err
	}
	changed := false
	for _, f := range []string{"apns_key_id", "apns_team_id", "apns_topic", "apns_credential"} {
		if _, ok := o[f]; ok {
			delete(o, f)
			changed = true
		}
	}
	if !changed {
		return object, nil
	}
	return json.Marshal(o)
}
