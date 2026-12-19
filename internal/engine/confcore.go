package engine

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/dateo/testudo/internal/aliasfeed"
	"github.com/dateo/testudo/internal/confapply"
	"github.com/dateo/testudo/internal/config"
	"github.com/dateo/testudo/internal/confstore"
	"github.com/dateo/testudo/internal/ddns"
	"github.com/dateo/testudo/internal/dnstap"
	"github.com/dateo/testudo/internal/frrender"
	"github.com/dateo/testudo/internal/frrstage"
	"github.com/dateo/testudo/internal/fwrender"
	"github.com/dateo/testudo/internal/guacstage"
	"github.com/dateo/testudo/internal/gwmon"
	"github.com/dateo/testudo/internal/harender"
	"github.com/dateo/testudo/internal/hastage"
	"github.com/dateo/testudo/internal/identity"
	"github.com/dateo/testudo/internal/ifstage"
	"github.com/dateo/testudo/internal/intel"
	"github.com/dateo/testudo/internal/ipsecstage"
	"github.com/dateo/testudo/internal/ipsstage"
	"github.com/dateo/testudo/internal/lanid"
	"github.com/dateo/testudo/internal/lbhealth"
	"github.com/dateo/testudo/internal/lbstage"
	"github.com/dateo/testudo/internal/model"
	"github.com/dateo/testudo/internal/namewatch"
	"github.com/dateo/testudo/internal/netops"
	"github.com/dateo/testudo/internal/pathmon"
	"github.com/dateo/testudo/internal/pki"
	"github.com/dateo/testudo/internal/secrets"
	"github.com/dateo/testudo/internal/spirestage"
	"github.com/dateo/testudo/internal/storage"
	"github.com/dateo/testudo/internal/svcstage"
	"github.com/dateo/testudo/internal/wgstage"
	"github.com/dateo/testudo/internal/wifistage"
	"github.com/dateo/testudo/internal/xdpstage"

	"golang.zx2c4.com/wireguard/wgctrl/wgtypes"
)

// confCore is the configuration model's runtime: the versioned store and the
// transactional apply engine. The packet filter is driven by the model
// through internal/fwbridge; routing, VPN and proxy stages are added as those
// subsystems move onto the model.
type confCore struct {
	store *confstore.Store
	// hostNames holds what the DNS names of hosts resolve to.
	hostNames hostNames
	// svcNames indexes the model's services for naming flows.
	svcNames svcIndex
	apply    *confapply.Engine
	err      error
	notify   atomic.Pointer[func(confapply.Notice)]
	// feed holds the content of URL-table and GeoIP aliases.
	feed *aliasfeed.Feed
	// ddns keeps the dynamic DNS names pointed at this site's address.
	ddns *ddns.Runner
	// names keeps the DNS names of fqdn aliases and WireGuard endpoints
	// resolved.
	dnsNames *namewatch.Watcher
	// wg is the WireGuard stage; secrets holds its keys on this node.
	wg *wgstage.Stage
	// ifaces configures the node's devices: addresses, DHCP clients, MTU,
	// link state.
	ifaces *ifstage.Stage
	// wifi runs the node's Wi-Fi access points (hostapd per radio).
	wifi *wifistage.Stage
	// guacd for the managed remote gateway (ADR 0046).
	guacd *guacstage.Stage
	// spire runs the SPIRE agent, and on the leader its server, while
	// SPIFFE is enabled (ADR 0052).
	spire *spirestage.Stage
	// ipsec runs charon and loads the IPsec tunnels into it.
	ipsec   *ipsecstage.Stage
	ips     *ipsstage.Stage
	xdp     *xdpstage.Stage
	secrets secrets.Store
	// creds notes when this node last used each credential and which
	// expiry it warned about.
	creds credBook
	// routing is the routing stage; gateways watches the gateways whose
	// health decides which routes it renders.
	routing  *frrstage.Stage
	gateways *gwmon.Monitor
	// routingState caches what the routing daemon reports, so that showing
	// it does not run a command per request.
	routingMu    sync.Mutex
	routingState map[string]any
	routingAt    time.Time
	// ha keeps an HA pair's addresses and connection state with whichever
	// member is alive.
	ha *hastage.Stage
	// services runs DHCP, router advertisements, DNS and NTP; names keeps
	// the names of DHCP clients in the resolver.
	services *svcstage.Stage
	names    *svcstage.Names
	// proxy is the load-balancer stage; forwardAuth answers the proxy's
	// questions about logins on a loopback listener of its own.
	proxy       *lbstage.Stage
	backends    *lbhealth.Monitor
	forwardAuth atomic.Pointer[http.Handler]
	proxyMu     sync.Mutex
	proxyState  map[string]any
	proxyAt     time.Time
	// started is set once the model has been applied after the start.
	started atomic.Bool
}

// Loopback addresses the proxy and this program talk on.
const (
	proxyAPIAddr    = "127.0.0.1:18089"
	forwardAuthAddr = "127.0.0.1:18090"
	// haRunDir holds the HA daemons' pid files and conntrackd's control
	// socket, whose path may not exceed 107 characters.
	haRunDir = "/run/testudo-ha"
	// svcRunDir holds the services' configuration, which daemons that drop
	// privileges read again on a reload, their pid files and sockets.
	svcRunDir = "/run/testudo-svc"
	// dnstapSocket is where Unbound writes its answers (internal/dnstap).
	dnstapSocket = svcRunDir + "/dnstap.sock"
	// ifRunDir is where the DHCP clients of interfaces are supervised
	// from; their own pid and lease files are where the client keeps them.
	ifRunDir = "/run/testudo-if"
	// ipsecRunDir holds charon's control socket; under systemd it is the
	// runtime directory of testudo-ipsec.service.
	ipsecRunDir = "/run/testudo-ipsec"
	// wifiRunDir holds hostapd's control sockets.
	wifiRunDir = "/run/testudo-wifi"
	// guacdRunDir is where guacd is supervised from where it runs as a
	// child (no systemd).
	guacdRunDir = "/run/testudo-guacd"
	// spireRunDir is where SPIRE's daemons are supervised from where they
	// run as children (no systemd).
	spireRunDir = "/run/testudo-spire"
)

// ConfigDir is where the configuration log and the pending-apply marker live.
func ConfigDir(cfg config.Config) string { return filepath.Join(cfg.StorageDir, "config") }

func (e *Engine) openConfig() {
	c := &e.conf
	dir := ConfigDir(e.cfg)
	if c.store, c.err = confstore.OpenWait(dir, 5*time.Second); c.err != nil {
		log.Printf("config: model store unavailable: %v", c.err)
		return
	}
	// The packet filter is the first subsystem the model drives: through
	// the nftables stage where nft can be run with privileges, through the
	// bridge into the netlink path otherwise.
	c.feed = aliasfeed.New(filepath.Join(dir, "alias-cache.json"))
	c.feed.GeoDBDir = func() string { return e.settings.Snapshot().MaxMindDBDir }
	c.backends = &lbhealth.Monitor{}
	e.lan.m = lanid.New(filepath.Join(dir, "lanid.json"))
	e.openIntel(filepath.Join(e.cfg.StorageDir, "intel"))
	// GeoIP aliases come from the intelligence sources once a country
	// source has records; until then from the MaxMind directory.
	c.feed.Skip = func(a *model.Alias) bool { return a.Type == "geoip" && e.IntelIndex().HasKind(intel.KindGeo) }
	e.fwNft.Locate, e.fwNft.Elements, e.fwNft.BackendDown = e.locate, e.runtimeElements, c.backends.Down
	e.fwNft.Present = func(dev string) bool { _, err := net.InterfaceByName(dev); return err == nil }
	var stage confapply.Stage = e.fwNft
	// WireGuard devices come first: the packet filter names them and the
	// routing daemon routes through them.
	c.secrets = secrets.Store{Dir: filepath.Join(e.cfg.StorageDir, "secrets")}
	// On a cluster member a secret has to reach the other members too. The
	// hook is installed now because the stages below copy the store.
	local := c.secrets
	c.secrets.Replicate = func(name string, value []byte, remove bool) error {
		if mgr := e.cluster.mgr; mgr != nil && mgr.Node() != nil {
			return mgr.PutSecret(name, value, remove)
		}
		if remove {
			return local.Delete(name)
		}
		return local.Put(name, value)
	}
	// The devices come first: everything after them uses their addresses.
	c.ifaces = &ifstage.Stage{Locate: e.locate, Dir: filepath.Join(e.cfg.StorageDir, "interfaces"), RunDir: ifRunDir}
	if e.netops != nil {
		c.ifaces.Runner = e.netops
	}
	// Wi-Fi follows the devices (its interface has its address by then)
	// and comes before the services that serve its network.
	c.wifi = &wifistage.Stage{Locate: e.locate, Dir: filepath.Join(e.cfg.StorageDir, "wifi"), RunDir: wifiRunDir, Secret: e.credentialValue, FTKey: e.wifiFTKey}
	if e.netops != nil {
		c.wifi.Runner = e.netops
	}
	c.ipsec = &ipsecstage.Stage{Locate: e.locate, Dir: filepath.Join(e.cfg.StorageDir, "ipsec"), RunDir: ipsecRunDir}
	if e.netops != nil {
		c.ipsec.Runner = e.netops
	}
	e.openIPS()
	c.xdp = &xdpstage.Stage{Locate: e.locate, Elements: e.runtimeElements, State: c.store.Current, Lists: e.xdpLists}
	if e.netops != nil {
		c.xdp.Runner = e.netops
	}
	c.dnsNames = e.newNameWatcher()
	c.wg = &wgstage.Stage{Locate: e.locate, Secrets: c.secrets, Endpoint: e.endpointResolved}
	if e.netops != nil {
		c.wg.Runner = e.netops
	}
	// Routing follows the packet filter: marks are set there and used here.
	c.gateways = &gwmon.Monitor{}
	e.fabric.paths = &pathmon.Monitor{}
	c.routing = &frrstage.Stage{Locate: e.locate, Down: c.gateways.Down, StateDir: dir, Paths: e.fabric.paths}
	if e.netops != nil {
		c.routing.Runner = e.netops
	}
	// An HA pair follows the packet filter, which lets VRRP and the state
	// sync in, and the routing it takes over with the addresses.
	c.ha = &hastage.Stage{Locate: e.locate, Dir: filepath.Join(e.cfg.StorageDir, "ha"), RunDir: haRunDir}
	if exe, err := os.Executable(); err == nil {
		// keepalived asks this binary, with this storage, whether the node
		// may hold the virtual addresses.
		if abs, err := filepath.Abs(e.cfg.StorageDir); err == nil {
			c.ha.Fence = []string{exe, "ha", "fence", "--storage", abs}
		}
	}
	if e.netops != nil {
		c.ha.Runner = e.netops
	}
	// The services come after the pair: they bind its virtual addresses.
	c.services = &svcstage.Stage{Locate: e.locate, Dir: filepath.Join(e.cfg.StorageDir, "services"), RunDir: svcRunDir, DNSTap: dnstapSocket,
		HooksDir: keaHooksDir(), Blocked: e.blockedDomains, System: systemServers}
	c.names = &svcstage.Names{RunDir: svcRunDir}
	if e.netops != nil {
		c.services.Runner = e.netops
	}
	// Network access follows the pair (it answers on the shared address)
	// and the services.
	e.nac.stage = e.newNACStage()
	// guacd reaches the targets of brokered sessions over the routes and
	// tunnels above; nothing depends on it.
	c.guacd = &guacstage.Stage{Locate: e.locate, Dir: guacstage.ConfDir, RunDir: guacdRunDir}
	if e.netops != nil {
		c.guacd.Runner = e.netops
	}
	// SPIRE comes after the network is up and before the daemons that
	// will take their identities from it.
	c.spire = &spirestage.Stage{Locate: e.locate, Leads: e.LeadsCluster, RunDir: spireRunDir}
	if e.netops != nil {
		c.spire.Runner = e.netops
	}
	// The proxy comes last: its backends are reached over the routes and
	// tunnels the earlier stages set up.
	c.proxy = &lbstage.Stage{Locate: e.locate, Dir: filepath.Join(e.cfg.StorageDir, "proxy"), SecretsDir: c.secrets.Dir,
		APIAddr: proxyAPIAddr, AuthURL: "http://" + forwardAuthAddr + "/", Role: e.pairRole, Credential: e.proxyCredential,
		AuthorityPEM: e.authorityPEM}
	if e.netops != nil {
		c.proxy.Runner = e.netops
	}
	// The stages that render secrets get them from their credentials.
	fill := func(st *confstore.State) *confstore.State { return st.WithSecrets(e.credentialBytes) }
	c.apply, c.err = confapply.New(c.store, confapply.Options{Dir: dir, Notify: e.configNotice}, withSecrets(c.ifaces, fill), withSecrets(c.wifi, fill), c.wg, c.xdp, c.ips, stage,
		withSecrets(c.ipsec, fill), withSecrets(c.routing, fill), withSecrets(c.ha, fill), withSecrets(c.services, fill), e.nac.stage, c.spire, c.guacd, c.proxy)
	if c.err != nil {
		log.Printf("config: apply engine unavailable: %v", c.err)
		c.store.Close()
		c.store = nil
	}
}

// configNotice records every apply outcome in the audit log next to the
// kernel mutations, and forwards it to the web layer's event stream.
func (e *Engine) configNotice(n confapply.Notice) {
	result := "ok"
	if n.Err != nil {
		result = n.Err.Error()
	}
	if (n.Event == "applied" || n.Event == "confirmed") && n.Err == nil {
		// A start that failed is over once a change applies.
		e.conf.started.Store(true)
	}
	if n.Event == "confirmed" && n.Err == nil {
		go e.forgetDeletedUsers()
		// Sessions whose role a confirmed change alters re-authenticate
		// now, not before: a rollback never has to undo them (R4).
		go e.nacReevaluate(context.Background(), "system", "a confirmed change of network access")
	}
	detail := map[string]any{"record": n.Index, "reason": n.Reason}
	// Say what changed. The values before and after are in the history
	// record the row names (GET /api/v1/history), with secrets masked.
	if n.Event == "applied" && e.conf.store != nil {
		if recs, err := e.conf.store.History(n.Index+1, 1); err == nil && len(recs) == 1 && recs[0].Index == n.Index {
			var changes []string
			for i, c := range recs[0].Changes {
				if i == 20 {
					changes = append(changes, fmt.Sprintf("and %d more", len(recs[0].Changes)-i))
					break
				}
				changes = append(changes, fmt.Sprintf("%s %s %s", c.Type, c.Kind, c.Name))
			}
			detail["changes"] = changes
		}
	}
	args, _ := json.Marshal(detail)
	// The engine lock is held by the caller; write the audit row off it.
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := e.store.InsertAudit(ctx, storage.AuditEntry{TS: time.Now(), Op: "config_" + n.Event,
			Args: string(args), Actor: n.Actor, Result: result}); err != nil {
			log.Printf("config: audit: %v", err)
		}
	}()
	if fn := e.conf.notify.Load(); fn != nil {
		(*fn)(n)
	}
}

// ConfigStore returns the configuration store, or nil with ConfigError set.
func (e *Engine) ConfigStore() *confstore.Store { return e.conf.store }

// ConfigApply returns the apply engine, or nil with ConfigError set.
func (e *Engine) ConfigApply() *confapply.Engine { return e.conf.apply }

// ConfigError says why the configuration model is unavailable.
func (e *Engine) ConfigError() error { return e.conf.err }

// SetConfigNotify registers the receiver of apply outcomes (the event stream).
func (e *Engine) SetConfigNotify(fn func(confapply.Notice)) { e.conf.notify.Store(&fn) }

// startConfig settles a change left unconfirmed by a previous run and brings
// the registered stages in line with the model.
func (e *Engine) startConfig(ctx context.Context) {
	if e.conf.apply == nil {
		return
	}
	if err := e.conf.apply.Start(ctx); err != nil {
		log.Printf("config: start: %v", err)
	} else {
		e.conf.started.Store(true)
	}
	e.seedRoles(ctx)
	e.prepareLocalUsers(ctx)
	e.migrateFirewallFile(ctx)
	e.migrateSettings(ctx)
	e.seedDefaults(ctx)
	e.syncSettings(ctx)
	e.startLogExport(ctx)
	e.startLANIdentity(ctx)
	e.startNAC(ctx)
	e.startIntel(ctx)
	e.startIPS(ctx)
	e.scheduleLoop(ctx)
	e.infraLoop(ctx)
	e.infraSchedule(ctx)
	e.wlcLoop(ctx)
	e.remoteGatewayLoop(ctx)
	e.roamLoop(ctx)
	go e.grantLoop(ctx)
	go e.credentialLoop(ctx)
	e.conf.ddns = e.newDDNSRunner()
	go e.dynamicDNSLoop(ctx)
	if e.fwNft != nil {
		go e.hostNamesLoop(ctx)
		go e.namesLoop(ctx)
		e.answers.Watch(func(a dnstap.Answer) { e.onLookup(ctx, a) })
		e.restoreLookups(ctx)
		go e.lookupLoop(ctx)
		go e.hostCertLoop(ctx)
		go e.aliasFeedLoop(ctx)
		go e.backendHealthLoop(ctx)
		go e.acmeShareLoop(ctx)
	}
	if e.netops != nil {
		go e.gatewayLoop(ctx)
		go e.uplinkClashLoop(ctx)
		go e.peerExpiryLoop(ctx)
		go e.forwardAuthLoop(ctx)
		go e.spiffeListenerLoop(ctx)
		go e.serviceNamesLoop(ctx)
		go e.ipsecReconcileLoop(ctx)
	}
}

// backendHealthLoop checks the backends of services balanced in the packet
// filter and reloads the ruleset when one changes state.
func (e *Engine) backendHealthLoop(ctx context.Context) {
	tick := time.NewTicker(2 * time.Second)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
		st := e.conf.store.Current()
		site, node := e.locate(st)
		pools := fwrender.KernelBackends(st, fwrender.Options{SiteID: site, NodeID: node})
		if !e.conf.backends.Check(ctx, pools, time.Now()) {
			continue
		}
		for addr, s := range e.conf.backends.Status() {
			if s.Down {
				log.Printf("config: backend %s is down: %s", addr, s.Error)
			}
		}
		if _, pending := e.conf.apply.Pending(); pending {
			continue
		}
		if err := e.fwNft.Refresh(st); err != nil {
			log.Printf("config: reload after backend health change: %v", err)
		}
	}
}

// SetForwardAuth installs the handler that decides whether a request to a
// router that requires a login may pass. Without one every such request is
// refused.
func (e *Engine) SetForwardAuth(h http.Handler) { e.conf.forwardAuth.Store(&h) }

// forwardAuthLoop serves the proxy's login questions on loopback. It is a
// listener of its own so that the answer never depends on how the console
// is exposed, and it fails closed: no handler, no access.
func (e *Engine) forwardAuthLoop(ctx context.Context) {
	srv := &http.Server{Addr: forwardAuthAddr, ReadHeaderTimeout: 5 * time.Second,
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if h := e.conf.forwardAuth.Load(); h != nil && *h != nil {
				(*h).ServeHTTP(w, r)
				return
			}
			http.Error(w, "this service requires a login, and no login service is configured", http.StatusForbidden)
		})}
	go func() {
		<-ctx.Done()
		srv.Close()
	}()
	if err := srv.ListenAndServe(); err != nil && ctx.Err() == nil {
		log.Printf("config: forward-auth listener: %v", err)
	}
}

// haRuntime reports this node's HA pair: whether it holds the virtual
// addresses now and whether both daemons run. Nil when the node is in no pair.
func (e *Engine) haRuntime() map[string]any {
	st := e.conf.store.Current()
	site, node := e.locate(st)
	res, err := harender.Render(st, harender.Options{SiteID: site, NodeID: node})
	if err != nil {
		return map[string]any{"error": err.Error()}
	}
	if !res.Enabled {
		return nil
	}
	active, held := hastage.Active(res.VirtualIPs)
	role := "standby"
	if active {
		role = "active"
	}
	out := map[string]any{"pair": res.Pair, "role": role, "virtual_ips": res.VirtualIPs, "held": held, "peer": res.Peer}
	daemons := map[string]string{}
	for _, d := range []string{"keepalived", "conntrackd"} {
		daemons[d] = "unavailable"
		if e.netops != nil {
			if s, err := e.netops.DaemonState(d, haRunDir); err == nil {
				daemons[d] = s
			}
		}
	}
	out["daemons"] = daemons
	return out
}

// proxyRuntime reports the proxy process and, per backend pool, its traffic
// and the health of its backends. The proxy is asked at most every five
// seconds.
func (e *Engine) proxyRuntime() map[string]any {
	c := &e.conf
	c.proxyMu.Lock()
	defer c.proxyMu.Unlock()
	if time.Since(c.proxyAt) > 5*time.Second {
		state := map[string]any{"process": "unavailable"}
		if e.netops != nil {
			if ps, err := e.netops.ProxyState(); err == nil {
				state["process"] = ps
				if ps == "running" {
					ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
					if pools, err := c.proxy.State(ctx); err == nil {
						state["pools"] = pools
					} else {
						state["error"] = err.Error()
					}
					cancel()
				}
			}
		}
		c.proxyState, c.proxyAt = state, time.Now()
	}
	return c.proxyState
}

// seedRoles creates the built-in roles the model does not have yet, so they
// can be assigned to users and groups from the first start. Roles change
// nothing in the running system, so the change is confirmed right away.
func (e *Engine) seedRoles(ctx context.Context) {
	if _, pending := e.conf.apply.Pending(); pending {
		return
	}
	var ops []confstore.Op
	for _, r := range identity.MissingBuiltinRoles(e.conf.store.Current()) {
		r.ID = confstore.NewID()
		obj, err := json.Marshal(r)
		if err != nil {
			return
		}
		ops = append(ops, confstore.Op{Type: confstore.OpCreate, Kind: model.KindRole, ID: r.ID, Object: obj})
	}
	// The built-in roles are generated (ADR P3): the model follows the code.
	for _, r := range identity.OutdatedBuiltinRoles(e.conf.store.Current()) {
		obj, err := json.Marshal(r)
		if err != nil {
			return
		}
		ops = append(ops, confstore.Op{Type: confstore.OpUpdate, Kind: model.KindRole, ID: r.ID, Object: obj, IfMatch: r.Version})
	}
	if len(ops) == 0 {
		return
	}
	if _, err := e.conf.apply.ApplyConfirmed(ctx, "system", "built-in roles", ops); err != nil {
		log.Printf("config: create the built-in roles: %v", err)
	}
}

// peerExpiryLoop removes peers from their devices when they expire.
func (e *Engine) peerExpiryLoop(ctx context.Context) {
	tick := time.NewTicker(30 * time.Second)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
		if !e.conf.wg.Due() {
			continue
		}
		if _, pending := e.conf.apply.Pending(); pending {
			continue
		}
		st := e.conf.store.Current()
		if err := e.conf.wg.Refresh(ctx, st); err != nil {
			log.Printf("config: remove expired peers: %v", err)
			continue
		}
		log.Printf("config: expired WireGuard peers were removed from their tunnels")
		// The routes to an expired site-to-site peer go with it.
		if err := e.conf.routing.Refresh(ctx, st); err != nil {
			log.Printf("config: routes after peer expiry: %v", err)
		}
	}
}

// PAMLogin asks the host's PAM stack about a login, on the privileged
// side where there is one.
func (e *Engine) PAMLogin(user, password, code, from string) (netops.PAMResult, error) {
	req := netops.PAMRequest{User: user, Password: password, Code: code, RemoteHost: from}
	if e.netops != nil {
		return e.netops.PAMLogin(req)
	}
	return (&netops.Writer{}).PAMLogin(req)
}

// Secret reads an entry of the node's secret store.
func (e *Engine) Secret(ref string) ([]byte, error) { return e.conf.secrets.Get(ref) }

// StoreSecret puts a value into the node's secret store under a new name
// that starts with prefix, and returns the name.
func (e *Engine) StoreSecret(prefix string, value []byte) (string, error) {
	ref := prefix + "-" + confstore.NewID()
	return ref, e.conf.secrets.Put(ref, value)
}

// IssueCertificate issues a server certificate from the internal authority
// and keeps its key in the secret store.
func (e *Engine) IssueCertificate(names []string) (chainPEM, keyRef string, notAfter time.Time, err error) {
	issued, err := pki.CA{Secrets: e.conf.secrets}.Issue(names)
	if err != nil {
		return "", "", time.Time{}, err
	}
	keyRef = "cert-" + confstore.NewID()
	if err := e.conf.secrets.Put(keyRef, issued.KeyPEM); err != nil {
		return "", "", time.Time{}, err
	}
	return issued.ChainPEM, keyRef, issued.NotAfter, nil
}

// IssueEphemeral issues a server certificate from the internal authority
// whose key stays with the caller, in memory: the captive portal's when it
// names none (docs/decisions/0038-portal-sign-in.md), issued again at a
// start and when its names change.
func (e *Engine) IssueEphemeral(names []string) (chainPEM, keyPEM []byte, notAfter time.Time, err error) {
	issued, err := pki.CA{Secrets: e.conf.secrets}.Issue(names)
	if err != nil {
		return nil, nil, time.Time{}, err
	}
	return []byte(issued.ChainPEM), issued.KeyPEM, issued.NotAfter, nil
}

// ImportCertificateKey stores the key of a certificate issued elsewhere
// once it is known to belong to that certificate.
func (e *Engine) ImportCertificateKey(chainPEM string, keyPEM []byte) (keyRef string, notAfter time.Time, err error) {
	if err := pki.CheckPair(chainPEM, keyPEM); err != nil {
		return "", time.Time{}, err
	}
	if notAfter, err = pki.NotAfter(chainPEM); err != nil {
		return "", time.Time{}, err
	}
	keyRef = "cert-" + confstore.NewID()
	return keyRef, notAfter, e.conf.secrets.Put(keyRef, keyPEM)
}

// CACertificate returns the internal authority's certificate.
func (e *Engine) CACertificate() ([]byte, error) {
	return pki.CA{Secrets: e.conf.secrets}.Certificate()
}

// certificateRuntime reports when each certificate held in the model
// expires. Certificates the proxy obtains by ACME are renewed by it and are
// not listed.
func (e *Engine) certificateRuntime() map[string]any {
	out := map[string]any{}
	for _, c := range e.conf.store.Current().List(model.KindCertificate) {
		cert := c.(*model.Certificate)
		if cert.ChainPEM == "" {
			continue
		}
		entry := map[string]any{}
		if na, err := pki.NotAfter(cert.ChainPEM); err == nil {
			entry["not_after"] = na
			entry["days_left"] = int(time.Until(na).Hours() / 24)
		} else {
			entry["error"] = "the certificate cannot be read"
		}
		out[cert.ID] = entry
	}
	return out
}

// NewTunnelKey creates a tunnel's private key in the secret store.
func (e *Engine) NewTunnelKey() (ref, publicKey string, err error) {
	key, err := wgtypes.GeneratePrivateKey()
	if err != nil {
		return "", "", err
	}
	ref = "wg-" + confstore.NewID()
	if err := e.conf.secrets.Put(ref, []byte(key.String()+"\n")); err != nil {
		return "", "", err
	}
	return ref, key.PublicKey().String(), nil
}

// NewPresharedKey creates a preshared key in the secret store and returns
// it this one time.
func (e *Engine) NewPresharedKey() (ref, key string, err error) {
	psk, err := wgtypes.GenerateKey()
	if err != nil {
		return "", "", err
	}
	ref = "psk-" + confstore.NewID()
	if err := e.conf.secrets.Put(ref, []byte(psk.String()+"\n")); err != nil {
		return "", "", err
	}
	return ref, psk.String(), nil
}

// NewClientKeypair creates a key pair for a client device and keeps nothing.
func (e *Engine) NewClientKeypair() (privateKey, publicKey string, err error) {
	key, err := wgtypes.GeneratePrivateKey()
	if err != nil {
		return "", "", err
	}
	return key.String(), key.PublicKey().String(), nil
}

// gatewayLoop probes the monitored gateways and moves routes when one goes
// down or comes back.
func (e *Engine) gatewayLoop(ctx context.Context) {
	tick := time.NewTicker(5 * time.Second)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
		st := e.conf.store.Current()
		site, node := e.locate(st)
		gws := frrender.Gateways(st, frrender.Options{SiteID: site, NodeID: node})
		probeCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
		changed := e.conf.gateways.Check(probeCtx, gws, time.Now())
		cancel()
		if !changed {
			continue
		}
		for id, s := range e.conf.gateways.Status() {
			state := "up"
			if s.Down {
				state = "down"
			}
			log.Printf("config: gateway %s (monitor %s) is %s", id, s.Monitor, state)
		}
		if _, pending := e.conf.apply.Pending(); pending {
			continue // the pending change is settled first; the next round catches up
		}
		if err := e.conf.routing.Refresh(ctx, st); err != nil {
			log.Printf("config: move routes after gateway change: %v", err)
		}
	}
}

// routingRuntime reports gateway health and, when the routing daemon runs,
// its BGP sessions. The daemon is asked at most every five seconds.
func (e *Engine) routingRuntime() map[string]any {
	c := &e.conf
	out := map[string]any{"gateways": c.gateways.Status()}
	if e.netops == nil {
		return out
	}
	c.routingMu.Lock()
	defer c.routingMu.Unlock()
	if time.Since(c.routingAt) > 5*time.Second {
		state := map[string]any{"daemon": false}
		if raw, err := e.netops.FrrShow("bgp"); err == nil {
			state["daemon"] = true
			// {"ipv4Unicast": {"peers": {"<address>": {"state": ..., "pfxRcd": ...}}}, ...}
			var doc map[string]struct {
				Peers map[string]struct {
					State    string `json:"state"`
					Received int    `json:"pfxRcd"`
					Uptime   string `json:"peerUptime"`
				} `json:"peers"`
			}
			sessions := map[string]any{}
			if json.Unmarshal([]byte(raw), &doc) == nil {
				for _, fam := range doc {
					for addr, p := range fam.Peers {
						sessions[addr] = map[string]any{"state": p.State, "received": p.Received, "uptime": p.Uptime}
					}
				}
			}
			state["bgp"] = sessions
		}
		c.routingState, c.routingAt = state, time.Now()
	}
	for k, v := range c.routingState {
		out[k] = v
	}
	return out
}

// aliasFeedLoop refreshes run-time aliases and reloads the ruleset when their
// content changed.
func (e *Engine) aliasFeedLoop(ctx context.Context) {
	tick := time.NewTicker(time.Minute)
	defer tick.Stop()
	// dirty: content changed that the loaded ruleset does not have yet; it
	// is loaded once no change waits for its confirmation.
	dirty := false
	var retry <-chan time.Time
	for {
		st := e.conf.store.Current()
		var aliases []*model.Alias
		for _, a := range st.List(model.KindAlias) {
			aliases = append(aliases, a.(*model.Alias))
		}
		if e.conf.feed.Refresh(ctx, aliases, time.Now()) {
			dirty = true
		}
		if dirty {
			if _, pending := e.conf.apply.Pending(); pending {
				retry = time.After(2 * time.Second)
			} else {
				e.refreshRuntime(st, "alias refresh")
				dirty, retry = false, nil
			}
		}
		select {
		case <-ctx.Done():
			return
		case <-retry:
		case <-tick.C:
		}
	}
}

// ConfigRuntime reports what the model's objects are doing in the running
// system: which packet-filter path is in use, per-object counters, and the
// state of run-time aliases.
func (e *Engine) ConfigRuntime() map[string]any {
	out := map[string]any{"packet_filter": "netlink"}
	// Where this node is in the model: the console scopes what it adopts
	// from this node's kernel (an interface) to it.
	if site, node := e.locate(e.conf.store.Current()); node != "" {
		out["node_id"], out["site_id"] = node, site
	}
	if h := e.HostNames(); len(h) > 0 {
		out["host_names"] = h
	}
	if e.fwNft != nil {
		out["packet_filter"] = "nftables"
		if c, err := e.fwNft.Counters(); err == nil {
			out["counters"] = c
		} else {
			out["counters_error"] = err.Error()
		}
	}
	if e.conf.feed != nil {
		aliases := e.conf.feed.StatusOf()
		e.fqdnStatus(e.conf.store.Current(), aliases)
		out["aliases"] = aliases
	}
	if st := e.DynamicDNSStatus(); len(st) > 0 {
		out["dynamic_dns"] = st
	}
	if e.ips.rules != nil {
		out["ips_rules"] = e.ips.rules.Statuses()
	}
	if st, ok := e.conf.xdp.Status(); ok {
		out["xdp"] = st
	}
	if e.intel.store != nil {
		st := map[string]intel.Status{}
		for _, s := range e.intel.store.Statuses() {
			st[s.ID] = s
		}
		out["intel"] = st
	}
	if e.conf.gateways != nil {
		out["routing"] = e.routingRuntime()
	}
	if e.conf.store != nil {
		out["certificates"] = e.certificateRuntime()
		out["credentials"] = e.credentialRuntime()
	}
	if e.conf.store != nil {
		if f := e.fabricRuntime(); f != nil {
			out["fabric"] = f
		}
	}
	if e.conf.store != nil {
		if h := e.haRuntime(); h != nil {
			out["ha"] = h
		}
	}
	if sv := e.servicesRuntime(); sv != nil {
		out["services"] = sv
	}
	if e.conf.proxy != nil {
		lb := map[string]any{"backends": e.conf.backends.Status()}
		for k, v := range e.proxyRuntime() {
			lb[k] = v
		}
		out["load_balancer"] = lb
	}
	return out
}

// e.locate finds this machine in the model by host name. Until a node is
// defined, only objects with global scope apply here.
// Here is the site and cluster node of this machine in the model st;
// empty while it is not one of the model's nodes.
func (e *Engine) Here(st *confstore.State) (siteID, nodeID string) { return e.locate(st) }

func (e *Engine) locate(st *confstore.State) (siteID, nodeID string) {
	host := strings.ToLower(e.cfg.NodeName)
	if host == "" {
		h, err := os.Hostname()
		if err != nil {
			return "", ""
		}
		host = strings.ToLower(h)
	}
	for _, e := range st.List(model.KindClusterNode) {
		n := e.(*model.ClusterNode)
		if strings.ToLower(n.Hostname) == host || strings.ToLower(n.Name) == host {
			return n.Site.ID, n.ID
		}
	}
	return "", ""
}

// IPsecStatus reports the security associations of the node's tunnels.
func (e *Engine) IPsecStatus() ([]netops.IPsecSA, error) {
	if e.conf.ipsec == nil {
		return nil, nil
	}
	return e.conf.ipsec.Status()
}

// refreshRuntime loads the run-time content of aliases (URL tables,
// intelligence, users) into the packet filter, the early-drop filter and
// the application rules.
func (e *Engine) refreshRuntime(st *confstore.State, why string) {
	if e.fwNft != nil {
		if err := e.fwNft.Refresh(st); err != nil {
			log.Printf("config: reload after %s: %v", why, err)
		}
	}
	if e.conf.xdp != nil {
		if err := e.conf.xdp.Refresh(st); err != nil {
			log.Printf("config: early drop after %s: %v", why, err)
		}
	}
	if e.conf.ips != nil && e.conf.ips.Running() {
		if err := e.conf.ips.Refresh(context.Background()); err != nil {
			log.Printf("config: application rules after %s: %v", why, err)
		}
	}
}

// migrateModel brings what an older build wrote, or an imported snapshot
// brought, into the model's current form. Each step finds nothing to do
// once it has run. Outside a cluster it runs at start; in a cluster only
// the leader runs it (clusterLoop), so the records go through the
// cluster's log to every member.
func (e *Engine) migrateModel(ctx context.Context) {
	c := &e.conf
	// Interfaces named by device become references to interface objects
	// (ADR 0008).
	if n, err := c.store.TypeInterfaceNames(ctx); err != nil {
		log.Printf("config: interface names stay as they are for now: %v", err)
	} else if n > 0 {
		log.Printf("config: %d objects now reference interfaces by id", n)
	}
	// Aliases of addresses and ports become hosts and services (ADR 0009).
	if n, err := c.store.MigrateAddressAliases(ctx); err != nil {
		log.Printf("config: aliases of addresses and ports stay aliases for now: %v", err)
	} else if n > 0 {
		log.Printf("config: %d aliases of addresses and ports are hosts and services now", n)
	}
	// Intel selectors name their source by ID (ADR 0008, 0032 E6).
	if n, err := c.store.MigrateIntelSelectors(ctx); err != nil {
		log.Printf("config: intel selectors keep naming sources for now: %v", err)
	} else if n > 0 {
		log.Printf("config: %d intel aliases select their sources by ID now", n)
	}
	// Keys that sources kept inline become credentials (ADR 0007).
	if n, err := c.store.MoveSecrets(ctx, func(id string, v []byte) error { return c.secrets.Put(credName(id), v) }); err != nil {
		log.Printf("config: source keys stay in their sources for now: %v", err)
	} else if n > 0 {
		log.Printf("config: the keys of %d sources are credentials now", n)
	}
	// The MaxMind integration becomes mmdb sources (ADR 0032, Q4); after
	// the keys, so its licence key is a credential already.
	if n, err := e.migrateMaxMind(ctx); err != nil {
		log.Printf("config: the MaxMind integration stays for now: %v", err)
	} else if n > 0 {
		log.Printf("config: the MaxMind integration is %d mmdb sources now", n)
	}
	// RADIUS accounting moves onto FreeRADIUS (network access, R9); after
	// the keys, so the accounting secrets are credentials already.
	if n, skipped, err := c.store.MigrateRADIUSAccounting(ctx); err != nil {
		log.Printf("config: RADIUS accounting stays as it is for now: %v", err)
	} else {
		if n > 0 {
			log.Printf("config: %d RADIUS accounting sources are accounting-only RADIUS clients now", n)
		}
		for _, name := range skipped {
			log.Printf("config: RADIUS accounting %s has no credential and was not moved: give it one", name)
		}
	}
}

// ca is one of network access's authorities in the secret store. Every
// member asks for it when it renders, so outside a cluster this node makes
// it on first use and in a cluster only the leader does; the others wait
// for its replicated entries (pki.ErrNotYet). The authority for published
// services is made on request (IssueCertificate), by one caller.
// authorityPEM is the certificate of one of the appliance's authorities,
// read only: rendering the proxy never makes one.
func (e *Engine) authorityPEM(name string) (string, error) {
	pem, err := pki.CA{Secrets: e.conf.secrets, Name: name, MayCreate: func() bool { return false }}.Certificate()
	return string(pem), err
}

func (e *Engine) ca(name string) pki.CA {
	return pki.CA{Secrets: e.conf.secrets, Name: name, MayCreate: e.mayMakeSecrets}
}

// mayMakeSecrets: this node may create a secret that has to be the same on
// every member.
func (e *Engine) mayMakeSecrets() bool {
	mgr := e.cluster.mgr
	if mgr == nil || mgr.Node() == nil {
		return true
	}
	return mgr.Node().IsLeader()
}
