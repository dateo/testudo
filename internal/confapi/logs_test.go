package confapi

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/noahzmr/testudo/internal/logstore"
)

// Traffic is the firewall's to read, the system's categories the
// system's; terms and ranges reach the store.
func TestLogsAPI(t *testing.T) {
	r := newRig(t)
	dir := t.TempDir()
	st, err := logstore.Open(dir, logstore.Options{Every: 5 * time.Millisecond})
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	st.Add(logstore.Record{Time: now.Add(-time.Minute), Category: "traffic", Action: "drop", Src: "203.0.113.9", Dst: "10.1.2.3", DPort: 22})
	st.Add(logstore.Record{Time: now.Add(-2 * time.Minute), Category: "traffic", Action: "accept", Src: "10.1.0.5", Dst: "198.51.100.7", DPort: 443})
	st.Add(logstore.Record{Time: now, Category: "system", Message: "started"})
	st.Close()
	st, _ = logstore.Open(dir, logstore.Options{})
	defer st.Close()
	r.api.Logs = st
	var page struct {
		Records []logstore.Record `json:"records"`
	}
	res := r.do("fwonly", "GET", "/api/v1/logs?category=traffic&range=1h&q=action:drop", nil)
	if res.status != 200 || json.Unmarshal(res.body, &page) != nil || len(page.Records) != 1 || page.Records[0].Dst != "10.1.2.3" {
		t.Fatalf("traffic as fwonly: %d %s", res.status, res.body)
	}
	if res := r.do("fwonly", "GET", "/api/v1/logs?category=system&range=1h", nil); res.status != 403 {
		t.Fatalf("system as fwonly: %d", res.status)
	}
	if res := r.do("viewer", "GET", "/api/v1/logs/histogram?category=traffic&range=1h&step=10m&by=action", nil); res.status != 200 {
		t.Fatalf("histogram: %d %s", res.status, res.body)
	}
	if res := r.do("viewer", "GET", "/api/v1/logs?category=traffic&q=colour:blue", nil); res.status != 400 {
		t.Fatalf("an unknown field: %d", res.status)
	}
}

// TestLogAreas: every category of the store can be read through the API;
// the Logs viewer's Network access, Network devices and Identity tabs
// answered 400 while the map lacked them.
func TestLogAreas(t *testing.T) {
	for _, c := range logstore.Categories {
		if logArea[c] == "" {
			t.Errorf("category %s has no permission area: the API refuses it", c)
		}
	}
}
