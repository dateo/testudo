package ips

import (
	"strings"
	"testing"
)

func TestAppRulesText(t *testing.T) {
	rules := []AppRule{
		{Name: "no-ssh", Applications: []string{"ssh", "ssh"}, Source: []string{"10.1.0.0/24", "10.0.0.5"}},
		{Name: `ok "partner"; x`, Accept: true, ServerNames: []string{"Partner.Example."}},
		{Name: "only-subdomains", Applications: []string{"tls", "dns"}, ServerNames: []string{"*.cdn.example"}, Destination: []string{"2001:db8::/32"}},
	}
	got, err := AppRulesText(rules, true)
	if err != nil {
		t.Fatal(err)
	}
	want := `# Written by testudo from the application rules.
drop ssh [10.0.0.5,10.1.0.0/24] any -> any any (msg:"testudo app rule no-ssh"; flow:to_server; sid:1800000; rev:1;)
pass tls any any -> any any (msg:"testudo app rule ok _partner__ x"; tls.sni; dotprefix; content:".partner.example"; endswith; nocase; flow:to_server; sid:1800001; rev:1;)
pass http any any -> any any (msg:"testudo app rule ok _partner__ x"; http.host; dotprefix; content:".partner.example"; endswith; flow:to_server; sid:1800002; rev:1;)
pass quic any any -> any any (msg:"testudo app rule ok _partner__ x"; quic.sni; dotprefix; content:".partner.example"; endswith; nocase; flow:to_server; sid:1800003; rev:1;)
drop tls any any -> [2001:db8::/32] any (msg:"testudo app rule only-subdomains"; tls.sni; content:".cdn.example"; endswith; nocase; flow:to_server; sid:1800004; rev:1;)
`
	if got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
	// A side with run-time aliases matches its address set.
	got, _ = AppRulesText([]AppRule{{Name: "feed", Applications: []string{"ssh"}, SourceSet: "set1", Destination: []string{"10.0.0.1"}}}, true)
	if !strings.Contains(got, `drop ssh any any -> [10.0.0.1] any (msg:"testudo app rule feed"; iprep:src,set1,>,0; flow:to_server;`) {
		t.Errorf("rule over a set:\n%s", got)
	}
	sets := []AddressSet{{Name: "set1", Static: []string{"192.0.2.1"}, Aliases: []string{"a"}}, {Name: "set2", Aliases: []string{"b"}}}
	if c := CategoriesText(sets); c != "1,set1,testudo application rules\n2,set2,testudo application rules\n" {
		t.Errorf("categories:\n%s", c)
	}
	if r := ReputationText(sets, map[string][]string{"a": {"10.0.0.0/8", "192.0.2.1"}, "b": {"2001:db8::/32"}}); r != "10.0.0.0/8,1,1\n192.0.2.1,1,1\n2001:db8::/32,2,1\n" {
		t.Errorf("reputation:\n%s", r)
	}

	// Where Suricata only watches, a drop alerts.
	if got, _ := AppRulesText(rules[:1], false); !strings.Contains(got, "\nalert ssh ") {
		t.Errorf("detection only:\n%s", got)
	}
	for name, r := range map[string]AppRule{
		"nothing to match":           {Name: "x"},
		"names outside tls and http": {Name: "x", Applications: []string{"ssh"}, ServerNames: []string{"a.example"}},
	} {
		if _, err := AppRulesText([]AppRule{r}, true); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}
