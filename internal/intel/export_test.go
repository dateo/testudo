package intel

import (
	"bytes"
	"context"
	"strings"
	"testing"
)

func exported(t *testing.T, format string) string {
	t.Helper()
	s := NewStore(t.TempDir())
	s.Sync(context.Background(), []Source{{ID: "x", Name: "mine", Importer: "lines", Transport: "local",
		Entries: []string{"198.51.100.7", "10.0.0.0/8", "bad.example", "https://bad.example/x?a='b'"}, Defaults: Attrs{Category: "c2", Confidence: 80}}})
	var b bytes.Buffer
	if err := s.Export(&b, "x", "mine", format); err != nil {
		t.Fatal(err)
	}
	return b.String()
}

func TestExportList(t *testing.T) {
	got := exported(t, "list")
	for _, want := range []string{"198.51.100.7\n", "10.0.0.0/8\n", "bad.example\n"} {
		if !strings.Contains(got, want) || strings.Contains(got, "/32") {
			t.Fatalf("%q", got)
		}
	}
}

func TestExportCSVAndJSON(t *testing.T) {
	if c := exported(t, "csv"); !strings.HasPrefix(c, "type,value,category") || !strings.Contains(c, "net,198.51.100.7,c2,80") {
		t.Fatalf("csv: %q", c)
	}
	if j := exported(t, "json"); !strings.HasPrefix(j, "[{") || !strings.Contains(j, `"value":"bad.example"`) {
		t.Fatalf("json: %q", j)
	}
}

// What Testudo exports as STIX it reads back as the same records.
func TestExportSTIXRoundTrip(t *testing.T) {
	bundle := exported(t, "stix21")
	got, rejects, err := readAs(t, "stix21", bundle, Options{})
	if err != nil || len(rejects) != 0 || len(got) != 4 {
		t.Fatalf("%v %v %+v", err, rejects, got)
	}
	if again := exported(t, "stix21"); !strings.Contains(again, strings.Split(strings.Split(bundle, `"indicator--`)[1], `"`)[0]) {
		t.Fatal("the IDs are not stable")
	}
	var b bytes.Buffer
	if err := NewStore(t.TempDir()).Export(&b, "none", "none", "list"); err != ErrNoRecords {
		t.Fatalf("a source without records: %v", err)
	}
}
