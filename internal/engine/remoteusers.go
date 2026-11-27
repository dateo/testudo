package engine

import (
	"context"
	"encoding/json"
	"log"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/noahzmr/testudo/internal/confstore"
	"github.com/noahzmr/testudo/internal/identity"
	"github.com/noahzmr/testudo/internal/model"
)

// Remote users (ADR I1 in docs/development/design-system/identity): a single sign-on (OIDC,
// SAML) the provider proved registers the person as a user of the model
// at the first sign-in, without roles, so rules and access policies can
// name them and their groups before they are online. Every later sign-in
// replaces the groups its claims map to (ADR I2: no directory sync, only
// the mapping). The user is written as the system, through the leader in a
// cluster.

// signInRefresh: a sign-in that changes nothing is written again only
// after this long, so the model does not grow a record per sign-in.
const signInRefresh = 24 * time.Hour

var notObjName = regexp.MustCompile(`[^A-Za-z0-9._-]+`)

// RegisterSignIn records a single sign-on of a person: a new remote user,
// or the mapped groups and last sign-in of the one they are. It returns at
// once; the write happens in the background.
func (e *Engine) RegisterSignIn(login identity.Login) {
	if login.Source != identity.SourceOIDC && login.Source != identity.SourceSAML {
		return
	}
	if e.conf.store == nil || login.Username == "" {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		ops, reason := signInOps(e.conf.store.Current(), login, time.Now().UTC())
		if len(ops) == 0 {
			return
		}
		if err := e.systemChange(ctx, reason, ops); err != nil {
			log.Printf("identity: %s: %v", reason, err)
		}
	}()
}

// signInOps are the model changes one sign-in makes: none when the user
// is disabled or nothing changed lately.
func signInOps(st *confstore.State, login identity.Login, now time.Time) ([]confstore.Op, string) {
	source := map[string]string{identity.SourceOIDC: "oidc", identity.SourceSAML: "saml"}[login.Source]
	var user *model.User
	for _, o := range st.List(model.KindUser) {
		u := o.(*model.User)
		if u.Source != source {
			continue
		}
		if (login.Subject != "" && u.Subject == login.Subject) || (u.Subject == "" && strings.EqualFold(u.Username, login.Username)) {
			user = u
			break
		}
	}
	var groups []model.Ref[model.Group]
	for _, id := range identity.MappedGroups(st, login) {
		groups = append(groups, model.Ref[model.Group]{ID: id})
	}
	if user == nil {
		name := strings.Trim(notObjName.ReplaceAllString(login.Username, "-"), "-._")
		if len(name) > 63 {
			name = name[:63]
		}
		if name == "" {
			return nil, ""
		}
		taken := func(n string) bool {
			for _, o := range st.List(model.KindUser) {
				if o.GetMeta().Name == n || o.(*model.User).Username == n {
					return true
				}
			}
			return false
		}
		for taken(name) {
			name += "-" + source
			if len(name) > 63 || taken(name) {
				return nil, ""
			}
		}
		u := &model.User{Meta: model.Meta{ID: confstore.NewID(), Name: name, Scope: model.ScopeGlobal,
			Description: "Registered through single sign-on (" + source + ")"},
			Username: name, Source: source, Subject: login.Subject, Remote: true, MappedGroups: groups, MappedAt: &now, LastSignIn: &now}
		raw, err := json.Marshal(u)
		if err != nil {
			return nil, ""
		}
		return []confstore.Op{{Type: confstore.OpCreate, Kind: model.KindUser, ID: u.ID, Object: raw}}, "remote user " + name + " registered"
	}
	if user.Disabled {
		return nil, ""
	}
	same := slices.EqualFunc(user.MappedGroups, groups, func(a, b model.Ref[model.Group]) bool { return a.ID == b.ID })
	if same && user.LastSignIn != nil && now.Sub(*user.LastSignIn) < signInRefresh && (login.Subject == "" || user.Subject != "") {
		return nil, ""
	}
	u := *user
	u.MappedGroups, u.MappedAt, u.LastSignIn = groups, &now, &now
	if u.Subject == "" {
		u.Subject = login.Subject // pinned at the first sign-in after it was made by name
	}
	raw, err := json.Marshal(&u)
	if err != nil {
		return nil, ""
	}
	return []confstore.Op{{Type: confstore.OpUpdate, Kind: model.KindUser, ID: u.ID, Object: raw, IfMatch: user.Version}}, "sign-in of " + user.Name
}
