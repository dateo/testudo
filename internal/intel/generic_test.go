package intel

import (
	"strings"
	"testing"
)

func readAs(t *testing.T, name, body string, o Options) ([]Record, []string, error) {
	t.Helper()
	imp, ok := ImporterNamed(name)
	if !ok {
		t.Fatalf("no format %s", name)
	}
	var rejects []string
	o.Reject = func(raw, why string) { rejects = append(rejects, raw+": "+why) }
	var got []Record
	err := imp.Read(strings.NewReader(body), o, func(r Record) error { got = append(got, r); return nil })
	return got, rejects, err
}

func TestLinesTellsTypes(t *testing.T) {
	got, _, err := readAs(t, "lines", "# mixed\n198.51.100.7\n10.0.0.0/8 the lan\nbad.example\nhttps://bad.example/x\n", Options{})
	if err != nil || len(got) != 4 || got[0].Type != Network || got[1].Value != "10.0.0.0/8" || got[2].Type != Domain || got[3].Type != URL {
		t.Fatalf("%+v %v", got, err)
	}
}

func TestCSVByColumn(t *testing.T) {
	body := "ip;kind;tags\n198.51.100.7;C2;cobalt strike\n198.51.100.8;botnet;\nnot-an-ip;c2;\n"
	got, rejects, err := readAs(t, "csv", body, Options{ValueType: Network, Column: 1, CategoryColumn: 2, TagsColumn: 3, Delimiter: "semicolon", Header: true})
	if err != nil || len(got) != 2 || got[0].Category != "c2" || len(got[0].Tags) != 2 || got[1].Category != "botnet" {
		t.Fatalf("%+v %v", got, err)
	}
	if len(rejects) != 1 || !strings.HasPrefix(rejects[0], "not-an-ip;c2;") {
		t.Fatalf("rejects: %v", rejects)
	}
}

func TestJSONByPath(t *testing.T) {
	body := `{"data": [{"ip": "198.51.100.7"}, {"ip": "198.51.100.8"}, {"other": 1}]}`
	got, _, err := readAs(t, "json", body, Options{Path: "data.ip"})
	if err != nil || len(got) != 2 {
		t.Fatalf("%+v %v", got, err)
	}
	if _, _, err := readAs(t, "json", body, Options{Path: "nope.ip"}); err == nil {
		t.Fatal("a path with nothing at it passed")
	}
	got, _, _ = readAs(t, "json", `["bad.example", "198.51.100.9"]`, Options{})
	if len(got) != 2 || got[0].Type != Domain {
		t.Fatalf("an array of values: %+v", got)
	}
}

func TestSTIX(t *testing.T) {
	body := `{"type": "bundle", "objects": [
	  {"type": "indicator", "id": "indicator--1", "pattern_type": "stix", "pattern": "[ipv4-addr:value = '198.51.100.7'] OR [domain-name:value = 'bad.example']", "labels": ["c2"], "confidence": 80},
	  {"type": "indicator", "id": "indicator--2", "pattern": "[url:value = 'https://bad.example/x']"},
	  {"type": "indicator", "id": "indicator--3", "pattern": "[file:hashes.'SHA-256' = 'abc']"},
	  {"type": "indicator", "id": "indicator--4", "pattern": "[ipv4-addr:value = '198.51.100.8' AND ipv4-addr:value = '198.51.100.9']"},
	  {"type": "indicator", "id": "indicator--5", "revoked": true, "pattern": "[ipv4-addr:value = '198.51.100.10']"},
	  {"type": "indicator", "id": "indicator--6", "valid_until": "2001-01-01T00:00:00Z", "pattern": "[ipv4-addr:value = '198.51.100.11']"},
	  {"type": "ipv6-addr", "id": "ipv6-addr--1", "value": "2001:db8::7"},
	  {"type": "relationship", "id": "relationship--1"}
	]}`
	got, rejects, err := readAs(t, "stix21", body, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 4 || got[0].Confidence != 80 || got[0].Tags[0] != "c2" || got[1].Type != Domain || got[2].Type != URL || got[3].Value != "2001:db8::7/128" {
		t.Fatalf("%+v", got)
	}
	if len(rejects) != 2 || !strings.Contains(rejects[0], "file:hashes") || !strings.Contains(rejects[1], "OR") {
		t.Fatalf("rejects: %v", rejects)
	}
}
