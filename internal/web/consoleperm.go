package web

import (
	"encoding/json"
	"github.com/dateo/testudo/internal/authz"
	"net/http"
	"strings"

	"github.com/dateo/testudo/internal/confapi"
	"github.com/dateo/testudo/internal/identity"
	"github.com/dateo/testudo/internal/model"
	"github.com/dateo/testudo/internal/perm"
)

// The console decides its routes with the route table (routeneeds.go);
// what acts on this node needs the permission on this node.

// mayHere reports whether p may do action on one of areas for this node:
// a permission without a scope, or one for this node or its site.
func (s *Server) mayHere(p identity.Principal, action string, areas ...string) bool {
	here := model.ScopeGlobal
	var siteOf perm.SiteOf
	if st := s.modelState(); st != nil && s.Engine != nil {
		if _, node := s.Engine.NodeLocation(st); node != "" {
			here = model.NodeScope(node)
		}
		siteOf = confapi.SiteOf(st)
	}
	for _, a := range areas {
		// An area ("firewall") or one kind's resource
		// ("firewall.filter_rule").
		res := a
		if !strings.Contains(a, ".") {
			res = a + ".*"
		}
		r := authz.Request{Action: action, Resource: res, Scope: here}
		if action == "update" {
			r.Groups = []string{"general"}
		}
		if authz.Decide(p.Permissions, r, siteOf).Allow {
			return true
		}
	}
	return false
}

// liveAreas says which area each part of the live snapshot belongs to. A
// part is sent to a session that may read one of its areas on this node;
// parts not listed are the shell's own (session, clock, uptime, jobs) and
// go to everyone. A test fails when the snapshot gains a part that is in
// neither list.
var liveAreas = map[string][]string{
	"grade":           {"interfaces", "system"},
	"capture":         {"firewall", "interfaces"},
	"targets":         {"interfaces", "system"},
	"dns":             {"interfaces", "services", "system"},
	"flows":           {"firewall", "interfaces"},
	"devices":         {"discovery"},
	"ifaces":          {"interfaces"},
	"routes":          {"routing"},
	"watcher":         {"routing"},
	"firewall":        {"firewall"},
	"firewall_rules":  {"firewall.filter_rule"},
	"firewall_policy": {"firewall.firewall_policy"},
	"model_rules":     {"firewall.filter_rule"},
	"model_nat":       {"firewall.nat_rule"},
	"firewall_log":    {"firewall"},
	"ipsec":           {"vpn.ipsec_tunnel"},
	"identities":      {"access", "nac"},
	"log_exports":     {"logging.log_export"},
	"wireguard":       {"vpn.wg_tunnel", "vpn.wg_peer"},
	"neighbours":      {"interfaces", "discovery"},
	"ip_conflicts":    {"interfaces", "discovery"},
	"conntrack":       {"firewall"},
	"anomalies":       {"interfaces", "firewall", "system"},
	"thresholds":      {"interfaces", "system"},
	"tcpdump":         {"firewall", "interfaces"},
	"ipfix":           {"firewall", "interfaces"},
	"latency_series":  {"interfaces", "system"},
	"dns_series":      {"interfaces", "services", "system"},
	"bandwidth":       {"firewall", "interfaces"},
	"top_hosts":       {"firewall", "interfaces"},
	"top_processes":   {"firewall", "interfaces"},
	"top_services":    {"firewall", "interfaces"},
	"telemetry":       {"interfaces", "system"},
	"wifi":            {"interfaces"},
	"subsystems":      {"system", "cluster"},
	"audit":           {"system", "iam"},
}

// liveShared lists the parts every session gets.
var liveShared = map[string]bool{
	"session": true, "jobs": true, "uptime": true, "clock": true, "privsep": true, "access_rev": true,
}

// liveFilter returns which snapshot parts a principal may see here; nil
// means all of them.
func (s *Server) liveFilter(p identity.Principal) func(key string) bool {
	all := true
	allowed := map[string]bool{}
	for key, areas := range liveAreas {
		ok := s.mayHere(p, "view", areas...)
		if key == "audit" {
			// Who did what names people: administrators and auditors.
			ok = ok && authz.ReadsAudit(p.Permissions)
		}
		allowed[key] = ok
		all = all && ok
	}
	if all {
		return nil
	}
	return func(key string) bool {
		if liveShared[key] {
			return true
		}
		return allowed[key]
	}
}

// filterParts keeps the parts keep allows (all for a nil keep).
func filterParts[V any](parts map[string]V, keep func(string) bool) map[string]V {
	if keep == nil {
		return parts
	}
	out := make(map[string]V, len(parts))
	for k, v := range parts {
		if keep(k) {
			out[k] = v
		}
	}
	return out
}

// filteredSnapshot is the snapshot as JSON with only the parts keep allows.
func filteredSnapshot(snap any, keep func(string) bool) ([]byte, error) {
	raw, err := json.Marshal(snap)
	if err != nil || keep == nil {
		return raw, err
	}
	var parts map[string]json.RawMessage
	if err := json.Unmarshal(raw, &parts); err != nil {
		return nil, err
	}
	return json.Marshal(filterParts(parts, keep))
}

// liveFilterOf is liveFilter for the request's session.
func (s *Server) liveFilterOf(r *http.Request) func(string) bool {
	rec, _ := r.Context().Value(sessionCtxKey).(*sessionRecord)
	if rec == nil {
		return func(key string) bool { return liveShared[key] }
	}
	return s.liveFilter(rec.principal)
}
