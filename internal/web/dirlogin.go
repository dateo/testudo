package web

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"sort"
	"time"

	"github.com/noahzmr/testudo/internal/confstore"
	"github.com/noahzmr/testudo/internal/dirauth"
	"github.com/noahzmr/testudo/internal/identity"
	"github.com/noahzmr/testudo/internal/model"
)

// A directory proves a login that is not a local user's: LDAP and Active
// Directory, RADIUS, TACACS+. They are asked in their order; the first that knows
// the user and password decides.

type directory struct {
	name, source string
	order        int
	auth         func(ctx context.Context, user, password string) ([]string, error)
}

func directories(st *confstore.State) []directory {
	if st == nil {
		return nil
	}
	var out []directory
	for _, o := range st.List(model.KindLDAPDirectory) {
		d := o.(*model.LDAPDirectory)
		if !d.Enabled {
			continue
		}
		c := dirauth.FromModel(d)
		out = append(out, directory{name: d.Name, source: identity.SourceLDAP, order: d.Order, auth: c.Authenticate})
	}
	for _, o := range st.List(model.KindRADIUSServer) {
		d := o.(*model.RADIUSServer)
		if !d.Enabled {
			continue
		}
		c := dirauth.RADIUS{Servers: d.Servers, Secret: d.Secret, NASIdentifier: d.NASIdentifier, GroupAttribute: d.GroupAttribute}
		out = append(out, directory{name: d.Name, source: identity.SourceRADIUS, order: d.Order, auth: c.Authenticate})
	}
	for _, o := range st.List(model.KindTACACSServer) {
		d := o.(*model.TACACSServer)
		if !d.Enabled {
			continue
		}
		c := dirauth.TACACS{Servers: d.Servers, Secret: d.Secret, Service: d.Service, GroupAttribute: d.GroupAttribute}
		out = append(out, directory{name: d.Name, source: identity.SourceTACACS, order: d.Order, auth: c.Authenticate})
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].order != out[j].order {
			return out[i].order < out[j].order
		}
		return out[i].name < out[j].name
	})
	return out
}

// directoryLogin tries the directories. ok is false when none accepted the
// login, which then goes on to the host's PAM stack (the break-glass
// accounts) or is refused.
func (s *Server) directoryLogin(w http.ResponseWriter, r *http.Request, st *confstore.State, user, pass string) bool {
	dirs := directories(st)
	if len(dirs) == 0 {
		return false
	}
	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()
	for _, d := range dirs {
		groups, err := d.auth(ctx, user, pass)
		if errors.Is(err, dirauth.ErrInvalid) {
			continue
		}
		if err != nil {
			log.Printf("login: directory %s: %v", d.name, err)
			continue
		}
		from := clientIP(r)
		login := identity.Login{Source: d.source, Username: user, Groups: groups}
		p, err := identity.Resolve(st, login)
		if err == nil && !consoleAccess(p) {
			err = identity.ErrNoRole
		}
		if err != nil {
			msg := "your account has no role on this system; ask an administrator"
			if errors.Is(err, identity.ErrDisabled) {
				msg = "account disabled"
			}
			s.Engine.Audit(user, "login", fmt.Sprintf(`{"source":%q,"directory":%q,"result":"denied","from":%q}`, d.source, d.name, from), err)
			w.WriteHeader(http.StatusForbidden)
			_ = s.loginTmpl.Execute(w, s.loginView(loginView{Error: msg, Username: user}))
			return true
		}
		s.startSession(w, p, &login, nil)
		s.Engine.Audit(p.Name, "login", fmt.Sprintf(`{"source":%q,"directory":%q,"role":%q,"from":%q}`, d.source, d.name, p.LegacyRole(), from), nil)
		http.Redirect(w, r, s.afterLogin(w, r), http.StatusSeeOther)
		return true
	}
	return false
}
