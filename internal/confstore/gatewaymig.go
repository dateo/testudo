package confstore

import (
	"crypto/sha256"
	"encoding/json"
	"strings"

	"github.com/dateo/testudo/internal/model"
	"github.com/google/uuid"
)

// Schema 8 to 9 (docs/decisions/0046-managed-guacd.md): the Guacamole
// integration of node settings becomes a remote gateway of its own, in
// external mode, with the settings' scope; the settings lose the fields.
// A resource's broker_ref (a Guacamole connection) is its template, with
// no gateway: it takes the node's.
func init() {
	RegisterMigration(8, migrateGatewayFields)
	RegisterSplit(8, splitGateway)
}

func migrateGatewayFields(kind model.Kind, object json.RawMessage) (json.RawMessage, error) {
	switch kind {
	case model.KindNodeSettings, model.KindAccessResource:
	default:
		return object, nil
	}
	var o map[string]json.RawMessage
	if err := json.Unmarshal(object, &o); err != nil {
		return nil, err
	}
	fix := func(values map[string]json.RawMessage) {
		for k, v := range values {
			switch {
			case kind == model.KindAccessResource && k == "broker_ref":
				delete(values, k)
				if string(v) != `""` {
					values["template"] = v
				}
			case kind == model.KindNodeSettings && strings.HasPrefix(k, "guacamole_"):
				delete(values, k)
			}
		}
	}
	fix(o)
	// Overrides carry the fields too; one left without values goes.
	if raw, ok := o["overrides"]; ok {
		var ovs []map[string]json.RawMessage
		if err := json.Unmarshal(raw, &ovs); err != nil {
			return nil, err
		}
		kept := ovs[:0]
		for _, ov := range ovs {
			var values map[string]json.RawMessage
			if err := json.Unmarshal(ov["values"], &values); err != nil {
				return nil, err
			}
			fix(values)
			if len(values) == 0 {
				continue
			}
			ov["values"], _ = json.Marshal(values)
			kept = append(kept, ov)
		}
		if len(kept) == 0 {
			delete(o, "overrides")
		} else {
			o["overrides"], _ = json.Marshal(kept)
		}
	}
	return json.Marshal(o)
}

// GatewayOfSettings is the ID of the remote gateway the node settings with
// the ID become: a UUID of version 4's form, the same on every member.
func GatewayOfSettings(settingsID string) string {
	sum := sha256.Sum256([]byte("remote_gateway/" + settingsID))
	sum[6] = sum[6]&0x0f | 0x40
	sum[8] = sum[8]&0x3f | 0x80
	return uuid.Must(uuid.FromBytes(sum[:16])).String()
}

// splitGateway makes the gateway of node settings that name a Guacamole,
// and removes it again when a later record of before the step clears the
// address or deletes the settings.
func splitGateway(kind model.Kind, id string, object json.RawMessage) []SplitOff {
	if kind != model.KindNodeSettings || id == "" {
		return nil
	}
	gw := SplitOff{Kind: model.KindRemoteGateway, ID: GatewayOfSettings(id)}
	if object == nil {
		return []SplitOff{gw}
	}
	var ns struct {
		Name       string          `json:"name"`
		Scope      json.RawMessage `json:"scope"`
		URL        string          `json:"guacamole_url"`
		APIUser    string          `json:"guacamole_api_user"`
		Credential json.RawMessage `json:"guacamole_credential"`
	}
	if err := json.Unmarshal(object, &ns); err != nil || ns.URL == "" {
		return []SplitOff{gw}
	}
	o := map[string]any{
		"id": gw.ID, "name": "guacamole-" + ns.Name, "scope": ns.Scope,
		"description": "Moved from the Guacamole fields of the node settings " + ns.Name + ".",
		"made_with":   map[string]string{"kind": string(model.KindNodeSettings), "id": id},
		"mode":        model.GatewayExternal, "url": ns.URL, "api_user": ns.APIUser,
	}
	cred := ""
	_ = json.Unmarshal(ns.Credential, &cred)
	if cred != "" {
		o["api_credential"] = cred
	}
	// Without the account it waits, disabled, as brokering was off.
	o["enabled"] = cred != "" && ns.APIUser != ""
	gw.Object, _ = json.Marshal(o)
	return []SplitOff{gw}
}
