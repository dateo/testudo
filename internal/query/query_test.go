package query

import (
	"encoding/json"
	"reflect"
	"testing"
)

func objs(t *testing.T, s string) []map[string]any {
	t.Helper()
	var out []map[string]any
	if err := json.Unmarshal([]byte(s), &out); err != nil {
		t.Fatal(err)
	}
	return out
}

const rules = `[
 {"name":"web-in","source_nets":["0.0.0.0/0"],"destination_nets":["10.1.0.10"],"ports":["443"],"hits":5000,"enabled":true,"zone":"dmz"},
 {"name":"ssh-admin","source_nets":["10.9.0.0/24"],"destination_nets":["10.1.0.0/16"],"ports":["22"],"hits":12,"enabled":true,"zone":"lan"},
 {"name":"smb-block","source_nets":["0.0.0.0/0"],"destination_nets":["10.1.0.20"],"ports":["445","139"],"hits":0,"enabled":false,"zone":"lan"}
]`

func names(l []map[string]any) []string {
	var out []string
	for _, o := range l {
		out = append(out, o["name"].(string))
	}
	return out
}

func filter(l []map[string]any, q string) []string {
	var out []map[string]any
	terms := Parse(q)
	for _, o := range l {
		if Match(o, terms) {
			out = append(out, o)
		}
	}
	return names(out)
}

func TestTermsLikeTheConsoleTable(t *testing.T) {
	l := objs(t, rules)
	for q, want := range map[string][]string{
		"smb":                          {"smb-block"},
		"destination_nets:10.1.0.0/24": {"web-in", "smb-block"},
		"source_nets:10.9.0.0/16":      {"ssh-admin"},
		"hits:>10 -name:web":           {"ssh-admin"},
		"zone:dmz,lan hits:0":          {"smb-block"},
		"enabled:no":                   {"smb-block"},
		"hits:10-6000":                 {"web-in", "ssh-admin"},
		"hits:>1k":                     {"web-in"},
		`name:"ssh-admin"`:             {"ssh-admin"},
		"colour:red":                   nil,
		"ports:445":                    {"smb-block"},
		"":                             {"web-in", "ssh-admin", "smb-block"},
	} {
		if got := filter(l, q); !reflect.DeepEqual(got, want) {
			t.Errorf("%q: %v, want %v", q, got, want)
		}
	}
}

func TestParseKeepsQuotesListsAndExclusion(t *testing.T) {
	got := Parse(`web -state:down port:443,8443 name:"two words"`)
	want := []Term{{Values: []string{"web"}}, {Field: "state", Neg: true, Values: []string{"down"}},
		{Field: "port", Values: []string{"443", "8443"}}, {Field: "name", Values: []string{"two words"}}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("%#v", got)
	}
}

func TestSortNumbersTextAndAbsent(t *testing.T) {
	l := objs(t, rules+``)
	l = append(l, map[string]any{"name": "no-hits"})
	Sort(l, ParseSort("-hits,name"))
	if got := names(l); !reflect.DeepEqual(got, []string{"web-in", "ssh-admin", "smb-block", "no-hits"}) {
		t.Errorf("by hits: %v", got)
	}
	Sort(l, ParseSort("name"))
	if got := names(l); got[0] != "no-hits" || got[3] != "web-in" {
		t.Errorf("by name: %v", got)
	}
}
