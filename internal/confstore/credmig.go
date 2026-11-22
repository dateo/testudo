package confstore

import (
	"context"
	"encoding/json"
	"strconv"
	"strings"
	"time"

	"github.com/noahzmr/testudo/internal/model"
)

// MoveSecrets moves the secrets objects kept inline into credentials (ADR
// 0007), in one change by the actor system: each value becomes a
// credential named after its object, whose value put writes to the secret
// store; the object references it and its inline field is emptied. A
// value set by a site or node override becomes a credential of its own
// that the override names. A source key of the form id:key becomes a
// basic credential. An enabled source whose URL takes a key it never had
// is disabled. It returns how many objects it changed.
func (s *Store) MoveSecrets(ctx context.Context, put func(credID string, value []byte) error) (int, error) {
	st := s.Current()
	var ops []Op
	names := map[string]bool{}
	for _, e := range st.objects[model.KindCredential] {
		names[e.GetMeta().Name] = true
	}
	name := func(want string) string {
		want = strings.Map(func(r rune) rune {
			if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '.' || r == '-' || r == '_' {
				return r
			}
			return '-'
		}, want)
		if len(want) > 60 {
			want = want[:60]
		}
		n := want
		for i := 2; names[n]; i++ {
			n = want[:min(len(want), 56)] + "-" + strconv.Itoa(i)
		}
		names[n] = true
		return n
	}
	now := time.Now().UTC()
	changed := 0
	// newCred makes a credential for one value and returns its id.
	newCred := func(owner model.Entity, m model.MovedSecret, salt, value string) (string, error) {
		c := &model.Credential{Meta: model.Meta{ID: derivedID("secret:"+m.Field+salt, owner.GetMeta().ID),
			Name: name(string(owner.Kind()) + "-" + owner.GetMeta().Name + suffix(m, salt)), Scope: owner.GetMeta().Scope,
			Description: "The " + strings.ReplaceAll(m.Field, "_", " ") + " of " + owner.GetMeta().Name + ", moved out of it."},
			Type: m.Type, ValueSet: true, SetAt: now, SetBy: "system"}
		if m.Field == "token" {
			if user, pass, ok := strings.Cut(value, ":"); ok {
				c.Type, c.Username, value = "basic", user, pass
			}
		}
		if err := put(c.ID, []byte(value)); err != nil {
			return "", err
		}
		cj, _ := json.Marshal(c)
		ops = append(ops, Op{Type: OpCreate, Kind: model.KindCredential, ID: c.ID, Object: cj})
		return c.ID, nil
	}
	kinds := map[model.Kind]bool{}
	for _, m := range model.MovedSecrets {
		kinds[m.Kind] = true
	}
	for _, info := range model.Kinds() {
		if !kinds[info.Kind] {
			continue
		}
		for _, orig := range sortedByName(st.objects[info.Kind]) {
			e := model.Clone(orig)
			touched := false
			for _, m := range model.MovedSecretsOf(info.Kind) {
				inline, ref := m.Inline(e), m.Ref(e)
				if inline == nil || ref == nil {
					continue
				}
				if *inline != "" && ref.ID == "" {
					id, err := newCred(e, m, "", *inline)
					if err != nil {
						return 0, err
					}
					ref.ID = id
				}
				if *inline != "" {
					*inline, touched = "", true
				}
				// Overrides that set the secret for a site or a node.
				for i, o := range e.GetMeta().Overrides {
					v, ok := o.Values[m.Field].(string)
					if !ok {
						continue
					}
					delete(o.Values, m.Field)
					touched = true
					if v == "" || v == model.SecretMask {
						continue
					}
					id, err := newCred(e, m, "@"+string(o.Scope), v)
					if err != nil {
						return 0, err
					}
					o.Values[m.Credential] = id
					e.GetMeta().Overrides[i] = o
				}
				// A source that never had the key its URL takes.
				if m.Field == "token" && ref.ID == "" && model.Enabled(e) && strings.Contains(urlOf(e), "{token}") {
					if on := enabledField(e); on != nil {
						*on, touched = false, true
					}
				}
			}
			if touched {
				ej, _ := json.Marshal(e)
				ops = append(ops, Op{Type: OpUpdate, Kind: info.Kind, ID: e.GetMeta().ID, Object: ej, IfMatch: orig.GetMeta().Version})
				changed++
			}
		}
	}
	if len(ops) == 0 {
		return 0, nil
	}
	if _, err := s.Commit(ctx, "system", "inline secrets move into credentials (ADR 0007)", ops); err != nil {
		return 0, err
	}
	return changed, nil
}

// suffix tells the credentials of one object apart: by field when it has
// several, by scope for an override's.
func suffix(m model.MovedSecret, salt string) string {
	out := ""
	if len(model.MovedSecretsOf(m.Kind)) > 1 {
		out = "-" + strings.TrimSuffix(strings.TrimSuffix(m.Field, "_password"), "_key")
	}
	if scope, ok := strings.CutPrefix(salt, "@"); ok {
		_, target, _ := strings.Cut(scope, ":")
		out += "-" + target[:min(len(target), 8)]
	}
	return out
}

func enabledField(e model.Entity) *bool {
	switch v := e.(type) {
	case *model.IntelSource:
		return &v.Enabled
	case *model.IPSRuleSource:
		return &v.Enabled
	}
	return nil
}

func urlOf(e model.Entity) string {
	switch v := e.(type) {
	case *model.IntelSource:
		return v.URL
	case *model.IPSRuleSource:
		return v.URL
	}
	return ""
}
