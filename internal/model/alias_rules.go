package model

import (
	"fmt"
	"strings"
)

// Rules checks an alias's entries by its type, value by value (ADR P1 in
// docs/development/design-system/policy): what the packet filter can render, said per entry
// so the console marks the one that is wrong. Intelligence selectors are
// checked where they are understood (fwrender, internal/intel).
func (a *Alias) Rules() []FieldError {
	var out []FieldError
	bad := func(i int, v, want string) {
		out = append(out, FieldError{Field: fmt.Sprintf("entries[%d]", i), Rule: "alias_" + a.Type, Value: v,
			Message: fmt.Sprintf("%s is not valid: expected %s for a %s list", v, want, a.Type)})
	}
	for i, e := range a.Entries {
		switch a.Type {
		case "host", "network":
			if !validCIDROrIP(e) {
				bad(i, e, "an address or a network")
			}
		case "port":
			if !validPortRange(e) {
				bad(i, e, "a port or a range such as 8000-8100")
			}
		case "geoip":
			// Either case: the feed compares upper case.
			if len(e) != 2 || strings.Trim(strings.ToUpper(e), "ABCDEFGHIJKLMNOPQRSTUVWXYZ") != "" {
				bad(i, e, "a two-letter country code such as DE")
			}
		case "fqdn":
			// A name, not a pattern: a wildcard cannot be resolved.
			if strings.HasPrefix(e, "*.") || !ValidHostname(e) || !strings.Contains(strings.TrimSuffix(e, "."), ".") || validCIDROrIP(e) {
				bad(i, e, "a DNS name such as phone.example.org")
			}
		case "identity":
			if strings.TrimSpace(e) != e || strings.ContainsAny(e, " \t") || e == GroupPrefix {
				bad(i, e, "a user name or group: and a group's name")
			}
		}
	}
	return out
}

// GroupPrefix marks an identity alias entry that names a group.
const GroupPrefix = "group:"
