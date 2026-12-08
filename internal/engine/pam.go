package engine

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/netip"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/dateo/testudo/internal/capture"
	"github.com/dateo/testudo/internal/events"
	"github.com/dateo/testudo/internal/integrations/guacamole"
	"github.com/dateo/testudo/internal/model"
	"github.com/dateo/testudo/internal/pam"
	"github.com/dateo/testudo/internal/sshca"
	"github.com/dateo/testudo/internal/storage"
)

// pamTickInterval is how often active grants are checked for expiry and
// sampled for observed flows.
const pamTickInterval = 10 * time.Second

// pamCapturer records a grant's traffic with the tcpdump manager (one rolling
// 64 MiB file per grant, no fixed duration - the grant's end stops it).
type pamCapturer struct{ m *capture.TCPDumpManager }

func (c pamCapturer) Start(name, iface, bpf string) (string, error) {
	job, err := c.m.Start(iface, name, bpf, 64, 0)
	if err != nil {
		return "", err
	}
	return job.ID, nil
}

func (c pamCapturer) Stop(id string) error { return c.m.Stop(id) }

// startPAM wires the privileged-access manager over the model (resources,
// policies, peers and grants), netops (conntrack kill) and tcpdump
// (per-grant capture), then runs its expiry loop. What the manager kept in
// its database before the model existed moves into the model first.
func (e *Engine) startPAM(ctx context.Context) {
	if e.store == nil || e.netops == nil || e.conf.store == nil {
		log.Printf("pam: disabled (needs storage, netops and the configuration model)")
		return
	}
	e.migratePAMCatalog(ctx)
	var capturer pam.Capturer
	if td := e.TCPDump(); td != nil && capture.TCPDumpAvailable() {
		capturer = pamCapturer{m: td}
	}
	store := e.accessStore()
	e.shareOpenRequests(ctx, store)
	e.pam = pam.New(store, accessCatalog{e}, modelGrants{e}, e.netops, capturer, pam.Options{
		Device:   "wg0",
		DeviceOf: e.tunnelDevice,
		Broker:   e.guacBroker(),
		OnEvent:  e.publishAccessEvent,
		Leads:    e.LeadsCluster,
	})
	e.wg.Add(1)
	go func() {
		defer e.wg.Done()
		e.pam.Run(ctx, pamTickInterval)
	}()
}

// PAM returns the privileged-access manager (nil when disabled).
func (e *Engine) PAM() *pam.Manager { return e.pam }

// guacBroker adapts the Guacamole REST broker to the PAM Broker surface. It
// reads the API credentials from settings on every call, so configuring
// Guacamole in the Settings tab takes effect without a restart; brokering is
// simply off while the credentials are blank.
type guacBroker struct{ e *Engine }

func (e *Engine) guacBroker() pam.Broker { return guacBroker{e} }

func (b guacBroker) broker() *guacamole.Broker {
	th := b.e.settings.Snapshot()
	if th.GuacamoleURL == "" || th.GuacamoleAPIUser == "" || th.GuacamoleAPIPassword == "" {
		return nil
	}
	return &guacamole.Broker{
		Client:         &guacamole.Client{BaseURL: th.GuacamoleURL, Username: th.GuacamoleAPIUser, Password: th.GuacamoleAPIPassword},
		RecordingPath:  th.GuacamoleRecordingPath,
		TypescriptPath: th.GuacamoleTypescriptPath,
	}
}

func (b guacBroker) Activate(ctx context.Context, g storage.PAMGrant, res storage.PAMResource) (string, error) {
	br := b.broker()
	if br == nil {
		return "", guacamole.ErrNotConfigured
	}
	host := res.CIDR
	if i := strings.IndexByte(host, '/'); i >= 0 {
		host = host[:i]
	}
	return br.Activate(ctx, guacamole.Request{
		GrantID: g.ID, User: g.User, Kind: res.Kind, Host: host, Port: res.PortLo,
		Login: res.Login, TemplateID: res.BrokerRef,
	})
}

func (b guacBroker) Deactivate(ctx context.Context, ref string) error {
	br := b.broker()
	if br == nil {
		return nil
	}
	return br.Deactivate(ctx, ref)
}

func (b guacBroker) LaunchURL(ref string) string {
	br := b.broker()
	if br == nil {
		return ""
	}
	return br.LaunchURL(ref)
}

// SSHCA returns the cluster's SSH certificate authority (issue #21): its
// keys are entries of the replicated secret store, made by the leader (on
// a single node by the node), from this member's keys of before in
// <storage>/sshca when it has them. nil with an error when unavailable,
// sshca.ErrNotYet while the leader's keys have not arrived; asked again on
// the next call.
func (e *Engine) SSHCA() (*sshca.CA, error) {
	e.sshcaMu.Lock()
	defer e.sshcaMu.Unlock()
	if e.sshca != nil {
		return e.sshca, nil
	}
	if e.conf.secrets.Dir == "" {
		return nil, errors.New("the secret store is unavailable")
	}
	ca, err := sshca.Open(sshca.Options{Secrets: e.conf.secrets, MayCreate: e.mayMakeSecrets,
		LegacyDir: filepath.Join(e.cfg.StorageDir, "sshca")})
	if err != nil {
		return nil, err
	}
	e.sshca = ca
	return ca, nil
}

// IssueSSHCert signs userPubKey for an active ssh grant of the requester:
// principal = the resource's login (or the user name), validity = the grant
// window, source-address = the grant's peer addresses. Audited.
func (e *Engine) IssueSSHCert(ctx context.Context, actor string, grantID, userPubKey string) (string, []string, error) {
	if e.pam == nil || e.store == nil {
		return "", nil, errors.New("privileged access unavailable")
	}
	g, err := e.store.GetPAMGrant(ctx, grantID)
	if err != nil {
		return "", nil, err
	}
	if g.User != actor {
		return "", nil, fmt.Errorf("grant %s belongs to %s", grantID, g.User)
	}
	if g.State != pam.StateActive {
		return "", nil, fmt.Errorf("grant is %s, not active", g.State)
	}
	// A grant that waits for another one (ADR 0045) signs nothing.
	if !e.pam.InForce(ctx, g) || g.EndsAt.IsZero() {
		return "", nil, errors.New("this grant waits while another of yours is in force: it signs once it comes into force")
	}
	res, err := e.store.GetPAMResource(ctx, g.ResourceID)
	if err != nil {
		return "", nil, err
	}
	if res.Kind != pam.KindSSH {
		return "", nil, fmt.Errorf("resource %s is %s, not ssh", res.Name, res.Kind)
	}
	ca, err := e.SSHCA()
	if err != nil {
		return "", nil, err
	}
	principal := firstNonEmpty(res.Login, g.User)
	cert, err := ca.Sign(sshca.Request{
		UserPublicKey: userPubKey, KeyID: g.ID + " " + g.User + " " + res.Name,
		Principals: []string{principal}, ValidAfter: g.StartsAt, ValidBefore: g.EndsAt, SourceAddrs: g.PeerIPs,
		// Which resource it was signed for (ADR 0036, DA6); sshd ignores it,
		// the target's logs show it with the key id.
		Extensions: map[string]string{UserCertResourceExt: res.Name},
	})
	e.auditOp(ctx, actor, "pam_ssh_cert", fmt.Sprintf(`{"grant":%q,"resource":%q,"principal":%q}`, g.ID, res.Name, principal), err)
	if err != nil {
		return "", nil, err
	}
	return cert, []string{principal}, nil
}

// publishAccessEvent surfaces access events in Alerts: the emergency and
// failure paths as WARN, the ordinary lifecycle as INFO.
func (e *Engine) publishAccessEvent(ev storage.AccessEvent) {
	sev := events.SevInfo
	switch ev.Action {
	case "break_glass", "denied", "activation_failed", "capture_failed":
		sev = events.SevWarn
	case "resource_upsert", "resource_delete", "policy_upsert", "policy_delete", "peer_bind":
		// Configuration changes are in the access log; no alert noise.
		return
	}
	msg := fmt.Sprintf("access: %s %s", ev.Actor, ev.Action)
	if ev.GrantID != "" {
		msg += " " + ev.GrantID
	}
	if ev.Detail != "" {
		msg += " - " + ev.Detail
	}
	e.bus.Publish(events.Event{
		Kind: events.KindAnomaly, Time: ev.TS, Source: "pam",
		Payload: events.AnomalyPayload{Severity: string(sev), Message: msg},
	})
}

// tunnelDevice is the device of the first enabled WireGuard tunnel of this
// node in the model, by name; "" when it has none.
func (e *Engine) tunnelDevice() string {
	if e.conf.store == nil {
		return ""
	}
	st := e.conf.store.Current()
	site, node := e.locate(st)
	var devs []string
	for _, o := range st.List(model.KindWGTunnel) {
		if !model.AppliesTo(o, site, node) {
			continue
		}
		if t := o.(*model.WGTunnel); t.Enabled {
			devs = append(devs, t.Device)
		}
	}
	sort.Strings(devs)
	if len(devs) == 0 {
		return ""
	}
	return devs[0]
}

// UserCertResourceExt names the user certificate's extension that carries
// the resource's name.
const UserCertResourceExt = "testudo-resource@testudo"

// sshHostPrincipals are the names and addresses an ssh resource is reached
// by: its DNS names, its virtual addresses and a target address.
func sshHostPrincipals(r *model.AccessResource) []string {
	var out []string
	for _, n := range r.Names {
		out = append(out, strings.ToLower(strings.TrimSuffix(n, ".")))
	}
	out = append(out, r.VirtualAddresses...)
	if ip, err := netip.ParsePrefix(r.Target); err == nil && ip.IsSingleIP() {
		out = append(out, ip.Addr().String())
	} else if a, err := netip.ParseAddr(r.Target); err == nil {
		out = append(out, a.String())
	}
	return out
}

// IssueSSHHostCert signs an ssh resource's host key with the host CA for
// its names and addresses, valid for a year (docs/decisions/
// 0036-access-by-name.md, DA6). Audited; the certificate holds no secret.
func (e *Engine) IssueSSHHostCert(ctx context.Context, actor, resourceID string) (string, []string, time.Time, error) {
	st := e.conf.store.Current()
	if st == nil {
		return "", nil, time.Time{}, errors.New("the configuration model is unavailable")
	}
	obj, ok := st.Get(model.KindAccessResource, resourceID)
	if !ok {
		return "", nil, time.Time{}, fmt.Errorf("no access resource %s", resourceID)
	}
	r := obj.(*model.AccessResource)
	if r.Type != "ssh" || r.HostKey == "" {
		return "", nil, time.Time{}, fmt.Errorf("resource %s is not an ssh resource with a host key", r.Name)
	}
	ca, err := e.SSHCA()
	if err != nil {
		return "", nil, time.Time{}, err
	}
	principals := sshHostPrincipals(r)
	cert, until, err := ca.SignHost(sshca.HostRequest{HostPublicKey: r.HostKey, KeyID: "testudo " + r.Name, Principals: principals})
	e.auditOp(ctx, actor, "pam_ssh_host_cert", fmt.Sprintf(`{"resource":%q,"principals":%q,"until":%q}`,
		r.Name, strings.Join(principals, ","), until.UTC().Format(time.RFC3339)), err)
	if err != nil {
		return "", nil, time.Time{}, err
	}
	// Kept so that the console warns before it ends (issue #13).
	if parsed, perr := sshca.Parse(cert); perr == nil {
		if rerr := e.recordHostCert(storage.SSHHostCert{Serial: fmt.Sprintf("%016x", parsed.Serial), ResourceID: r.ID, ResourceName: r.Name,
			Principals: principals, HostKeyFP: sshca.KeyFingerprint(r.HostKey), IssuedAt: time.Now().UTC(), ValidUntil: until.UTC(), IssuedBy: actor}); rerr != nil {
			log.Printf("access: record host certificate of %s: %v", r.Name, rerr)
		}
	}
	e.hostCertsChanged()
	return cert, principals, until, nil
}

// SSHKnownHosts is the known_hosts line that trusts the host CA for the
// names and addresses of the ssh resources with a host key; "" when none.
func (e *Engine) SSHKnownHosts() string {
	st := e.conf.store.Current()
	ca, err := e.SSHCA()
	if st == nil || err != nil {
		return ""
	}
	seen := map[string]bool{}
	var patterns []string
	for _, obj := range st.List(model.KindAccessResource) {
		r := obj.(*model.AccessResource)
		if r.Type != "ssh" || r.HostKey == "" {
			continue
		}
		for _, p := range sshHostPrincipals(r) {
			if !seen[p] {
				seen[p] = true
				patterns = append(patterns, p)
			}
		}
	}
	sort.Strings(patterns)
	return ca.KnownHostsLine(patterns)
}
