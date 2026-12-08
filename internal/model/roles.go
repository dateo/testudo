package model

import "strings"

// RefRole says what a reference means, so a reference can be read as a
// sentence both ways: "Interface lan0 is in zone lan" and "zone lan
// contains interface lan0". Every reference field names its role in its
// ui tag (role=...); a test fails on a reference without one.
type RefRole struct {
	// Uses reads from the object that holds the reference.
	Uses string `json:"uses"`
	// UsedBy reads from the object it points at.
	UsedBy string `json:"used_by"`
}

// RefRoles is the closed list of reference roles.
var RefRoles = map[string]RefRole{
	"in_zone": {"is in", "contains"},
	// Derived objects of a host (docs/decisions/0033-journeys.md, I3).
	"publishes":             {"publishes in DNS", "is published by"},
	"reserves_for":          {"reserves an address for", "has an address reserved by"},
	"in_vrf":                {"routes in", "routes"},
	"matches_from":          {"matches traffic from", "is the source of"},
	"managed_from":          {"is managed from", "is where management comes from for"},
	"matches_to":            {"matches traffic to", "is the destination of"},
	"arrives_on":            {"matches traffic arriving on", "narrows the source of"},
	"leaves_on":             {"matches traffic leaving on", "narrows the destination of"},
	"located_in":            {"matches addresses in", "is a location of"},
	"matches_ports":         {"matches the ports of", "gives ports to"},
	"through":               {"matches traffic through", "carries the traffic of"},
	"translates_on":         {"translates on", "has its traffic translated by"},
	"publishes_address_of":  {"publishes in DNS the address of", "has its address published by"},
	"validates_with":        {"proves its names with", "proves the names of"},
	"routes_via":            {"routes via", "carries the routes of"},
	"reached_on":            {"is reached on", "reaches"},
	"speaks_from":           {"speaks from", "is the source address of"},
	"runs_on":               {"runs on", "runs"},
	"belongs_to":            {"belongs to", "has"},
	"shows":                 {"shows", "is shown on"},
	"member_of":             {"is a member of", "has as member"},
	"has_role":              {"has role", "is the role of"},
	"includes":              {"includes", "is included in"},
	"forwards_to":           {"forwards to", "receives from"},
	"routes_for":            {"routes requests of", "is routed by"},
	"signs_with":            {"uses certificate", "is the certificate of"},
	"uses":                  {"uses", "is used by"},
	"admits":                {"admits members of", "is admitted by"},
	"decided_by":            {"is decided by", "decides"},
	"gives_access":          {"gives access to", "is reached through"},
	"lets_in":               {"lets in", "may request through"},
	"closes_on":             {"closes on the days of", "closes the time steps of"},
	"granted_to":            {"is granted to", "holds"},
	"granted_under":         {"was granted under", "granted"},
	"one_at_a_time_with":    {"is one at a time with", "is one at a time under"},
	"routes_for_members_of": {"routes for the members of", "has its members routed by"},
	"routed_by":             {"routes the addresses of", "is routed into"},
	"protects":              {"protects", "is protected by"},
	"lets_through":          {"lets through to", "is reachable from"},
	"drops":                 {"drops", "is dropped by"},
	"answers":               {"answers", "is answered by"},
	"fences":                {"can fence", "is fenced by"},
	"tries_first":           {"tries first on", "is tried first by"},
	"looks_up":              {"looks up groups in", "is looked up by"},
	"listens_on":            {"listens on", "has listening on it"},
	"serves":                {"serves", "is served by"},
	"built_on":              {"is built on", "carries"},
	"syncs_over":            {"syncs over", "carries the sync of"},
	"client_on":             {"is a client on", "has a client"},
	"delegates_to":          {"hands prefixes to", "gets prefixes from"},
	"scoped_to":             {"applies at", "has"},
	"admitted_by":           {"admits", "is admitted by"},
	"authenticates_with":    {"authenticates with", "is the credential of"},
	// Network access (docs/decisions/0026-nac.md R3).
	"onboards":       {"sets up devices for", "has devices set up by"},
	"issued_for":     {"was issued for", "has the device certificate"},
	"authenticates":  {"asks for network access for", "asks through"},
	"assigns_zone":   {"puts sessions into", "receives sessions of"},
	"applies_to":     {"sets network access for", "has network access set by"},
	"assigns":        {"gives the role", "is given by"},
	"trusts":         {"trusts certificates of", "is trusted by"},
	"matches_device": {"matches", "is matched by"},
}

// RoleOfTag reads role=... from a ui tag.
func RoleOfTag(ui string) string {
	for _, part := range strings.Split(ui, ",") {
		if k, v, ok := strings.Cut(part, "="); ok && k == "role" {
			return v
		}
	}
	return ""
}

// KindsOfTag reads ref=a|b from a ui tag.
func KindsOfTag(ui string) []Kind {
	for _, part := range strings.Split(ui, ",") {
		if k, v, ok := strings.Cut(part, "="); ok && k == "ref" {
			var out []Kind
			for _, x := range strings.Split(v, "|") {
				out = append(out, Kind(x))
			}
			return out
		}
	}
	return nil
}
