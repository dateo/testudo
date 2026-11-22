package confstore

import (
	"github.com/noahzmr/testudo/internal/model"
)

// WithSecrets is the state as a node's renderers and integrations need it:
// every moved secret (ADR 0007) filled in from the credential its object,
// or a site or node override of it, names. value reads a credential's
// value from the node's secret store; a credential it cannot read leaves
// the field empty. The result is for rendering only: it is never stored,
// replicated or shown.
func (s *State) WithSecrets(value func(credID string) ([]byte, error)) *State {
	if len(s.objects[model.KindCredential]) == 0 {
		return s
	}
	cache := map[string]string{}
	get := func(id string) (string, bool) {
		if v, ok := cache[id]; ok {
			return v, v != ""
		}
		b, err := value(id)
		if err != nil {
			b = nil
		}
		cache[id] = string(b)
		return cache[id], len(b) > 0
	}
	touched := map[model.Kind]map[string]model.Entity{}
	for _, m := range model.MovedSecrets {
		for id, orig := range s.objects[m.Kind] {
			e := orig
			if t, ok := touched[m.Kind][id]; ok {
				e = t
			}
			ref := m.Ref(e)
			overrides := false
			for _, o := range e.GetMeta().Overrides {
				if _, ok := o.Values[m.Credential].(string); ok {
					overrides = true
				}
			}
			if (ref == nil || ref.ID == "") && !overrides {
				continue
			}
			if e == orig {
				e = model.Clone(orig)
				ref = m.Ref(e)
			}
			if ref != nil && ref.ID != "" {
				if v, ok := get(ref.ID); ok {
					*m.Inline(e) = v
				}
			}
			for _, o := range e.GetMeta().Overrides {
				if cid, ok := o.Values[m.Credential].(string); ok {
					if v, ok := get(cid); ok {
						o.Values[m.Field] = v
					}
				}
			}
			if touched[m.Kind] == nil {
				touched[m.Kind] = map[string]model.Entity{}
			}
			touched[m.Kind][id] = e
		}
	}
	if len(touched) == 0 {
		return s
	}
	ns := &State{index: s.index, hash: s.hash, objects: make(map[model.Kind]map[string]model.Entity, len(s.objects)), changesets: s.changesets}
	for k, objs := range s.objects {
		if t := touched[k]; t != nil {
			m := make(map[string]model.Entity, len(objs))
			for id, e := range objs {
				m[id] = e
			}
			for id, e := range t {
				m[id] = e
			}
			objs = m
		}
		ns.objects[k] = objs
	}
	// References are the same: only secret strings differ.
	if p := s.rev.Load(); p != nil {
		ns.rev.Store(p)
	}
	return ns
}
