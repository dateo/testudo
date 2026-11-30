package engine

import (
	"context"
	"errors"
	"log"
	"net"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/noahzmr/testudo/internal/config"
	"github.com/noahzmr/testudo/internal/events"
	"github.com/noahzmr/testudo/internal/fwrender"
	"github.com/noahzmr/testudo/internal/fwstage"
	"github.com/noahzmr/testudo/internal/health"
	"github.com/noahzmr/testudo/internal/model"
	"github.com/noahzmr/testudo/internal/netops"
	"github.com/noahzmr/testudo/internal/policylookup"
)

// The packet filter is the model's: internal/fwrender renders it, the
// nftables stage (internal/fwstage) loads it in one transaction and checks
// every firewallReconcileInterval that the kernel still holds it, loading
// it again when not. Nothing else writes the table.

// firewallReconcileInterval is how often the kernel's table is compared with
// the model's ruleset. Drift is rare (a reboot, a stray nft flush), so a
// slow cadence is plenty; the boot apply is what matters most.
const firewallReconcileInterval = 30 * time.Second

// firewallPolicyPath is where the old firewall manager kept its policy; it
// is read once, to move it into the model.
func firewallPolicyPath(cfg config.Config) string {
	return filepath.Join(cfg.StorageDir, "firewall.json")
}

// fwUnprivilegedHint is the remediation for a packet filter the process may
// not read or write.
const fwUnprivilegedHint = "run with the privileged helper (the default) or grant CAP_NET_ADMIN"

// isPermissionError recognises the EPERM wording surfaced by nftables reads
// and writes from an unprivileged process.
func isPermissionError(msg string) bool {
	m := strings.ToLower(msg)
	return strings.Contains(m, "operation not permitted") || strings.Contains(m, "permission denied")
}

// firewallProtectedPorts returns the TCP ports the input chain always
// accepts: SSH and the console's port. Losing either is the one firewall
// mistake that cannot be fixed remotely.
func firewallProtectedPorts(cfg config.Config) []int {
	ports := []int{22}
	// The console, and a cluster member's consensus transport and member
	// API: a default-deny policy must not cut the members apart (both
	// speak mutual TLS only, and listen on the site mesh).
	listen := []string{cfg.WebListen}
	if cfg.ClusterRaft != "" {
		listen = append(listen, cfg.ClusterRaft, cfg.ClusterAPI)
	}
	for _, l := range listen {
		if _, p, err := net.SplitHostPort(strings.TrimSpace(l)); err == nil {
			if n, err := strconv.Atoi(p); err == nil && n > 0 && n < 65536 && !slices.Contains(ports, n) {
				ports = append(ports, n)
			}
		}
	}
	return ports
}

// firewallClusterPorts are those of firewallProtectedPorts that are the
// cluster's own: open from every zone, whatever the policy's management
// zones, so that members are never cut apart.
func firewallClusterPorts(cfg config.Config) []int {
	var ports []int
	if cfg.ClusterRaft == "" {
		return nil
	}
	for _, l := range []string{cfg.ClusterRaft, cfg.ClusterAPI} {
		if _, p, err := net.SplitHostPort(strings.TrimSpace(l)); err == nil {
			if n, err := strconv.Atoi(p); err == nil && n > 0 && n < 65536 && !slices.Contains(ports, n) {
				ports = append(ports, n)
			}
		}
	}
	return ports
}

// ClusterTCPPorts are the cluster's own ports among ProtectedTCPPorts.
func (e *Engine) ClusterTCPPorts() []int { return firewallClusterPorts(e.cfg) }

// ProtectedTCPPorts are the ports this node keeps open to itself whatever
// its firewall defaults say: SSH, the console and, on a cluster member,
// the cluster's own two ports.
func (e *Engine) ProtectedTCPPorts() []int { return firewallProtectedPorts(e.cfg) }

// unavailableRunner stands in for the privileged side when there is none:
// every change of the packet filter is refused with the reason.
type unavailableRunner struct{}

var errNoPacketFilter = errors.New("the packet filter cannot be changed here: no privileged helper (start with privileges, or --allow-netops-write)")

func (unavailableRunner) WritesAllowed() bool                         { return false }
func (unavailableRunner) NftCheck(string) error                       { return errNoPacketFilter }
func (unavailableRunner) NftApply(string) error                       { return errNoPacketFilter }
func (unavailableRunner) NftListTable(string, string) ([]byte, error) { return nil, errNoPacketFilter }

// newPacketFilter builds the nftables stage.
func newPacketFilter(cfg config.Config, nw *netops.Writer) *fwstage.Stage {
	st := &fwstage.Stage{Runner: unavailableRunner{}, ProtectedTCPPorts: firewallProtectedPorts(cfg),
		ClusterTCPPorts: firewallClusterPorts(cfg), Dir: ConfigDir(cfg)}
	if nw != nil {
		st.Runner = nw
	}
	return st
}

// PacketFilter returns the nftables stage.
func (e *Engine) PacketFilter() *fwstage.Stage { return e.fwNft }

// startFirewallReconciler keeps the kernel's table in step with the model.
// Transitions are surfaced as anomalies, so a foreign flush, a reload that
// fails or a drift that cannot be corrected (writes disabled) show up in
// Alerts and in the Health tab's "firewall" row.
func (e *Engine) startFirewallReconciler(ctx context.Context) {
	if e.netops == nil {
		e.MarkSubsystem("firewall", false, health.StateUnprivileged, "no privileged helper", fwUnprivilegedHint)
		return
	}
	e.MarkSubsystem("firewall", false, health.StateOK, "", "")
	if e.conf.store != nil {
		busy := func() bool { _, pending := e.conf.apply.Pending(); return pending }
		if err := e.fwNft.WatchDevices(ctx, e.conf.store.Current, busy); err != nil {
			log.Printf("firewall: devices that come later join the fast path at the next change: %v", err)
		}
	}
	e.wg.Add(1)
	go func() {
		defer e.wg.Done()
		tick := time.NewTicker(firewallReconcileInterval)
		defer tick.Stop()
		prev := ""
		for {
			select {
			case <-ctx.Done():
				return
			case <-tick.C:
			}
			d := e.fwNft.Reconcile()
			now := time.Now()
			state := "ok"
			if d.Error != "" {
				state = "error:" + d.Error
			}
			if d.Reloaded {
				e.bus.Publish(events.Event{Kind: events.KindAnomaly, Time: now, Source: "firewall",
					Payload: events.AnomalyPayload{Severity: string(events.SevWarn),
						Message: "the kernel's packet filter differed from the model's and was loaded again"}})
			}
			if state == prev {
				continue
			}
			switch {
			case d.Error != "" && isPermissionError(d.Error):
				e.MarkSubsystem("firewall", false, health.StateUnprivileged, d.Error, fwUnprivilegedHint)
			case d.Error != "":
				e.MarkSubsystem("firewall", false, health.StateDegraded, d.Error, "")
				e.bus.Publish(events.Event{Kind: events.KindAnomaly, Time: now, Source: "firewall",
					Payload: events.AnomalyPayload{Severity: string(events.SevError), Message: "packet filter: " + d.Error}})
			default:
				e.MarkSubsystem("firewall", false, health.StateOK, "", "")
				if strings.HasPrefix(prev, "error:") {
					e.bus.Publish(events.Event{Kind: events.KindAnomaly, Time: now, Source: "firewall",
						Payload: events.AnomalyPayload{Severity: string(events.SevInfo),
							Message: "packet filter back in step with the model"}})
				}
			}
			prev = state
		}
	}()
}

// FirewallView is the running packet filter as the UIs and the command line
// show it: whether the kernel holds the model's ruleset, and the model's
// rules with what each has matched. Rules are changed in the model.
type FirewallView struct {
	fwstage.Status
	Policy string     `json:"policy,omitempty"`
	Rules  []RuleView `json:"rules"`
	NAT    []RuleView `json:"nat"`
}

// RuleView is one filter or NAT rule of the model.
type RuleView struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Enabled   bool   `json:"enabled"`
	Direction string `json:"direction"` // in, out, forward (joined by + when several); dnat, snat, masquerade, one_to_one
	Action    string `json:"action"`
	Match     string `json:"match"`
	Owner     string `json:"owner,omitempty"`
	Packets   uint64 `json:"packets"`
	Bytes     uint64 `json:"bytes"`
}

// FirewallView reads the model and the kernel's counters.
func (e *Engine) FirewallView() FirewallView {
	var v FirewallView
	if e.fwNft != nil {
		v.Status = e.fwNft.Status()
	}
	if e.conf.store == nil {
		return v
	}
	st := e.conf.store.Current()
	site, node := e.locate(st)
	counters := map[string]fwstage.Counter{}
	if e.fwNft != nil {
		if c, err := e.fwNft.Counters(); err == nil {
			counters = c
		}
	}
	if p := fwrender.Policy(st, fwrender.Options{SiteID: site, NodeID: node}); p != nil {
		v.Policy = p.Name
	}
	zone := func(r model.Ref[model.Zone]) string {
		if r.ID == model.ThisFirewall {
			return "this firewall"
		}
		if o, ok := st.Get(model.KindZone, r.ID); ok {
			return o.GetMeta().Name
		}
		return ""
	}
	zones := func(rs []model.Ref[model.Zone]) string {
		var out []string
		for _, r := range rs {
			if z := zone(r); z != "" {
				out = append(out, z)
			}
		}
		return strings.Join(out, ",")
	}
	ifaces := func(rs []model.ObjRef) string {
		var out []string
		for _, r := range rs {
			for _, k := range []model.Kind{model.KindInterface, model.KindWGTunnel} {
				if o, ok := st.Get(k, r.ID); ok {
					out = append(out, o.GetMeta().Name)
				}
			}
		}
		return strings.Join(out, ",")
	}
	// The names of what a rule references: aliases, hosts, services and
	// their groups.
	alias := func(refs []model.ObjRef, nets []string) string {
		var out []string
		for _, r := range refs {
			for _, k := range []model.Kind{model.KindAlias, model.KindHost, model.KindHostGroup, model.KindService, model.KindServiceGroup} {
				if o, ok := st.Get(k, r.ID); ok {
					out = append(out, o.GetMeta().Name)
					break
				}
			}
		}
		return strings.Join(append(out, nets...), ",")
	}
	applies := func(o model.Entity) (model.Entity, bool) {
		if !model.AppliesTo(o, site, node) {
			return nil, false
		}
		eff, _, err := model.Effective(o, site, node)
		return eff, err == nil
	}
	for _, o := range st.List(model.KindFilterRule) {
		eff, ok := applies(o)
		if !ok {
			continue
		}
		r := eff.(*model.FilterRule)
		var m []string
		if z := zones(r.FromZones); z != "" {
			m = append(m, "from "+z)
		}
		if i := ifaces(r.FromInterfaces); i != "" {
			m = append(m, "on "+i)
		}
		if l := r.FromLocations; !l.Empty() {
			m = append(m, "src "+policylookup.LocationWords(l))
		}
		if s := alias(r.SourceParts()); s != "" {
			m = append(m, "src "+s)
		}
		if s := alias(r.SourceNegated()); s != "" {
			m = append(m, "src not "+s)
		}
		if z := zones(r.ToZones); z != "" {
			m = append(m, "to "+z)
		}
		if i := ifaces(r.ToInterfaces); i != "" {
			m = append(m, "out "+i)
		}
		if l := r.ToLocations; !l.Empty() {
			m = append(m, "dst "+policylookup.LocationWords(l))
		}
		if d := alias(r.DestinationParts()); d != "" {
			m = append(m, "dst "+d)
		}
		if d := alias(r.DestinationNegated()); d != "" {
			m = append(m, "dst not "+d)
		}
		if r.Protocol != "any" {
			m = append(m, r.Protocol)
		}
		if p := alias(r.ServiceRefs(), r.PortList()); p != "" {
			m = append(m, "port "+p)
		}
		if len(r.States) > 0 {
			m = append(m, "ct "+strings.Join(r.States, ","))
		}
		c := counters[r.ID]
		v.Rules = append(v.Rules, RuleView{ID: r.ID, Name: r.Name, Enabled: r.Enabled, Direction: r.Direction(), Action: r.Action,
			Match: strings.Join(m, " "), Owner: r.Owner, Packets: c.Packets, Bytes: c.Bytes})
	}
	sort.SliceStable(v.Rules, func(i, j int) bool { return v.Rules[i].Name < v.Rules[j].Name })
	for _, o := range st.List(model.KindNATRule) {
		eff, ok := applies(o)
		if !ok {
			continue
		}
		r := st.FollowNAT(eff.(*model.NATRule))
		var m []string
		if z := zone(r.Zone); z != "" {
			m = append(m, "on "+z)
		}
		if r.Protocol != "any" {
			m = append(m, r.Protocol)
		}
		if len(r.SourceNets) > 0 {
			m = append(m, "src "+strings.Join(r.SourceNets, ","))
		}
		if r.Destination != "" || r.Port != "" {
			m = append(m, strings.Trim(r.Destination+":"+r.Port, ":"))
		}
		if r.TranslateTo != "" {
			m = append(m, "-> "+strings.Trim(r.TranslateTo+":"+r.TranslatePort, ":"))
		}
		c := counters[r.ID]
		v.NAT = append(v.NAT, RuleView{ID: r.ID, Name: r.Name, Enabled: r.Enabled, Direction: r.Type, Action: r.Type,
			Match: strings.Join(m, " "), Packets: c.Packets, Bytes: c.Bytes})
	}
	sort.SliceStable(v.NAT, func(i, j int) bool { return v.NAT[i].Name < v.NAT[j].Name })
	return v
}

// RenderedFirewall is the ruleset the model renders for this node, as nft
// would load it.
func (e *Engine) RenderedFirewall() (string, error) {
	if e.conf.store == nil {
		return "", errors.New("the configuration model is unavailable")
	}
	st := e.conf.store.Current()
	site, node := e.locate(st)
	out, err := fwrender.Render(st, fwrender.Options{SiteID: site, NodeID: node,
		ProtectedTCPPorts: firewallProtectedPorts(e.cfg), ClusterTCPPorts: firewallClusterPorts(e.cfg)})
	return string(out), err
}

// FirewallLines reads this node's firewall as the kernel runs it: the table
// the model renders, the kernel's rules per chain with their counters, and
// whether the kernel holds exactly that table.
func (e *Engine) FirewallLines() (text string, kernel map[string][]fwstage.LineCounter, current bool, siteID, nodeID string, err error) {
	if e.conf.store == nil {
		return "", nil, false, "", "", errors.New("the configuration model is unavailable")
	}
	siteID, nodeID = e.locate(e.conf.store.Current())
	if text, err = e.RenderedFirewall(); err != nil {
		return "", nil, false, siteID, nodeID, err
	}
	if e.fwNft != nil {
		var kerr error
		if kernel, current, kerr = e.fwNft.Lines(); kerr != nil {
			kernel, current = nil, false
		}
	}
	return text, kernel, current, siteID, nodeID, nil
}

// AuditFirewall records a firewall operation to the audit log.
func (e *Engine) AuditFirewall(actor, op, args string, opErr error) {
	e.auditOp(context.Background(), actor, "fw_"+op, args, opErr)
}

// Audit records any engine-level security-relevant event (logins, user and
// settings changes) with the human actor. Args is a JSON summary and must
// never carry secret material.
func (e *Engine) Audit(actor, op, args string, opErr error) {
	e.auditOp(context.Background(), actor, op, args, opErr)
}
