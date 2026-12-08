package confstore

import (
	"encoding/json"
	"testing"

	"github.com/dateo/testudo/internal/model"
)

// TestMigratePausesStanding: a resource that was not combinable keeps
// pausing its holder's standing access; a combinable one does not; other
// kinds stay as they are.
func TestMigratePausesStanding(t *testing.T) {
	for in, want := range map[string]bool{
		`{"id":"r","name":"r","type":"network"}`:                    true,
		`{"id":"r","name":"r","type":"network","combinable":false}`: true,
		`{"id":"r","name":"r","type":"network","combinable":true}`:  false,
	} {
		out, err := migratePausesStanding(model.KindAccessResource, json.RawMessage(in))
		if err != nil {
			t.Fatal(err)
		}
		var o map[string]any
		_ = json.Unmarshal(out, &o)
		if _, left := o["combinable"]; left {
			t.Errorf("%s: combinable is still there: %s", in, out)
		}
		var r model.AccessResource
		if err := json.Unmarshal(out, &r); err != nil || r.PausesStanding != want {
			t.Errorf("%s: pauses standing %v, want %v", in, r.PausesStanding, want)
		}
	}
	z := json.RawMessage(`{"id":"z","name":"z"}`)
	if same, _ := migratePausesStanding(model.KindZone, z); string(same) != string(z) {
		t.Error("another kind changed")
	}
}
