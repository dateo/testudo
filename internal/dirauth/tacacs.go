package dirauth

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"net"
	"strings"
	"time"

	"github.com/nwaples/tacplus"
)

// TACACS is a TACACS+ server (or several, tried in order) to authenticate
// against with PAP. The groups come from an authorization request for the
// console's service: each argument named GroupAttribute is one group.
//
// TACACS+ hides its packets with an MD5-based obfuscation, not real
// encryption (RFC 8907 §10.5): it belongs on a management network, unless
// it runs over TLS (RFC 9887, TLS set).
type TACACS struct {
	Servers []string // host:port, 49 by default (300 over TLS)
	Secret  string
	// TLS, when set, speaks TACACS+ over TLS 1.3: the server's certificate
	// is checked (ServerName is set per server from its host), a client
	// certificate is offered if the config has one, and Secret is not
	// used.
	TLS *tls.Config
	// Service is the authorization service the console asks for; empty
	// is "testudo".
	Service string
	// GroupAttribute names the attribute value pairs that carry groups;
	// empty is "group".
	GroupAttribute string
	Timeout        time.Duration
	// Resolver looks up the servers' names; nil is the system's.
	Resolver *net.Resolver
}

// Authenticate proves user and password and returns the user's groups.
func (c TACACS) Authenticate(ctx context.Context, user, password string) ([]string, error) {
	if user == "" || password == "" {
		return nil, ErrInvalid
	}
	if len(c.Servers) == 0 {
		return nil, errors.New("tacacs: no server")
	}
	timeout := c.Timeout
	if timeout == 0 {
		timeout = 5 * time.Second
	}
	service := c.Service
	if service == "" {
		service = "testudo"
	}
	var lastErr error
	for _, server := range c.Servers {
		cl := &tacplus.Client{Addr: server, ConnConfig: tacplus.ConnConfig{Secret: []byte(c.Secret),
			ReadTimeout: timeout, WriteTimeout: timeout, Log: func(...interface{}) {}}}
		if c.TLS != nil {
			cfg := c.TLS.Clone()
			cfg.MinVersion = tls.VersionTLS13
			if cfg.ServerName == "" {
				cfg.ServerName, _, _ = net.SplitHostPort(server)
			}
			cl.ConnConfig.Secret = nil
			cl.DialContext = func(ctx context.Context, network, addr string) (net.Conn, error) {
				d := tls.Dialer{NetDialer: &net.Dialer{Resolver: c.Resolver}, Config: cfg}
				conn, err := d.DialContext(ctx, network, addr)
				if err != nil {
					return nil, err
				}
				return newClearConn(conn), nil
			}
		}
		if c.TLS == nil && c.Resolver != nil {
			cl.DialContext = (&net.Dialer{Resolver: c.Resolver}).DialContext
		}
		cctx, cancel := context.WithTimeout(ctx, timeout)
		groups, err := c.ask(cctx, cl, service, user, password)
		cancel()
		cl.Close()
		if err == nil || errors.Is(err, ErrInvalid) {
			return groups, err
		}
		lastErr = fmt.Errorf("tacacs %s: %w", server, err)
	}
	return nil, lastErr
}

func (c TACACS) ask(ctx context.Context, cl *tacplus.Client, service, user, password string) ([]string, error) {
	rep, sess, err := cl.SendAuthenStart(ctx, &tacplus.AuthenStart{Action: tacplus.AuthenActionLogin, PrivLvl: 1,
		AuthenType: tacplus.AuthenTypePAP, AuthenService: tacplus.AuthenServiceLogin, User: user, Port: "web", Data: []byte(password)})
	if err != nil {
		return nil, err
	}
	if sess != nil {
		sess.Close()
	}
	switch rep.Status {
	case tacplus.AuthenStatusPass:
	case tacplus.AuthenStatusFail:
		return nil, ErrInvalid
	default:
		return nil, fmt.Errorf("unexpected answer %d %s", rep.Status, rep.ServerMsg)
	}
	resp, err := cl.SendAuthorRequest(ctx, &tacplus.AuthorRequest{AuthenMethod: tacplus.AuthenMethodTACACSPlus, PrivLvl: 1,
		AuthenType: tacplus.AuthenTypePAP, AuthenService: tacplus.AuthenServiceLogin, User: user, Port: "web",
		Arg: []string{"service=" + service}})
	if err != nil {
		return nil, err
	}
	if resp.Status != tacplus.AuthorStatusPassAdd && resp.Status != tacplus.AuthorStatusPassRepl {
		return nil, nil // proven, but nothing granted: no groups
	}
	attr := c.GroupAttribute
	if attr == "" {
		attr = "group"
	}
	var out []string
	for _, a := range resp.Arg {
		// name=value is mandatory, name*value optional (RFC 8907 §6.1).
		for _, sep := range []string{"=", "*"} {
			if v, ok := strings.CutPrefix(a, attr+sep); ok && v != "" {
				out = append(out, v)
			}
		}
	}
	return out, nil
}
