// Package dirauth proves a user name and password against a directory: an
// LDAP server or Active Directory, or a RADIUS server. It returns the
// groups the directory reports; the model's groups map them to roles.
package dirauth

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"net"
	"net/url"
	"strings"
	"time"

	"github.com/go-ldap/ldap/v3"

	"github.com/noahzmr/testudo/internal/model"
)

// ErrInvalid means the directory refused the user name or password.
var ErrInvalid = errors.New("invalid credentials")

// LDAP is a directory to authenticate against.
type LDAP struct {
	// URL is ldaps://host[:636] or ldap://host[:389]; plain ldap needs
	// StartTLS. Passwords never cross the network in the clear.
	URL      string
	StartTLS bool
	// CA is a PEM bundle the server's certificate must chain to; empty
	// uses the system's roots.
	CA []byte
	// BindDN and BindPassword are the service account that finds users.
	BindDN, BindPassword string
	// UserBase is where users are searched; UserFilter finds one by name,
	// with {user} for the (escaped) name the person typed.
	UserBase, UserFilter string
	// GroupAttribute on the user lists its groups (memberOf).
	GroupAttribute string
	// Nested asks Active Directory for every group the user is in,
	// through other groups too, below GroupBase.
	Nested    bool
	GroupBase string
	Timeout   time.Duration
	// Resolver looks up the server's name; nil is the system's.
	Resolver *net.Resolver
}

// FromModel is the client for a directory of the model.
func FromModel(d *model.LDAPDirectory) LDAP {
	return LDAP{URL: d.URL, StartTLS: d.StartTLS, CA: []byte(d.CA), BindDN: d.BindDN, BindPassword: d.BindPassword,
		UserBase: d.UserBase, UserFilter: d.UserFilter, GroupAttribute: d.GroupAttribute, Nested: d.NestedGroups, GroupBase: d.GroupBase}
}

func (c LDAP) tlsConfig() (*tls.Config, error) {
	u, err := url.Parse(c.URL)
	if err != nil {
		return nil, err
	}
	cfg := &tls.Config{MinVersion: tls.VersionTLS12, ServerName: u.Hostname()}
	if len(c.CA) > 0 {
		pool := x509.NewCertPool()
		if !pool.AppendCertsFromPEM(c.CA) {
			return nil, errors.New("ldap: the CA bundle holds no certificate")
		}
		cfg.RootCAs = pool
	}
	return cfg, nil
}

func (c LDAP) dial(ctx context.Context) (*ldap.Conn, error) {
	tc, err := c.tlsConfig()
	if err != nil {
		return nil, err
	}
	timeout := c.Timeout
	if timeout == 0 {
		timeout = 10 * time.Second
	}
	if !strings.HasPrefix(c.URL, "ldap://") && !strings.HasPrefix(c.URL, "ldaps://") {
		return nil, errors.New("ldap: the server's URL starts with ldaps:// or ldap://")
	}
	if c.UserFilter != "" && !strings.Contains(c.UserFilter, "{user}") {
		return nil, errors.New("ldap: the user filter has no {user}")
	}
	if strings.HasPrefix(c.URL, "ldap://") && !c.StartTLS {
		return nil, errors.New("ldap: plain ldap:// without StartTLS would send passwords in the clear")
	}
	conn, err := ldap.DialURL(c.URL, ldap.DialWithTLSConfig(tc), ldap.DialWithDialer(&net.Dialer{Timeout: timeout, Resolver: c.Resolver}))
	if err != nil {
		return nil, fmt.Errorf("ldap: %w", err)
	}
	conn.SetTimeout(timeout)
	if c.StartTLS {
		if err := conn.StartTLS(tc); err != nil {
			conn.Close()
			return nil, fmt.Errorf("ldap: starttls: %w", err)
		}
	}
	return conn, nil
}

// Authenticate proves user and password and returns the user's groups:
// each group's common name and its full DN, so a model group can name
// either.
func (c LDAP) Authenticate(ctx context.Context, user, password string) ([]string, error) {
	// An empty password is an anonymous bind, which most servers accept.
	if user == "" || password == "" {
		return nil, ErrInvalid
	}
	return c.lookup(ctx, user, func(conn *ldap.Conn, dn string) error {
		if err := conn.Bind(dn, password); err != nil {
			if ldap.IsErrorWithCode(err, ldap.LDAPResultInvalidCredentials) {
				return ErrInvalid
			}
			return fmt.Errorf("ldap: %w", err)
		}
		return nil
	})
}

// Groups returns the groups of a user the service account finds, without
// the user's password: for addresses another system authenticated (RADIUS
// accounting). An unknown user is ErrInvalid.
func (c LDAP) Groups(ctx context.Context, user string) ([]string, error) {
	if user == "" {
		return nil, ErrInvalid
	}
	return c.lookup(ctx, user, nil)
}

// CheckBind connects and binds as the service account: the test of the
// account's credential.
func (c LDAP) CheckBind(ctx context.Context) error {
	conn, err := c.dial(ctx)
	if err != nil {
		return err
	}
	defer conn.Close()
	if err := conn.Bind(c.BindDN, c.BindPassword); err != nil {
		return fmt.Errorf("ldap: the service account cannot bind: %w", err)
	}
	return nil
}

// lookup finds the user with the service account, runs prove on the
// user's DN when it is set, and collects the groups.
func (c LDAP) lookup(ctx context.Context, user string, prove func(*ldap.Conn, string) error) ([]string, error) {
	conn, err := c.dial(ctx)
	if err != nil {
		return nil, err
	}
	defer conn.Close()
	if err := conn.Bind(c.BindDN, c.BindPassword); err != nil {
		return nil, fmt.Errorf("ldap: the service account cannot bind: %w", err)
	}
	filter := c.UserFilter
	if filter == "" {
		filter = "(&(objectClass=user)(sAMAccountName={user}))"
	}
	filter = strings.ReplaceAll(filter, "{user}", ldap.EscapeFilter(user))
	attr := c.GroupAttribute
	if attr == "" {
		attr = "memberOf"
	}
	res, err := conn.Search(ldap.NewSearchRequest(c.UserBase, ldap.ScopeWholeSubtree, ldap.NeverDerefAliases, 2, 0, false,
		filter, []string{"dn", attr}, nil))
	if err != nil {
		return nil, fmt.Errorf("ldap: search: %w", err)
	}
	if len(res.Entries) != 1 {
		return nil, ErrInvalid // unknown, or not unique
	}
	entry := res.Entries[0]
	if prove != nil {
		if err := prove(conn, entry.DN); err != nil {
			return nil, err
		}
	}
	dns := entry.GetAttributeValues(attr)
	if c.Nested {
		// The user's bind may not see groups; the service account does.
		if err := conn.Bind(c.BindDN, c.BindPassword); err == nil {
			base := c.GroupBase
			if base == "" {
				base = c.UserBase
			}
			f := fmt.Sprintf("(member:1.2.840.113556.1.4.1941:=%s)", ldap.EscapeFilter(entry.DN))
			if gr, err := conn.Search(ldap.NewSearchRequest(base, ldap.ScopeWholeSubtree, ldap.NeverDerefAliases, 0, 0, false,
				f, []string{"dn"}, nil)); err == nil {
				for _, g := range gr.Entries {
					dns = append(dns, g.DN)
				}
			}
		}
	}
	return groupNames(dns), nil
}

// groupNames returns each group's common name and DN, once.
func groupNames(dns []string) []string {
	seen := map[string]bool{}
	var out []string
	add := func(v string) {
		if v != "" && !seen[v] {
			seen[v] = true
			out = append(out, v)
		}
	}
	for _, dn := range dns {
		if p, err := ldap.ParseDN(dn); err == nil && len(p.RDNs) > 0 && len(p.RDNs[0].Attributes) > 0 {
			add(p.RDNs[0].Attributes[0].Value)
		}
		add(dn)
	}
	return out
}
