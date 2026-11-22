package ips

import (
	"fmt"
	"slices"
	"sort"
	"strings"
)

// AppRule is an application rule as Suricata runs it: connections of the
// applications, to the server names, between the addresses are accepted
// (pass: the rest of the rules leave them alone) or dropped.
type AppRule struct {
	Name   string `json:"name"`
	Accept bool   `json:"accept,omitempty"`
	// Applications are Suricata's names of application protocols.
	Applications []string `json:"applications,omitempty"`
	// ServerNames are host names, each matching itself and its subdomains,
	// or *.name matching only the subdomains.
	ServerNames []string `json:"server_names,omitempty"`
	// Source and Destination are addresses and networks; empty is any.
	Source      []string `json:"source,omitempty"`
	Destination []string `json:"destination,omitempty"`
	// SourceSet and DestinationSet name the address set a side matches
	// instead, where it takes aliases filled at run time.
	SourceSet      string `json:"source_set,omitempty"`
	DestinationSet string `json:"destination_set,omitempty"`
}

// AddressSet is one side of application rules that takes aliases filled
// at run time (URL tables, intelligence, users): a category of Suricata's
// IP reputation, whose list is loaded again with the rules when the
// aliases' content changes.
type AddressSet struct {
	Name   string   `json:"name"`
	Static []string `json:"static,omitempty"`
	// Aliases are the run-time aliases, by ID.
	Aliases []string `json:"aliases,omitempty"`
}

// The reputation files, and how many sets Suricata's categories hold.
const (
	CategoriesFile = "categories.txt"
	ReputationFile = "reputation.list"
	MaxAddressSets = 59
)

// CategoriesText numbers the sets from 1.
func CategoriesText(sets []AddressSet) string {
	var b strings.Builder
	for i, set := range sets {
		fmt.Fprintf(&b, "%d,%s,testudo application rules\n", i+1, set.Name)
	}
	return b.String()
}

// ReputationText lists each set's addresses and networks: its own and its
// aliases' content now.
func ReputationText(sets []AddressSet, content map[string][]string) string {
	var b strings.Builder
	for i, set := range sets {
		addrs := append([]string(nil), set.Static...)
		for _, id := range set.Aliases {
			addrs = append(addrs, content[id]...)
		}
		sort.Strings(addrs)
		for _, a := range slices.Compact(addrs) {
			fmt.Fprintf(&b, "%s,%d,1\n", a, i+1)
		}
	}
	return b.String()
}

// AppsFile holds the application rules.
const AppsFile = "apps.rules"

// The application rules number from here (the local range), up to
// maxAppSignatures.
const (
	appSIDBase       = 1800000
	maxAppSignatures = 100000
)

// nameBuffers are where a server name shows, by application.
var nameBuffers = []struct{ app, buffer string }{
	{"tls", "tls.sni"},
	{"http", "http.host"},
	{"quic", "quic.sni"},
}

// AppRulesText renders the rules. Drops alert instead where Suricata only
// watches a copy (ips false).
func AppRulesText(rules []AppRule, ips bool) (string, error) {
	sorted := append([]AppRule(nil), rules...)
	sort.SliceStable(sorted, func(i, j int) bool { return sorted[i].Name < sorted[j].Name })
	var b strings.Builder
	b.WriteString("# Written by testudo from the application rules.\n")
	sid := appSIDBase
	for _, r := range sorted {
		action := "alert"
		switch {
		case r.Accept:
			action = "pass"
		case ips:
			action = "drop"
		}
		src, dst := addressList(r.Source), addressList(r.Destination)
		var rep string
		if r.SourceSet != "" {
			src, rep = "any", rep+"iprep:src,"+r.SourceSet+",>,0; "
		}
		if r.DestinationSet != "" {
			dst, rep = "any", rep+"iprep:dst,"+r.DestinationSet+",>,0; "
		}
		msg := "testudo app rule " + msgText(r.Name)
		emit := func(proto, match string) error {
			if sid-appSIDBase >= maxAppSignatures {
				return fmt.Errorf("ips: the application rules need more than %d signatures", maxAppSignatures)
			}
			fmt.Fprintf(&b, "%s %s %s any -> %s any (msg:%q; %s%sflow:to_server; sid:%d; rev:1;)\n", action, proto, src, dst, msg, rep, match, sid)
			sid++
			return nil
		}
		if len(r.Applications) == 0 && len(r.ServerNames) == 0 {
			return "", fmt.Errorf("application rule %s: it names no application and no server name", r.Name)
		}
		if len(r.ServerNames) == 0 {
			for _, app := range sortedApps(r.Applications) {
				if err := emit(app, ""); err != nil {
					return "", err
				}
			}
			continue
		}
		var buffers []struct{ app, buffer string }
		for _, nb := range nameBuffers {
			if len(r.Applications) == 0 || contains(r.Applications, nb.app) {
				buffers = append(buffers, nb)
			}
		}
		if len(buffers) == 0 {
			return "", fmt.Errorf("application rule %s: server names are seen only in tls and http and quic", r.Name)
		}
		for _, name := range r.ServerNames {
			name = strings.ToLower(strings.TrimSuffix(name, "."))
			pattern, exact := "."+name, true
			if rest, ok := strings.CutPrefix(name, "*."); ok {
				pattern, exact = "."+rest, false
			}
			for _, nb := range buffers {
				match := nb.buffer + "; "
				if exact {
					match += "dotprefix; "
				}
				match += fmt.Sprintf("content:%q; endswith; ", pattern)
				if nb.buffer != "http.host" { // that one is in lower case already
					match += "nocase; "
				}
				if err := emit(nb.app, match); err != nil {
					return "", err
				}
			}
		}
	}
	return b.String(), nil
}

func addressList(in []string) string {
	if len(in) == 0 {
		return "any"
	}
	list := append([]string(nil), in...)
	sort.Strings(list)
	return "[" + strings.Join(list, ",") + "]"
}

func sortedApps(in []string) []string {
	out := append([]string(nil), in...)
	sort.Strings(out)
	return slices.Compact(out)
}

func contains(list []string, v string) bool {
	for _, x := range list {
		if x == v {
			return true
		}
	}
	return false
}

// msgText keeps a name to what a rule's message may hold.
func msgText(s string) string {
	return strings.Map(func(r rune) rune {
		if r == '"' || r == ';' || r == '\\' || r < 0x20 || r > 0x7e {
			return '_'
		}
		return r
	}, s)
}
