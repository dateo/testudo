package confstore

import (
	"context"
	"net"
	"sort"
	"strconv"

	"github.com/noahzmr/testudo/internal/model"
)

// MigrateRADIUSAccounting moves the old accounting listeners onto
// FreeRADIUS (docs/decisions/0026-nac.md R9): each radius_accounting
// becomes one radius_client that only reports accounting, with its client
// networks, its shared secret's credential and its options (group
// attribute, group lookup, session timeout, a port other than 1813), in
// one change by the actor system, keeping the object's ID so every
// reference stays. One without a credential cannot be moved (its secret is
// not in the model); it is left and returned in skipped. It returns how
// many it moved.
func (s *Store) MigrateRADIUSAccounting(ctx context.Context) (moved int, skipped []string, err error) {
	st := s.Current()
	var olds []*model.RADIUSAccounting
	for _, e := range st.objects[model.KindRADIUSAcct] {
		olds = append(olds, e.(*model.RADIUSAccounting))
	}
	if len(olds) == 0 {
		return 0, nil, nil
	}
	sort.Slice(olds, func(i, j int) bool { return olds[i].Name < olds[j].Name })
	taken := map[string]bool{}
	for _, e := range st.objects[model.KindRADIUSClient] {
		taken[e.GetMeta().Name] = true
	}
	var ops []Op
	for _, a := range olds {
		if a.Credential.IsZero() {
			skipped = append(skipped, a.Name)
			continue
		}
		name := a.Name
		for i := 2; taken[name]; i++ {
			name = a.Name + "-" + strconv.Itoa(i)
		}
		taken[name] = true
		c := &model.RADIUSClient{
			Meta: model.Meta{ID: a.ID, Name: name, Description: a.Description, Scope: a.Scope, Labels: a.Labels,
				MadeWith: &model.OwnerRef{Kind: model.KindRADIUSAcct, ID: a.ID}},
			Enabled: a.Enabled, Addresses: append([]string(nil), a.Clients...), Secret: a.Credential,
			Vendor: "generic", AccountingOnly: true, GroupAttribute: a.GroupAttribute, Directory: a.Directory,
			SessionTimeout: a.SessionTimeout,
		}
		if _, port, err := net.SplitHostPort(a.Listen); err == nil {
			if p, err := strconv.Atoi(port); err == nil && p != 1813 && p >= 1024 {
				c.AccountingPort = p
			}
		}
		ops = append(ops,
			Op{Type: OpDelete, Kind: model.KindRADIUSAcct, ID: a.ID, IfMatch: a.Version},
			Op{Type: OpCreate, Kind: model.KindRADIUSClient, ID: c.ID, Object: mustJSON(c)})
		moved++
	}
	if len(ops) == 0 {
		return 0, skipped, nil
	}
	if _, err := s.Commit(ctx, "system", "RADIUS accounting moves to FreeRADIUS: accounting-only RADIUS clients", ops); err != nil {
		return 0, skipped, err
	}
	return moved, skipped, nil
}
