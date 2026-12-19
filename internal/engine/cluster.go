package engine

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"
	"time"

	"github.com/dateo/testudo/internal/cluster"
	"github.com/dateo/testudo/internal/confapply"
	"github.com/dateo/testudo/internal/confstore"
	"github.com/dateo/testudo/internal/events"
	"github.com/dateo/testudo/internal/identity"
	"github.com/dateo/testudo/internal/mesh"
	"github.com/dateo/testudo/internal/model"
	"github.com/dateo/testudo/internal/signins"
	"github.com/dateo/testudo/internal/storage"
)

// MaxFailedMembers is how many members may fail to apply a change before
// it is rolled back for everyone. Zero: a change has to work everywhere.
const MaxFailedMembers = 0

// clusterCore is this node's place in a cluster. mgr is nil when the node
// was started without cluster addresses.
type clusterCore struct {
	mgr  *cluster.Manager
	id   string // this member's
	wake chan struct{}
	// forwarded serves console API requests another member passed on; the
	// web layer installs it.
	forwarded func(http.ResponseWriter, *http.Request, string)
	ask       func(from, op string, body []byte) ([]byte, error)
}

// openCluster prepares cluster membership. It runs after openConfig: the
// store exists, nothing has been applied yet.
func (e *Engine) openCluster() {
	c := &e.conf
	if e.cfg.ClusterRaft == "" || c.store == nil {
		return
	}
	name := e.cfg.NodeName
	if name == "" {
		name, _ = os.Hostname()
	}
	api := e.cfg.ClusterAPI
	if api == "" {
		log.Printf("cluster: no member API address; not starting")
		return
	}
	cl := &e.cluster
	cl.wake, cl.id = make(chan struct{}, 1), name
	mgr, err := cluster.NewManager(cluster.Config{
		ID: name, Name: name, Dir: filepath.Join(e.cfg.StorageDir, "cluster"),
		RaftBind: e.cfg.ClusterRaft, APIBind: api, RaftAdvertise: e.cfg.ClusterAdvertiseRaft, APIAdvertise: e.cfg.ClusterAdvertiseAPI,
		Store: c.store, Secrets: c.secrets, Build: buildID(),
		Forwarded: func(w http.ResponseWriter, r *http.Request, id string) {
			if cl.forwarded == nil {
				http.Error(w, "this member does not serve the console API", http.StatusServiceUnavailable)
				return
			}
			cl.forwarded(w, r, id)
		},
		Changed: func() {
			select {
			case cl.wake <- struct{}{}:
			default:
			}
		},
		MeshKey: func() string { return e.meshPublicKey(false) },
		Flows:   func() ([]byte, error) { return json.Marshal(e.localNodeFlows()) },
		// Each member's access log, for the cluster-wide view.
		AccessEvents: e.localAccessEvents,
		// Members copy the leader's intelligence records.
		IntelRecords: func(id string) (string, string, bool) {
			if e.intel.store == nil {
				return "", "", false
			}
			return e.intel.store.RecordsFile(id)
		},
		// The HA partner's view of who is behind which address.
		LANIdentity: e.partnerIdentities,
		NACSessions: e.partnerNACSessions,
		WiFiRoaming: e.peerWiFiRoaming,
		FabricProbe: e.peerFabricProbe,
		FabricPunch: e.peerFabricPunch,
		IPSRules: func(id string) (string, string, bool) {
			if e.ips.rules == nil {
				return "", "", false
			}
			return e.ips.rules.RulesFile(id)
		},
		Partner: e.haPartner,
		// The fabric key is this member's own; everything else the node
		// kept before goes to the cluster when it starts one.
		LocalOnly: func(name string) bool { return name == mesh.KeyRef },
		SignIns:   e.signInsAlert,
		MemberSecret: func(from, name string, exists, remove bool) bool {
			if !e.SignInsAtLeader() {
				return formerMemberSecret(name, exists)
			}
			return memberSecret(from, name, exists, remove)
		},
		Ask: func(from, op string, body []byte) ([]byte, error) {
			if cl.ask == nil {
				return nil, errors.New("this member does not serve the console")
			}
			return cl.ask(from, op, body)
		},
		FailedOver: func(dead, partner string) {
			log.Printf("cluster: voter %s unreachable; its HA partner %s votes for the site now", dead, partner)
			go e.recordVoterFailover(dead, partner)
		},
	})
	if err != nil {
		log.Printf("cluster: %v", err)
		return
	}
	cl.mgr = mgr
	if err := mgr.Start(); err != nil {
		log.Printf("cluster: this member could not be opened: %v", err)
		return
	}
	e.joinApply()
}

// clusterNodeFor finds the model's node for a cluster member: members are
// named after the node's name or host name.
func clusterNodeFor(st *confstore.State, member string) *model.ClusterNode {
	for _, e := range st.List(model.KindClusterNode) {
		n := e.(*model.ClusterNode)
		if strings.EqualFold(n.Name, member) || strings.EqualFold(n.Hostname, member) {
			return n
		}
	}
	return nil
}

// haPartner names the cluster member that is the other node of member's
// enabled HA pair, or "".
func (e *Engine) haPartner(member string) string {
	mgr := e.cluster.mgr
	if e.conf.store == nil || mgr == nil || mgr.Node() == nil {
		return ""
	}
	st := e.conf.store.Current()
	me := clusterNodeFor(st, member)
	if me == nil {
		return ""
	}
	for _, obj := range st.List(model.KindHAPair) {
		p := obj.(*model.HAPair)
		if !p.Enabled || len(p.Nodes) != 2 || (p.Nodes[0].ID != me.ID && p.Nodes[1].ID != me.ID) {
			continue
		}
		other := p.Nodes[0].ID
		if other == me.ID {
			other = p.Nodes[1].ID
		}
		obj, ok := st.Get(model.KindClusterNode, other)
		if !ok {
			return ""
		}
		n := obj.(*model.ClusterNode)
		for id := range mgr.Node().State().Members {
			if strings.EqualFold(id, n.Name) || strings.EqualFold(id, n.Hostname) {
				return id
			}
		}
	}
	return ""
}

// recordVoterFailover audits a replaced voter and makes the model say who
// votes for the site now.
func (e *Engine) recordVoterFailover(dead, partner string) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	args, _ := json.Marshal(map[string]string{"unreachable": dead, "voter": partner})
	if err := e.store.InsertAudit(ctx, storage.AuditEntry{TS: time.Now(), Op: "cluster_voter_failover", Args: string(args),
		Actor: "system", Result: "ok"}); err != nil {
		log.Printf("cluster: audit: %v", err)
	}
	if e.conf.apply == nil {
		return
	}
	st := e.conf.store.Current()
	n := clusterNodeFor(st, partner)
	if n == nil {
		return
	}
	obj, ok := st.Get(model.KindSite, n.Site.ID)
	if !ok {
		return
	}
	site := *obj.(*model.Site)
	if site.Voter.ID == n.ID {
		return
	}
	site.Voter = model.Ref[model.ClusterNode]{ID: n.ID}
	raw, err := json.Marshal(&site)
	if err != nil {
		return
	}
	if _, pending := e.conf.apply.Pending(); pending {
		log.Printf("cluster: site %s votes through %s now; the model is updated after the pending change", site.Name, n.Name)
		return
	}
	ops := []confstore.Op{{Type: confstore.OpUpdate, Kind: model.KindSite, ID: site.ID, Object: raw, IfMatch: site.Version}}
	if _, err := e.conf.apply.ApplyConfirmed(ctx, "system", "voter failover", ops); err != nil {
		log.Printf("cluster: recording the new voter of site %s: %v", site.Name, err)
	}
}

// joinApply tells the apply engine that this node is a cluster member.
func (e *Engine) joinApply() {
	mgr := e.cluster.mgr
	if mgr == nil || mgr.Node() == nil || e.conf.apply == nil {
		return
	}
	e.conf.apply.SetCluster(&cluster.Applier{Node: mgr.Node(), Send: mgr.SendResult}, MaxFailedMembers)
	e.conf.apply.SetCanaryPolicy(e.canaryPolicy)
}

// clusterLoop keeps this member in step with the cluster and checks for
// drift between what runs and the model.
func (e *Engine) clusterLoop(ctx context.Context) {
	cl := &e.cluster
	if cl.mgr == nil {
		e.repairLoop(ctx)
		return
	}
	tick := time.NewTicker(2 * time.Second)
	defer tick.Stop()
	lastDrift := time.Now()
	migrated := int64(-1) // the model index the leader last migrated at
	for {
		select {
		case <-ctx.Done():
			cl.mgr.Close()
			return
		case <-cl.wake:
		case <-tick.C:
		}
		node := cl.mgr.Node()
		if node == nil || e.conf.apply == nil {
			continue
		}
		e.conf.apply.Sync(ctx)
		if node.IsLeader() && len(identity.MissingBuiltinRoles(e.conf.store.Current()))+len(identity.OutdatedBuiltinRoles(e.conf.store.Current())) > 0 {
			e.seedRoles(ctx)
		}
		// The leader migrates what an older build or an imported snapshot
		// left in an old form, through the cluster's log; again after each
		// change, since an import can bring old forms back.
		if !node.IsLeader() {
			migrated = -1
		} else if idx := e.conf.store.Current().Index(); idx != migrated {
			e.migrateModel(ctx)
			migrated = e.conf.store.Current().Index()
		}
		if time.Since(lastDrift) > 30*time.Second {
			lastDrift = time.Now()
			if what := e.conf.apply.Repair(ctx); what != "" {
				e.driftAlert(what)
			}
		}
	}
}

// Cluster returns this node's cluster manager, or nil.
func (e *Engine) Cluster() *cluster.Manager { return e.cluster.mgr }

// SetClusterForwarded installs the handler for console API requests that
// other members pass on to this one as the leader.
func (e *Engine) SetClusterForwarded(h func(http.ResponseWriter, *http.Request, string)) {
	e.cluster.forwarded = h
}

// SetClusterAsk installs the answers to the questions members ask the
// leader (cluster.Manager.AskLeader).
func (e *Engine) SetClusterAsk(h func(from, op string, body []byte) ([]byte, error)) {
	e.cluster.ask = h
}

// MemberName is this node's name in its cluster, or "" when it is in
// none.
func (e *Engine) MemberName() string {
	if e.cluster.mgr == nil || e.cluster.mgr.Node() == nil {
		return ""
	}
	return e.cluster.id
}

// SignInsAtLeader reports whether sign-ins are kept as ADR 0051 has it:
// in no cluster, or once every member of it runs a build that does.
func (e *Engine) SignInsAtLeader() bool {
	if e.cluster.mgr == nil || e.cluster.mgr.Node() == nil {
		return true
	}
	return e.cluster.mgr.SignInsAtLeader()
}

// LeadsSignIns reports whether this node records sign-ins that count on
// every member: it leads its cluster, or it is in none (ADR 0051).
func (e *Engine) LeadsSignIns() bool {
	w, _ := e.ClusterWritable()
	return w
}

// AskLeader has the cluster's leader answer op (on the leader, or with no
// cluster, this node answers itself).
func (e *Engine) AskLeader(ctx context.Context, op string, body []byte) ([]byte, error) {
	if e.cluster.mgr == nil || e.cluster.mgr.Node() == nil {
		if e.cluster.ask == nil {
			return nil, errors.New("this node answers no questions")
		}
		out, err := e.cluster.ask(e.cluster.id, op, body)
		if err != nil {
			return nil, &cluster.LeaderError{Msg: err.Error()}
		}
		return out, nil
	}
	return e.cluster.mgr.AskLeader(ctx, op, body)
}

var errNoCluster = errors.New("this node was started without cluster addresses (--cluster-raft, --cluster-api)")

// ClusterStatus describes the cluster from this member.
func (e *Engine) ClusterStatus() any {
	type status struct {
		cluster.Status
		Enabled  bool                     `json:"enabled"`
		Applied  int64                    `json:"applied_index"`
		Override *confapply.LocalOverride `json:"override,omitempty"`
	}
	out := status{}
	if e.cluster.mgr == nil {
		if e.conf.store != nil {
			out.ModelIndex = e.conf.store.Current().Index()
		}
		return out
	}
	out.Status, out.Enabled = e.cluster.mgr.Status(), true
	if e.conf.apply != nil {
		out.Applied = e.conf.apply.Applied()
		if o, ok := e.conf.apply.CurrentOverride(); ok {
			out.Override = &o
		}
	}
	return out
}

// ClusterInit makes this node the first member of a new cluster.
func (e *Engine) ClusterInit(ctx context.Context) error {
	if e.cluster.mgr == nil {
		return errNoCluster
	}
	if p, pending := e.conf.apply.Pending(); pending {
		return errors.New("a change waits for confirmation (record " + itoa(p.Index) + "); settle it first")
	}
	if err := e.cluster.mgr.Init(ctx); err != nil {
		return err
	}
	e.joinApply()
	return nil
}

// ClusterJoin makes this node a member of an existing cluster.
func (e *Engine) ClusterJoin(ctx context.Context, token string) error {
	if e.cluster.mgr == nil {
		return errNoCluster
	}
	if err := e.cluster.mgr.Join(ctx, token); err != nil {
		return err
	}
	e.joinApply()
	return nil
}

// ClusterToken issues a join token.
func (e *Engine) ClusterToken(ttl time.Duration, voter bool) (string, error) {
	if e.cluster.mgr == nil {
		return "", errNoCluster
	}
	return e.cluster.mgr.NewToken(ttl, voter)
}

// ClusterMember changes a member: "remove", "promote", "demote".
func (e *Engine) ClusterMember(id, action string) error {
	mgr := e.cluster.mgr
	if mgr == nil {
		return errNoCluster
	}
	switch action {
	case "remove":
		return mgr.Remove(id)
	case "promote":
		return mgr.Promote(id)
	case "demote":
		return mgr.Demote(id)
	}
	return errors.New("unknown action " + action)
}

// ClusterMoveSignIns moves the cluster's sign-ins to the leader without
// waiting for every member (ADR 0051): for a member that will never be
// upgraded, or one not trusted to say what it runs.
func (e *Engine) ClusterMoveSignIns(ctx context.Context, actor string) error {
	err := errNoCluster
	if e.cluster.mgr != nil {
		err = e.cluster.mgr.MoveSignIns(ctx)
	}
	e.Audit(actor, "cluster_move_sign_ins", "{}", err)
	return err
}

// signInsAlert tells, on the leader, that the cluster's sign-ins wait for
// members of an older build (WARN), or that they moved (INFO).
func (e *Engine) signInsAlert(moved bool, heldBy []string) {
	sev, msg := events.SevInfo, "the cluster's sign-ins moved to its leader: every sign-in now counts on every member only when the leader checked it"
	if !moved {
		if len(heldBy) == 0 {
			return
		}
		sev, msg = events.SevWarn, fmt.Sprintf("the cluster keeps sign-ins the former way until %s runs this build: upgrade it, or move the sign-ins without it (testudo cluster move-sign-ins)", strings.Join(heldBy, ", "))
	}
	log.Printf("cluster: %s", msg)
	if e.bus == nil {
		return
	}
	e.bus.Publish(events.Event{Kind: events.KindAnomaly, Time: time.Now(), Source: "cluster",
		Payload: events.AnomalyPayload{Severity: string(sev), Message: msg}})
}

// ClusterTransfer hands leadership to another voter.
func (e *Engine) ClusterTransfer() error {
	if e.cluster.mgr == nil {
		return errNoCluster
	}
	return e.cluster.mgr.TransferLeadership()
}

// ClusterSnapshot writes the consensus state to a snapshot, for a backup.
func (e *Engine) ClusterSnapshot() error {
	if e.cluster.mgr == nil {
		return errNoCluster
	}
	return e.cluster.mgr.Snapshot()
}

// ClusterOverride puts a change into effect on this member only; see
// confapply.Engine.Override.
func (e *Engine) ClusterOverride(ctx context.Context, actor, reason string, ops []confstore.Op) (confapply.LocalOverride, error) {
	return e.conf.apply.Override(ctx, actor, reason, ops)
}

// ClusterResolveOverride ends the local override.
func (e *Engine) ClusterResolveOverride(ctx context.Context, actor string) (confapply.LocalOverride, error) {
	return e.conf.apply.ResolveOverride(ctx, actor)
}

// ClusterWritable reports whether a change made here can be decided: this
// node is not in a cluster, or it leads one. forward is true when another
// member leads and the request should go there.
func (e *Engine) ClusterWritable() (writable, forward bool) {
	mgr := e.cluster.mgr
	if mgr == nil || mgr.Node() == nil {
		return true, false
	}
	if mgr.Node().IsLeader() {
		return true, false
	}
	return false, true
}

// Version is the package version, stamped by the package build
// (scripts/build-deb.sh: -ldflags -X), which turns the toolchain's own
// revision stamp off.
var Version string

// buildID names this build for the other members: the package version
// when the build stamped one, else the revision it was built from where
// the toolchain recorded one.
func buildID() string {
	if Version != "" {
		return Version
	}
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return "unknown"
	}
	for _, s := range info.Settings {
		if s.Key == "vcs.revision" && len(s.Value) >= 12 {
			return s.Value[:12]
		}
	}
	if info.Main.Version != "" {
		return info.Main.Version
	}
	return "dev"
}

func itoa(n int64) string {
	if n == 0 {
		return "0"
	}
	var b [20]byte
	i := len(b)
	for ; n > 0; n /= 10 {
		i--
		b[i] = byte('0' + n%10)
	}
	return string(b[i:])
}

// repairEvery is how often a node outside a cluster checks for drift.
var repairEvery = 30 * time.Second

// repairLoop is the drift check of a node outside a cluster: every 30
// seconds each stage says whether what it applied still runs (a daemon
// that exited, an address or a route taken away), and the model is applied
// again when one does not. A member of a cluster does this in clusterLoop.
func (e *Engine) repairLoop(ctx context.Context) {
	tick := time.NewTicker(repairEvery)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
		if e.conf.apply == nil {
			continue
		}
		if what := e.conf.apply.Repair(ctx); what != "" {
			e.driftAlert(what)
		}
	}
}

// driftAlert says that the node ran something else than the model, and
// that it was put back.
func (e *Engine) driftAlert(what string) {
	log.Printf("config: this node had drifted from the model (%s); applied it again", what)
	if e.bus == nil {
		return
	}
	e.bus.Publish(events.Event{Kind: events.KindAnomaly, Time: time.Now(), Source: "config",
		Payload: events.AnomalyPayload{Severity: string(events.SevWarn),
			Message: "the node had drifted from the model and applied it again: " + what}})
}

// memberSecret decides what a member that does not lead may write to the
// replicated secret store (GHSA-7fc2-j2m6-3r6q, GHSA-fg3q-fv4j-xwrg, ADR
// 0051): sign-ins only in its own namespace (a cluster entry, written by
// the leader, it may only end), and nothing that decides who someone is
// or how they sign in.
func memberSecret(from, name string, exists, remove bool) bool {
	if kind := signins.Kind(name); kind != "" {
		tag, _, ok := signins.Parse(kind, name)
		return ok && (tag == signins.Tag(from) || (tag == "" && remove))
	}
	for _, p := range []string{"user-", "mfa-", "mobile-pair-", "mobile-login-", "setup-code"} {
		if strings.HasPrefix(name, p) {
			return false
		}
	}
	for _, p := range []string{"access-r-", "mobile-push-", "prefs-", "nac-enrol-", "ssh-hc-", "portal-voucher-used-", "lookups-"} {
		if strings.HasPrefix(name, p) {
			return true
		}
	}
	return !exists
}

// formerMemberSecret is the policy of the builds before ADR 0051, kept
// while one of them is still a member: a member creates any secret, and
// changes the ones of sign-ins and of its own work.
func formerMemberSecret(name string, exists bool) bool {
	if !exists {
		return true
	}
	for _, p := range []string{"session-", "access-t-", "access-g-", "access-r-", "mobile-pair-", "mobile-login-",
		"mobile-push-", "prefs-", "nac-enrol-", "ssh-hc-", "portal-voucher-used-", "lookups-"} {
		if strings.HasPrefix(name, p) {
			return true
		}
	}
	switch {
	case strings.HasPrefix(name, "user-") && (strings.HasSuffix(name, "-totp") || strings.HasSuffix(name, "-password")):
		return true
	case strings.HasPrefix(name, "mfa-") && strings.HasSuffix(name, "-totp"):
		return true
	}
	return false
}
