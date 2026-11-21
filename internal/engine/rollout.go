package engine

import (
	"log"
	"sort"
	"strings"
	"time"

	"github.com/noahzmr/testudo/internal/cluster"
	"github.com/noahzmr/testudo/internal/confstore"
	"github.com/noahzmr/testudo/internal/model"
)

// A member is taken for alive when it reported within this time (members
// report on every change and every drift check).
const canaryAlive = 2 * time.Minute

// canaryPolicy picks a change's canary from the model's rollout policy: a
// member of the named node or site that answers, else the leader.
func (e *Engine) canaryPolicy(st *confstore.State) (string, int) {
	var pol *model.RolloutPolicy
	for _, o := range st.List(model.KindRolloutPolicy) {
		if p := o.(*model.RolloutPolicy); pol == nil || p.Name < pol.Name {
			pol = p
		}
	}
	if pol == nil {
		return "", MaxFailedMembers
	}
	mgr := e.cluster.mgr
	if mgr == nil || mgr.Node() == nil || (pol.CanaryNode.IsZero() && pol.CanarySite.IsZero()) {
		return "", pol.MaxFailed
	}
	state := mgr.Node().State()
	var want []string // the model's nodes, in order
	for _, o := range st.List(model.KindClusterNode) {
		n := o.(*model.ClusterNode)
		if n.ID == pol.CanaryNode.ID || (!pol.CanarySite.IsZero() && n.Site.ID == pol.CanarySite.ID && pol.CanaryNode.IsZero()) {
			want = append(want, strings.ToLower(n.Hostname), strings.ToLower(n.Name))
		}
	}
	var ids []string
	for id := range state.Members {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		m := state.Members[id]
		if !matches(want, id, m) {
			continue
		}
		if r, ok := state.Results[id]; ok && time.Since(r.At) < canaryAlive {
			return id, pol.MaxFailed
		}
	}
	log.Printf("cluster: no canary of the rollout policy answers; the leader tries the change first")
	return "", pol.MaxFailed
}

func matches(names []string, id string, m cluster.Member) bool {
	for _, n := range names {
		if n != "" && (n == strings.ToLower(id) || n == strings.ToLower(m.Name)) {
			return true
		}
	}
	return false
}
