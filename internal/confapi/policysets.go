package confapi

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sort"

	"github.com/noahzmr/testudo/internal/confstore"
	"github.com/noahzmr/testudo/internal/model"
)

// InstanceSync is what a sync does to one instance's rules.
type InstanceSync struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Created int    `json:"created"`
	Updated int    `json:"updated"`
	Deleted int    `json:"deleted"`
}

// instanceRuleID is the ID of an instance's n-th rule.
func instanceRuleID(instance string, n int) string {
	return confstore.DerivedID("policy-set-instance-rule", instance, fmt.Sprint(n))
}

// syncOps are the changes that make the rules of the instances what their
// sets say: created, updated where they differ, deleted where the set lost
// rules.
func syncOps(st *confstore.State, instances []*model.PolicySetInstance) ([]confstore.Op, []InstanceSync, error) {
	var ops []confstore.Op
	var out []InstanceSync
	have := map[string][]*model.FilterRule{}
	for _, e := range st.List(model.KindFilterRule) {
		if w := e.GetMeta().MadeWith; w != nil && w.Kind == model.KindPolicySetInstance {
			have[w.ID] = append(have[w.ID], e.(*model.FilterRule))
		}
	}
	for _, inst := range instances {
		o, ok := st.Get(model.KindPolicySet, inst.Set.ID)
		if !ok {
			return nil, nil, fmt.Errorf("policy set %s of %s does not exist", inst.Set.ID, inst.Name)
		}
		sum := InstanceSync{ID: inst.ID, Name: inst.Name}
		want := inst.Expand(o.(*model.PolicySet), instanceRuleID)
		cur := map[string]*model.FilterRule{}
		for _, r := range have[inst.ID] {
			cur[r.ID] = r
		}
		for _, r := range want {
			if len(r.Name) > 63 {
				r.Name = r.Name[:63]
			}
			obj, _ := json.Marshal(r)
			old := cur[r.ID]
			delete(cur, r.ID)
			if old == nil {
				ops = append(ops, confstore.Op{Type: confstore.OpCreate, Kind: model.KindFilterRule, ID: r.ID, Object: obj})
				sum.Created++
				continue
			}
			if sameRule(old, r) {
				continue
			}
			ops = append(ops, confstore.Op{Type: confstore.OpUpdate, Kind: model.KindFilterRule, ID: r.ID, Object: obj, IfMatch: old.Version})
			sum.Updated++
		}
		stale := make([]string, 0, len(cur))
		for id := range cur {
			stale = append(stale, id)
		}
		sort.Strings(stale)
		for _, id := range stale {
			ops = append(ops, confstore.Op{Type: confstore.OpDelete, Kind: model.KindFilterRule, ID: id, IfMatch: cur[id].Version})
			sum.Deleted++
		}
		out = append(out, sum)
	}
	return ops, out, nil
}

// sameRule compares what a rule does, not when it was written.
func sameRule(a, b *model.FilterRule) bool {
	strip := func(r *model.FilterRule) string {
		c := *r
		c.Meta = model.Meta{Name: r.Name, Scope: r.Scope, Description: r.Description, Labels: r.Labels, MadeWith: r.MadeWith}
		j, _ := json.Marshal(c)
		return string(j)
	}
	return strip(a) == strip(b)
}

// syncPolicySet answers POST /api/v1/policy-sets/{id}/sync and
// POST /api/v1/policy-set-instances/{id}/sync: the changes that bring the
// rules of every instance of a set (or of one instance) in line, as a
// change set to review and apply; nothing is applied here.
func (s *Server) syncPolicySet(w http.ResponseWriter, r *http.Request, info model.KindInfo) {
	id := r.PathValue("id")
	if !who(r).Can("firewall", "write") {
		fail(w, http.StatusForbidden, "forbidden", "needs firewall:write")
		return
	}
	st := s.Store.Current()
	var instances []*model.PolicySetInstance
	for _, e := range st.List(model.KindPolicySetInstance) {
		i := e.(*model.PolicySetInstance)
		if (info.Kind == model.KindPolicySet && i.Set.ID == id) || (info.Kind == model.KindPolicySetInstance && i.ID == id) {
			instances = append(instances, i)
		}
	}
	if _, ok := st.Get(info.Kind, id); !ok {
		fail(w, http.StatusNotFound, "not_found", fmt.Sprintf("%s %s does not exist", info.Kind, id))
		return
	}
	ops, sum, err := syncOps(st, instances)
	if err != nil {
		fail(w, http.StatusUnprocessableEntity, "invalid", err.Error())
		return
	}
	s.stage(w, r, "sync "+string(info.Kind)+" "+id, ops, sum)
}

// detachInstance answers POST /api/v1/policy-set-instances/{id}/detach: the
// instance's rules become ordinary rules and the instance goes, in one
// change set to review and apply.
func (s *Server) detachInstance(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if !who(r).Can("firewall", "write") {
		fail(w, http.StatusForbidden, "forbidden", "needs firewall:write")
		return
	}
	st := s.Store.Current()
	inst, ok := st.Get(model.KindPolicySetInstance, id)
	if !ok {
		fail(w, http.StatusNotFound, "not_found", "the instance does not exist")
		return
	}
	var ops []confstore.Op
	for _, e := range st.List(model.KindFilterRule) {
		if w := e.GetMeta().MadeWith; w != nil && w.ID == id {
			rule := e.(*model.FilterRule)
			rule.MadeWith = nil
			delete(rule.Labels, "policy_set")
			rule.Description = "Was rule of policy set instance " + inst.GetMeta().Name + "."
			obj, _ := json.Marshal(rule)
			ops = append(ops, confstore.Op{Type: confstore.OpUpdate, Kind: model.KindFilterRule, ID: rule.ID, Object: obj, IfMatch: rule.Version})
		}
	}
	ops = append(ops, confstore.Op{Type: confstore.OpDelete, Kind: model.KindPolicySetInstance, ID: id, IfMatch: inst.GetMeta().Version})
	s.stage(w, r, "detach "+inst.GetMeta().Name, ops, nil)
}

// stage puts ops into a new change set of the caller and answers its ID.
func (s *Server) stage(w http.ResponseWriter, r *http.Request, name string, ops []confstore.Op, detail any) {
	if len(ops) == 0 {
		writeJSON(w, http.StatusOK, map[string]any{"changeset": nil, "instances": detail})
		return
	}
	cs, err := s.Store.PutChangeSet(r.Context(), who(r).Name, confstore.ChangeSet{Name: name, Owner: who(r).Name, Ops: ops}, 0)
	if err != nil {
		s.writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"changeset": cs.ID, "instances": detail})
}
