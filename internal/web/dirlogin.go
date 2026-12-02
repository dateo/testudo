package web

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"log"
	"net/http"
	"sort"
	"time"

	"github.com/dateo/testudo/internal/confstore"
	"github.com/dateo/testudo/internal/dirauth"
	"github.com/dateo/testudo/internal/identity"
	"github.com/dateo/testudo/internal/model"
)

// A directory proves a login that is not a local user's: LDAP and Active
// Directory, RADIUS, TACACS+. They are asked in their order; the first that knows
// the user and password decides.

type directory struct {
	name, source string
	order        int
	auth         func(ctx context.Context, user, password string) ([]string, error)
}

func (s *Server) directories(st *confstore.State) []directory {
	if st == nil {
		return nil
	}
	// The directories sign in with their credentials' values.
	st = s.Engine.FillSecrets(st)
	var out []directory
	for _, o := range st.List(model.KindLDAPDirectory) {
		d := o.(*model.LDAPDirectory)
		if !d.Enabled {
			continue
		}
		c := dirauth.FromModel(d)
		c.Resolver = s.Engine.Resolver()
		out = append(out, directory{name: d.Name, source: identity.SourceLDAP, order: d.Order, auth: c.Authenticate})
	}
	for _, o := range st.List(model.KindRADIUSServer) {
		d := o.(*model.RADIUSServer)
		if !d.Enabled {
			continue
		}
		c := dirauth.RADIUS{Servers: d.Servers, Secret: d.Secret, NASIdentifier: d.NASIdentifier, GroupAttribute: d.GroupAttribute, Resolver: s.Engine.Resolver()}
		out = append(out, directory{name: d.Name, source: identity.SourceRADIUS, order: d.Order, auth: c.Authenticate})
	}
	for _, o := range st.List(model.KindTACACSServer) {
		d := o.(*model.TACACSServer)
		if !d.Enabled {
			continue
		}
		c := dirauth.TACACS{Servers: d.Servers, Secret: d.Secret, Service: d.Service, GroupAttribute: d.GroupAttribute, Resolver: s.Engine.Resolver()}
		if d.TLS {
			cfg, err := s.tacacsTLS(st, d)
			if err != nil {
				log.Printf("tacacs %s: %v", d.Name, err)
				continue
			}
			c.TLS = cfg
		}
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
	dirs := s.directories(st)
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
			msg := msgNoRole
			if errors.Is(err, identity.ErrDisabled) {
				msg = msgDisabled
			}
			s.Engine.Audit(user, "login", fmt.Sprintf(`{"source":%q,"directory":%q,"result":"denied","from":%q}`, d.source, d.name, from), err)
			w.WriteHeader(http.StatusForbidden)
			_ = s.loginTmpl.Execute(w, s.loginView(loginView{Error: msg, Username: user}))
			return true
		}
		if !s.secondFactor(w, r, &sessionRecord{user: p.Name, role: p.LegacyRole(), principal: p, login: &login}, "", false) {
			return true
		}
		s.Engine.Audit(p.Name, "login", fmt.Sprintf(`{"source":%q,"directory":%q,"role":%q,"from":%q}`, d.source, d.name, p.LegacyRole(), from), nil)
		http.Redirect(w, r, s.afterLogin(w, r), http.StatusSeeOther)
		return true
	}
	return false
}

// tacacsTLS is how the console speaks TLS to a TACACS+ server: the
// authority its certificate is checked against and the client certificate
// offered.
func (s *Server) tacacsTLS(st *confstore.State, d *model.TACACSServer) (*tls.Config, error) {
	cfg := &tls.Config{MinVersion: tls.VersionTLS13}
	if d.ServerCA != "" {
		cfg.RootCAs = x509.NewCertPool()
		if !cfg.RootCAs.AppendCertsFromPEM([]byte(d.ServerCA)) {
			return nil, errors.New("the server authority holds no certificate")
		}
	}
	if d.Certificate.IsZero() {
		return cfg, nil
	}
	e, ok := st.Get(model.KindCertificate, d.Certificate.ID)
	if !ok {
		return nil, errors.New("the client certificate is gone")
	}
	cert := e.(*model.Certificate)
	if cert.ChainPEM == "" || cert.KeyRef == "" || s.Engine == nil {
		return nil, fmt.Errorf("the certificate %s has no chain and key on this node", cert.Name)
	}
	key, err := s.Engine.Secret(cert.KeyRef)
	if err != nil {
		return nil, fmt.Errorf("the certificate's key is not on this node: %w", err)
	}
	pair, err := tls.X509KeyPair([]byte(cert.ChainPEM), key)
	if err != nil {
		return nil, err
	}
	cfg.Certificates = []tls.Certificate{pair}
	return cfg, nil
}
