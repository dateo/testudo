package dirauth

import (
	"context"
	"crypto/hmac"
	"crypto/md5"
	"errors"
	"fmt"
	"net"
	"time"

	"layeh.com/radius"
	"layeh.com/radius/rfc2865"
)

// RADIUS is a RADIUS server (or several, tried in order) to authenticate
// against with PAP. Each request carries a Message-Authenticator, which
// servers patched against BlastRADIUS (CVE-2024-3596) require.
type RADIUS struct {
	Servers       []string // host:port, 1812 by default
	Secret        string
	NASIdentifier string
	// GroupAttribute names the reply attribute that carries groups:
	// Filter-Id (default) or Class.
	GroupAttribute string
	Timeout        time.Duration
	// Resolver looks up the servers' names; nil is the system's.
	Resolver *net.Resolver
}

const attrMessageAuthenticator = 80

// sign adds the Message-Authenticator (RFC 3579): an HMAC-MD5 of the
// packet, computed with the attribute's own value zeroed.
func sign(p *radius.Packet, secret []byte) error {
	p.Set(attrMessageAuthenticator, make([]byte, 16))
	b, err := p.Encode()
	if err != nil {
		return err
	}
	mac := hmac.New(md5.New, secret)
	mac.Write(b)
	p.Set(attrMessageAuthenticator, mac.Sum(nil))
	return nil
}

// Authenticate proves user and password and returns the groups the
// server's answer names.
func (c RADIUS) Authenticate(ctx context.Context, user, password string) ([]string, error) {
	if user == "" || password == "" {
		return nil, ErrInvalid
	}
	if len(c.Servers) == 0 {
		return nil, errors.New("radius: no server")
	}
	timeout := c.Timeout
	if timeout == 0 {
		timeout = 5 * time.Second
	}
	var lastErr error
	for _, server := range c.Servers {
		p := radius.New(radius.CodeAccessRequest, []byte(c.Secret))
		_ = rfc2865.UserName_SetString(p, user)
		if err := rfc2865.UserPassword_SetString(p, password); err != nil {
			return nil, err
		}
		if c.NASIdentifier != "" {
			_ = rfc2865.NASIdentifier_SetString(p, c.NASIdentifier)
		}
		_ = rfc2865.ServiceType_Set(p, rfc2865.ServiceType_Value_AdministrativeUser)
		if err := sign(p, []byte(c.Secret)); err != nil {
			return nil, err
		}
		cctx, cancel := context.WithTimeout(ctx, timeout)
		addr, err := resolveHostPort(cctx, c.Resolver, server)
		if err != nil {
			cancel()
			lastErr = fmt.Errorf("radius %s: %w", server, err)
			continue
		}
		resp, err := radius.Exchange(cctx, p, addr)
		cancel()
		if err != nil {
			lastErr = fmt.Errorf("radius %s: %w", server, err)
			continue // the next server
		}
		switch resp.Code {
		case radius.CodeAccessAccept:
			return c.groups(resp), nil
		case radius.CodeAccessReject:
			return nil, ErrInvalid
		case radius.CodeAccessChallenge:
			return nil, errors.New("radius: the server asks for a challenge, which the console does not answer")
		default:
			lastErr = fmt.Errorf("radius %s: unexpected answer %v", server, resp.Code)
		}
	}
	return nil, lastErr
}

func (c RADIUS) groups(p *radius.Packet) []string {
	var out []string
	if c.GroupAttribute == "Class" {
		vals, _ := rfc2865.Class_Gets(p)
		for _, v := range vals {
			out = append(out, string(v))
		}
		return out
	}
	out, _ = rfc2865.FilterID_GetStrings(p)
	return out
}
