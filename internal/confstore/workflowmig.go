package confstore

import (
	"encoding/json"

	"github.com/dateo/testudo/internal/model"
)

// Schema 6 to 7 (docs/decisions/0043-access-workflows-and-device-posture.md):
// an access policy's flat fields become its workflow, steps in the order
// they apply: who (users, groups, everyone), from (from_zones), a second
// factor (requires_mfa), an approval (requires_approval) and the grant
// (max_duration). A resource is exclusive unless combinable; the resources
// from before were not exclusive, so they become combinable and the
// upgrade cuts no sessions.
func init() { RegisterMigration(6, migrateWorkflow) }

func migrateWorkflow(kind model.Kind, object json.RawMessage) (json.RawMessage, error) {
	var o map[string]json.RawMessage
	switch kind {
	case model.KindAccessResource:
		if err := json.Unmarshal(object, &o); err != nil {
			return nil, err
		}
		o["combinable"] = json.RawMessage("true")
		return json.Marshal(o)
	case model.KindAccessPolicy:
	default:
		return object, nil
	}
	var old struct {
		Users            []model.Ref[model.User]  `json:"users"`
		Groups           []model.Ref[model.Group] `json:"groups"`
		Everyone         bool                     `json:"everyone"`
		MaxDuration      string                   `json:"max_duration"`
		RequiresApproval bool                     `json:"requires_approval"`
		RequiresMFA      bool                     `json:"requires_mfa"`
		FromZones        []model.Ref[model.Zone]  `json:"from_zones"`
	}
	if err := json.Unmarshal(object, &o); err != nil {
		return nil, err
	}
	if _, done := o["steps"]; done {
		return object, nil
	}
	if err := json.Unmarshal(object, &old); err != nil {
		return nil, err
	}
	steps := []model.AccessStep{{Type: model.StepWho, Users: old.Users, Groups: old.Groups, Everyone: old.Everyone}}
	if len(old.FromZones) > 0 {
		steps = append(steps, model.AccessStep{Type: model.StepFrom, Zones: old.FromZones})
	}
	if old.RequiresMFA {
		steps = append(steps, model.AccessStep{Type: model.StepSecondFactor})
	}
	if old.RequiresApproval {
		steps = append(steps, model.AccessStep{Type: model.StepApproval})
	}
	steps = append(steps, model.AccessStep{Type: model.StepGrant, MaxDuration: old.MaxDuration})
	b, err := json.Marshal(steps)
	if err != nil {
		return nil, err
	}
	for _, k := range []string{"users", "groups", "everyone", "max_duration", "requires_approval", "requires_mfa", "from_zones"} {
		delete(o, k)
	}
	o["steps"] = b
	return json.Marshal(o)
}
