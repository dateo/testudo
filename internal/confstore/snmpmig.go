package confstore

import (
	"encoding/json"

	"github.com/dateo/testudo/internal/model"
)

// Schema 5 to 6 (#46): an SNMP profile's SNMP version was called version,
// the JSON name of Meta's revision, which it hid: the revision was never
// written. It is snmp_version now. A stored "version" that is a string is
// the SNMP version and moves; the revision it hid is set again when the
// record or snapshot is loaded (restoreRevision).
func init() { RegisterMigration(5, migrateSNMPVersion) }

func migrateSNMPVersion(kind model.Kind, object json.RawMessage) (json.RawMessage, error) {
	if kind != model.KindSNMPProfile {
		return object, nil
	}
	var o map[string]json.RawMessage
	if err := json.Unmarshal(object, &o); err != nil {
		return nil, err
	}
	var v string
	if raw, ok := o["version"]; !ok || json.Unmarshal(raw, &v) != nil {
		return object, nil
	}
	if _, set := o["snmp_version"]; !set {
		o["snmp_version"] = o["version"]
	}
	delete(o, "version")
	return json.Marshal(o)
}

// restoreRevision gives an object loaded without a revision the index of
// the record (or snapshot) it comes from. Every committed object has one
// (state.go sets it to the record's index); only a field that hid it, as
// the SNMP profile's did before schema 6, loses it, and without one the
// object could be neither updated nor deleted: If-Match 0 is refused.
func restoreRevision(e model.Entity, index int64) {
	if m := e.GetMeta(); m.Version == 0 {
		m.Version = index
	}
}
