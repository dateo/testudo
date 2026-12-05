package confapi

import (
	"github.com/dateo/testudo/internal/authz"
	"github.com/dateo/testudo/internal/perm"
)

// mayReadAudit: the audit log and the identity log name people (who signed
// in from where, who changed what), so an administrator or an auditor
// reads them, not every reader. A plain read (*:read, system:read) carries
// view.personal for the objects it shows; here that does not count: the
// right must be given as such (*:view.personal, system.*:view.personal, as
// the auditor role does) or come with write on the system.
func mayReadAudit(id Identity) bool {
	for _, p := range id.Permissions {
		if pp, ok := perm.Parse(p); ok && pp.Verb == "read" {
			continue
		}
		if authz.Decide([]string{p}, authz.Request{Action: "view.personal", Resource: SystemArea + ".audit"}, nil).Allow {
			return true
		}
	}
	return false
}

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
