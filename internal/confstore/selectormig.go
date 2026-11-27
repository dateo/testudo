package confstore

import (
	"context"
	"strings"

	"github.com/noahzmr/testudo/internal/model"
)

// MigrateIntelSelectors makes the source selectors of intel aliases name
// their source by ID (ADR 0008, built with ADR 0032 E6): source:<name>
// becomes source:<uuid>, so a renamed source stays selected and its "used
// by" can be found. Selectors of names no source has stay as they are.
// It returns how many aliases changed.
func (s *Store) MigrateIntelSelectors(ctx context.Context) (int, error) {
	st := s.Current()
	ids := map[string]string{}
	for _, e := range st.objects[model.KindIntelSource] {
		m := e.GetMeta()
		ids[m.Name] = m.ID
	}
	var ops []Op
	for _, e := range st.objects[model.KindAlias] {
		a := e.(*model.Alias)
		if a.Type != "intel" {
			continue
		}
		changed := false
		entries := make([]string, len(a.Entries))
		for i, entry := range a.Entries {
			parts := strings.Split(entry, "&")
			for j, part := range parts {
				key, val, ok := strings.Cut(strings.TrimSpace(part), ":")
				if !ok || !strings.EqualFold(key, "source") {
					continue
				}
				if id, ok := ids[strings.TrimSpace(val)]; ok {
					parts[j] = "source:" + id
					changed = true
				}
			}
			entries[i] = strings.Join(parts, "&")
		}
		if !changed {
			continue
		}
		b := *a
		b.Entries = entries
		ops = append(ops, Op{Type: OpUpdate, Kind: model.KindAlias, ID: a.ID, IfMatch: a.Version, Object: mustJSON(&b)})
	}
	if len(ops) == 0 {
		return 0, nil
	}
	if _, err := s.Commit(ctx, "system", "intel source selectors name their source by ID (ADR 0008)", ops); err != nil {
		return 0, err
	}
	return len(ops), nil
}
