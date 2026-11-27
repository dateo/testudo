package engine

import (
	"os"

	"github.com/noahzmr/testudo/internal/health"
)

// LoginIdentity is what the sign-in page shows before anyone signs in, so
// an administrator can tell they are on the right box (docs/development/design-system/
// components/LoginPage): the node's name, its role in a cluster, whether it
// is healthy, and the build.
type LoginIdentity struct {
	Node    string
	Role    string // "Standalone", "Leader", "Member", "Member without quorum"
	Healthy bool
	Version string
	// Notice is the sign-in notice of the node settings that apply here;
	// Hidden says the identity is not to be shown before sign-in.
	Notice string
	Hidden bool
}

// LoginIdentity returns this node's identity for the sign-in page.
func (e *Engine) LoginIdentity() LoginIdentity {
	id := LoginIdentity{Node: e.cfg.NodeName, Role: "Standalone", Version: Version}
	if id.Node == "" {
		id.Node, _ = os.Hostname()
	}
	if id.Version == "" {
		id.Version = "development build"
	}
	if m := e.cluster.mgr; m != nil {
		st := m.Status()
		switch {
		case !st.Member:
		case !st.Quorum:
			id.Role = "Member without quorum"
		case st.Leader == st.ID:
			id.Role = "Leader"
		default:
			id.Role = "Member"
		}
	}
	if e.conf.store != nil {
		if st := e.conf.store.Current(); st != nil {
			site, node := e.locate(st)
			if ns := nodeSettings(st, site, node); ns != nil {
				id.Notice, id.Hidden = ns.LoginNotice, ns.LoginHideIdentity
			}
		}
	}
	if e.sup != nil {
		worst, core := e.SelfHealth()
		id.Healthy = worst == health.StateOK && !core
	}
	return id
}
