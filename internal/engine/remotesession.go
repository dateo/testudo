package engine

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/pem"
	"errors"
	"fmt"
	"net"
	"strconv"
	"strings"
	"time"

	"golang.org/x/crypto/ssh"

	"github.com/dateo/testudo/internal/guacproto"
	"github.com/dateo/testudo/internal/guacsession"
	"github.com/dateo/testudo/internal/guacstage"
	"github.com/dateo/testudo/internal/model"
	"github.com/dateo/testudo/internal/pam"
	"github.com/dateo/testudo/internal/sshca"
)

// Console sessions through the managed remote gateway
// (docs/decisions/0046-managed-guacd.md): the console's tunnel asks for one
// with the grant, this checks the grant is the caller's and in force,
// counts it against the caps, and says how to connect guacd to the target;
// for SSH with a key and certificate made for this session alone.

// ErrSessionRefused is the error of a session the grant does not allow.
var ErrSessionRefused = errors.New("session refused")

// RemoteSession is one console session, planned and counted.
type RemoteSession struct {
	*guacsession.Session
	Guacd    string           // guacd's address, loopback
	Config   guacproto.Config // without the screen's size
	Target   string           // host:port, for the log
	Ends     time.Time        // the grant's end
	Idle     time.Duration    // closed after this long without input
	Recorded string           // the recording's file name, "" for none
}

// OpenRemoteSession opens a console session of the user's grant; close is
// how the session is ended from outside (the grant ended, a cap).
func (e *Engine) OpenRemoteSession(ctx context.Context, user, grantID string, close func(reason string)) (*RemoteSession, error) {
	rs, err := e.planRemoteSession(ctx, user, grantID, close)
	if err != nil && e.pam != nil {
		e.pam.RecordSession(ctx, user, pam.ActionSessionRefused, grantID, err.Error())
	}
	return rs, err
}

func (e *Engine) planRemoteSession(ctx context.Context, user, grantID string, close func(reason string)) (*RemoteSession, error) {
	if e.pam == nil || e.store == nil {
		return nil, errors.New("privileged access unavailable")
	}
	g, err := e.store.GetPAMGrant(ctx, grantID)
	if err != nil {
		return nil, fmt.Errorf("%w: no grant %s", pam.ErrNotFound, grantID)
	}
	switch {
	case g.User != user:
		return nil, fmt.Errorf("%w: grant %s is not yours", pam.ErrForbidden, grantID)
	case g.State != pam.StateActive:
		return nil, fmt.Errorf("%w: the grant is %s", pam.ErrState, g.State)
	case g.EndsAt.IsZero() || !e.pam.InForce(ctx, g):
		return nil, fmt.Errorf("%w: the grant waits while another of yours is in force", pam.ErrState)
	case !time.Now().Before(g.EndsAt):
		return nil, fmt.Errorf("%w: the grant has ended", pam.ErrState)
	}
	res, ok := e.pam.Resource(g.ResourceID)
	if !ok {
		return nil, fmt.Errorf("%w: the grant's resource is gone", pam.ErrNotFound)
	}
	if res.Kind != pam.KindSSH && res.Kind != pam.KindRDP {
		return nil, fmt.Errorf("%w: %s is a %s resource; sessions are SSH and RDP", ErrSessionRefused, res.Name, res.Kind)
	}
	gw := e.RemoteGateway(res.Gateway)
	switch {
	case gw == nil:
		return nil, fmt.Errorf("%w: no remote gateway serves %s", ErrSessionRefused, res.Name)
	case !gw.Managed():
		return nil, fmt.Errorf("%w: %s opens in the Guacamole of the gateway %s", ErrSessionRefused, res.Name, gw.Name)
	}
	host, port := sessionTarget(e.sessionHost(res.ID, res.CIDR), res.PortLo, res.Kind)
	if host == "" {
		return nil, fmt.Errorf("%w: %s has no single address to connect to", ErrSessionRefused, res.Name)
	}
	total, perUser := gw.SessionLimits()
	lim := guacsession.Limits{Total: total, PerUser: perUser, PerGrant: e.policyOf(g.PolicyID).SessionsPerGrant()}
	s, err := e.sessions.Open(g.ID, user, res.Name, lim, close)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrSessionRefused, err)
	}
	rs := &RemoteSession{Session: s, Guacd: gw.GuacdAddr(), Target: net.JoinHostPort(host, strconv.Itoa(port)), Ends: g.EndsAt, Idle: gw.Idle(),
		Config: guacproto.Config{Protocol: res.Kind, Params: map[string]string{
			"hostname": host, "port": strconv.Itoa(port), "username": firstNonEmpty(res.Login, g.User),
			"disable-copy": "false", "disable-paste": "false",
		}}}
	if gw.Recording {
		rs.Recorded = g.ID + "-" + s.ID
		rs.Config.Params["recording-path"] = guacstage.Recordings
		rs.Config.Params["recording-name"] = rs.Recorded
		if gw.Typescript && res.Kind == pam.KindSSH {
			rs.Config.Params["typescript-path"] = guacstage.Recordings
			rs.Config.Params["typescript-name"] = rs.Recorded + ".typescript"
		}
	}
	switch res.Kind {
	case pam.KindSSH:
		key, cert, err := e.sessionKey(ctx, user, g.ID, res.Name, rs.Config.Params["username"], g.EndsAt)
		if err != nil {
			e.sessions.Done(s)
			return nil, err
		}
		rs.Config.Params["private-key"], rs.Config.Params["public-key"] = key, cert
	case pam.KindRDP:
		// No password: guacd asks the person with "required" and they type
		// it in the session; Testudo keeps none (docs/pam.md: never vault
		// target passwords). Targets mostly have their own certificate: the grant is
		// what lets the connection through.
		rs.Config.Params["security"] = "any"
		rs.Config.Params["ignore-cert"] = "true"
		rs.Config.Params["resize-method"] = "display-update"
	}
	return rs, nil
}

// CloseRemoteSession ends a session's bookkeeping and logs its close.
func (e *Engine) CloseRemoteSession(ctx context.Context, rs *RemoteSession, reason string) {
	e.sessions.Done(rs.Session)
	if e.pam != nil {
		e.pam.RecordSession(ctx, rs.User, pam.ActionSessionClose, rs.Grant,
			fmt.Sprintf("session %s to %s (%s) closed after %s: %s", rs.ID, rs.Resource, rs.Target, time.Since(rs.Started).Round(time.Second), reason))
	}
}

// RecordSessionOpen logs a session that guacd connected.
func (e *Engine) RecordSessionOpen(ctx context.Context, rs *RemoteSession) {
	if e.pam == nil {
		return
	}
	detail := fmt.Sprintf("session %s to %s (%s) through guacd", rs.ID, rs.Resource, rs.Target)
	if rs.Recorded != "" {
		detail += ", recorded as " + rs.Recorded
	}
	e.pam.RecordSession(ctx, rs.User, pam.ActionSessionOpen, rs.Grant, detail)
}

// GrantInForce says whether a grant still lets its sessions run: active,
// in force and not past its end. The tunnel asks every few seconds, so a
// grant revoked on another member closes the sessions here too.
func (e *Engine) GrantInForce(ctx context.Context, grantID string) bool {
	if e.pam == nil || e.store == nil {
		return false
	}
	g, err := e.store.GetPAMGrant(ctx, grantID)
	return err == nil && g.State == pam.StateActive && !g.EndsAt.IsZero() && time.Now().Before(g.EndsAt) && e.pam.InForce(ctx, g)
}

// policyOf is an access policy of the model, nil when it is gone.
func (e *Engine) policyOf(id string) *model.AccessPolicy {
	if id == "" || e.conf.store == nil {
		return nil
	}
	if o, ok := e.conf.store.Current().Get(model.KindAccessPolicy, id); ok {
		return o.(*model.AccessPolicy)
	}
	return nil
}

// sessionKey has the SSH CA certify a key made for one session, audited.
func (e *Engine) sessionKey(ctx context.Context, user, grantID, resource, login string, ends time.Time) (key, cert string, err error) {
	ca, err := e.SSHCA()
	if err != nil {
		return "", "", err
	}
	key, cert, err = SessionCredentials(ca, user, grantID, resource, login, ends)
	e.auditOp(ctx, user, "pam_ssh_cert", fmt.Sprintf(`{"grant":%q,"resource":%q,"principal":%q,"for":"gateway session"}`, grantID, resource, login), err)
	return key, cert, err
}

// SessionCredentials makes a key pair for one session and has the CA
// certify it for the login until the grant ends: the private key in
// OpenSSH form and the certificate, as guacd takes them (private-key,
// public-key). Without a source-address: guacd connects from this node,
// not from the person's peers. The private key goes to guacd over
// loopback and is kept nowhere.
func SessionCredentials(ca *sshca.CA, user, grantID, resource, login string, ends time.Time) (key, cert string, err error) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return "", "", err
	}
	sp, err := ssh.NewPublicKey(pub)
	if err != nil {
		return "", "", err
	}
	cert, err = ca.Sign(sshca.Request{
		UserPublicKey: string(ssh.MarshalAuthorizedKey(sp)), KeyID: grantID + " " + user + " " + resource + " gateway",
		Principals: []string{login}, ValidAfter: time.Now().Add(-time.Minute), ValidBefore: ends,
		Extensions: map[string]string{UserCertResourceExt: resource},
	})
	if err != nil {
		return "", "", err
	}
	block, err := ssh.MarshalPrivateKey(priv, "")
	if err != nil {
		return "", "", err
	}
	return string(pem.EncodeToMemory(block)), cert, nil
}

// sessionHost is where guacd connects to: the resource's own address, or
// its target host's first address or DNS name. Not its virtual address:
// that is translated only for the peers' packets, and guacd runs here.
func (e *Engine) sessionHost(resID, cidr string) string {
	if e.conf.store == nil {
		return cidr
	}
	st := e.conf.store.Current()
	o, ok := st.Get(model.KindAccessResource, resID)
	if !ok {
		return cidr
	}
	r := o.(*model.AccessResource)
	if r.Target != "" {
		return r.Target
	}
	if h, ok := st.Get(model.KindHost, r.TargetHost.ID); ok {
		host := h.(*model.Host)
		for _, a := range host.Addresses {
			if ip := net.ParseIP(strings.TrimSuffix(strings.TrimSuffix(a, "/32"), "/128")); ip != nil {
				return ip.String()
			}
		}
		if len(host.FQDNs) > 0 {
			return host.FQDNs[0]
		}
	}
	return cidr
}

// sessionTarget is the one host of a resource's address and its port: the
// resource's first port, else the protocol's.
func sessionTarget(cidr string, port uint16, kind string) (string, int) {
	host := cidr
	if h, bits, ok := strings.Cut(cidr, "/"); ok {
		if (strings.Contains(h, ":") && bits != "128") || (!strings.Contains(h, ":") && bits != "32") {
			return "", 0
		}
		host = h
	}
	if port == 0 {
		if kind == pam.KindRDP {
			return host, 3389
		}
		return host, 22
	}
	return host, int(port)
}
