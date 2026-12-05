package confapi

import (
	"github.com/dateo/testudo/internal/authz"
)

// mayReadAudit: the audit and identity logs are for administrators and
// auditors (authz.ReadsAudit).
func mayReadAudit(id Identity) bool { return authz.ReadsAudit(id.Permissions) }

// mayDiagnose: making the node reach out (resolve a name, probe a path) is
// the diagnose action of interfaces, firewall or routing, as the console's
// probes are, not a read.
func mayDiagnose(id Identity) bool {
	for _, area := range []string{"interfaces", "firewall", "routing"} {
		if authz.Decide(id.Permissions, authz.Request{Action: "diagnose", Resource: area + ".probe", Anywhere: true}, nil).Allow {
			return true
		}
	}
	return false
}
