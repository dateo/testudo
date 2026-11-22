package confstore

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"github.com/noahzmr/testudo/internal/model"
)

// MoveSourceTokens moves the tokens intelligence and signature sources kept
// inline into credentials (ADR 0007), in one change by the actor system:
// each token becomes a credential (basic for id:key, bearer otherwise)
// whose value put writes to the secret store, the source references it and
// its token field is emptied. An enabled source whose URL takes a key it
// never had is disabled. It returns how many sources it changed.
func (s *Store) MoveSourceTokens(ctx context.Context, put func(credID string, value []byte) error) (int, error) {
	st := s.Current()
	var ops []Op
	names := map[string]bool{}
	for _, e := range st.objects[model.KindCredential] {
		names[e.GetMeta().Name] = true
	}
	name := func(want string) string {
		if len(want) > 63 {
			want = want[:63]
		}
		n := want
		for i := 2; names[n]; i++ {
			n = want[:min(len(want), 58)] + "-" + itoa(i)
		}
		names[n] = true
		return n
	}
	now := time.Now().UTC()
	moved := 0
	for _, kind := range []model.Kind{model.KindIntelSource, model.KindIPSRuleSource} {
		for _, e := range sortedByName(st.objects[kind]) {
			var token *string
			var cred *model.Ref[model.Credential]
			switch src := model.Clone(e).(type) {
			case *model.IntelSource:
				token, cred = &src.Token, &src.Credential
				e = src
			case *model.IPSRuleSource:
				token, cred = &src.Token, &src.Credential
				e = src
			}
			if token == nil || cred.ID != "" {
				continue
			}
			if *token == "" {
				// An enabled source that never had its key failed every
				// fetch; it is switched off rather than left failing.
				if on := enabledField(e); on != nil && *on && strings.Contains(urlOf(e), "{token}") {
					*on = false
					ej, _ := json.Marshal(e)
					ops = append(ops, Op{Type: OpUpdate, Kind: kind, ID: e.GetMeta().ID, Object: ej, IfMatch: e.GetMeta().Version})
					moved++
				}
				continue
			}
			c := &model.Credential{Meta: model.Meta{ID: derivedID("source-token", e.GetMeta().ID), Name: name(e.GetMeta().Name + "-key"),
				Scope: e.GetMeta().Scope, Description: "The key of " + e.GetMeta().Name + ", moved out of the source."},
				Type: "bearer", ValueSet: true, SetAt: now, SetBy: "system"}
			value := *token
			if user, pass, ok := strings.Cut(value, ":"); ok {
				c.Type, c.Username, value = "basic", user, pass
			}
			if err := put(c.ID, []byte(value)); err != nil {
				return 0, err
			}
			cred.ID, *token = c.ID, ""
			cj, _ := json.Marshal(c)
			ej, _ := json.Marshal(e)
			ops = append(ops, Op{Type: OpCreate, Kind: model.KindCredential, ID: c.ID, Object: cj},
				Op{Type: OpUpdate, Kind: kind, ID: e.GetMeta().ID, Object: ej, IfMatch: e.GetMeta().Version})
			moved++
		}
	}
	if len(ops) == 0 {
		return 0, nil
	}
	if _, err := s.Commit(ctx, "system", "keys of intelligence and signature sources move into credentials (ADR 0007)", ops); err != nil {
		return 0, err
	}
	return moved, nil
}

func itoa(i int) string { b, _ := json.Marshal(i); return string(b) }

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
