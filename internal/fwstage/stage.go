// Package fwstage applies the nftables ruleset that internal/fwrender
// produces from the model: the policy and baseline, the rules, NAT, kernel
// load balancing, access grants. It loads the whole table in one nft
// transaction, checks that the kernel still holds what it loaded, and loads
// it again when something else changed it.
package fwstage

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"

	"github.com/dateo/testudo/internal/confstore"
	"github.com/dateo/testudo/internal/fwrender"
	"github.com/dateo/testudo/internal/model"
	"github.com/dateo/testudo/internal/netops"
)

// Runner loads and inspects rulesets. *netops.Writer implements it.
type Runner interface {
	WritesAllowed() bool
	NftCheck(ruleset string) error
	NftApply(ruleset string) error
	NftListTable(family, table string) ([]byte, error)
}

// Stage implements confapply.Stage.
type Stage struct {
	Runner Runner
	// ProtectedTCPPorts stay open on the input chain whatever the policy
	// says: SSH and the console, the ways back in.
	ProtectedTCPPorts []int
	// ClusterTCPPorts are those of them that are the cluster's own,
	// open from every zone whatever the policy's management zones.
	ClusterTCPPorts []int
	// Locate finds this node in the model; nil means only global objects.
	Locate func(*confstore.State) (siteID, nodeID string)
	// Elements returns the current content of run-time aliases by alias id.
	Elements func(*confstore.State) map[string][]string
	// Present reports whether a device exists (the flowtable names only
	// devices that do); nil takes every device.
	Present func(dev string) bool
	// BackendDown returns the backends of kernel-mode load balancing that
	// failed their health check.
	BackendDown func() map[string]bool
	// Dir keeps what the stage changed in the kernel besides the table, so
	// that it is undone after a restart too; empty keeps it in memory.
	Dir string

	mu      sync.Mutex
	frags   fwrender.Fragments
	loaded  bool   // the fragments are what the model wants, applied once
	applied string // the ruleset the kernel is believed to hold
	// held are the fragments behind applied, so a change of only the
	// run-time sets' content can be loaded into those sets alone.
	held *fwrender.Fragments
	// looseOff: this stage turned connection tracking's pickup of TCP
	// connections off for the SYN proxy.
	looseOff bool
	// accounting is set once connection accounting was switched on.
	accounting bool
	// carried is what each rule matched in the rulesets loaded before the
	// kernel's current one: a reload starts the kernel's counters at zero,
	// and a rule's count goes on across applies (ADR flow counters C4).
	carried       map[string]Counter
	carriedLoaded bool
}

func (s *Stage) Name() string { return "packet-filter" }

type artifact struct {
	Fragments fwrender.Fragments `json:"fragments"`
}

// Render builds the model's fragments. The result does not depend on the
// running side, so the same state always renders to the same artifact.
func (s *Stage) Render(st *confstore.State) ([]byte, error) {
	opt := fwrender.Options{ProtectedTCPPorts: s.ProtectedTCPPorts, ClusterTCPPorts: s.ClusterTCPPorts}
	if s.Locate != nil {
		opt.SiteID, opt.NodeID = s.Locate(st)
	}
	if s.Elements != nil {
		opt.Elements = s.Elements(st)
	}
	if s.BackendDown != nil {
		opt.BackendDown = s.BackendDown()
	}
	opt.Present = s.Present
	frags, err := fwrender.Build(st, opt)
	if err != nil {
		return nil, err
	}
	return json.MarshalIndent(artifact{Fragments: frags}, "", " ")
}

func decode(raw []byte) (artifact, error) {
	var a artifact
	err := json.Unmarshal(raw, &a)
	return a, err
}

// assemble is the ruleset; it removes the old firewall manager's tables in
// the same transaction.
func assemble(f fwrender.Fragments) string {
	return fwrender.Assemble(f, &fwrender.Running{DropLegacyTables: true})
}

// Check assembles the ruleset the change would produce and has nft validate
// it. Nothing is loaded.
func (s *Stage) Check(_ context.Context, raw []byte) error {
	a, err := decode(raw)
	if err != nil {
		return err
	}
	err = s.Runner.NftCheck(assemble(a.Fragments))
	if err != nil && !a.Fragments.HasPolicy && s.outOfReach(err) {
		return nil // nothing to enforce, and nothing to enforce it with
	}
	return err
}

// outOfReach reports whether err means this process cannot change the packet
// filter at all: no privileged side, or writes turned off. A model without
// a firewall policy asks nothing of the kernel, so such a node still takes
// the rest of the model.
func (s *Stage) outOfReach(err error) bool {
	if !s.Runner.WritesAllowed() || errors.Is(err, os.ErrPermission) {
		return true
	}
	m := strings.ToLower(err.Error())
	return strings.Contains(m, "operation not permitted") || strings.Contains(m, "permission denied")
}

// Apply loads the ruleset the artifact describes.
func (s *Stage) Apply(_ context.Context, raw []byte) error {
	a, err := decode(raw)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	prev, prevLoaded := s.frags, s.loaded
	s.frags, s.loaded = a.Fragments, true
	if err := s.loadLocked(); err != nil {
		if !a.Fragments.HasPolicy && s.outOfReach(err) {
			return nil
		}
		s.frags, s.loaded = prev, prevLoaded
		return err
	}
	return nil
}

// Refresh renders the model again and loads the result if it differs. It is
// for content that changes without a model change: the elements of run-time
// aliases. Nothing is committed and there is no confirmation window, because
// the rules are the same ones the operator already confirmed.
func (s *Stage) Refresh(st *confstore.State) error {
	raw, err := s.Render(st)
	if err != nil {
		return err
	}
	a, err := decode(raw)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	prev := s.frags
	s.frags = a.Fragments
	if err := s.loadLocked(); err != nil {
		s.frags = prev
		return err
	}
	return nil
}

// Healthy reports whether the kernel holds the ruleset that was loaded.
func (s *Stage) Healthy(context.Context) error {
	st, err := s.read()
	if err != nil {
		if !s.hasPolicy() && s.outOfReach(err) {
			return nil
		}
		return err
	}
	if !s.hasPolicy() && !s.Runner.WritesAllowed() {
		return nil // a table left behind is reported by the reconciler
	}
	if !s.hasPolicy() {
		// Without a firewall policy the model filters nothing; its table
		// only has the kernel track connections (fwrender.Assemble).
		if st.exists && !st.current {
			return errors.New("the kernel holds a table of Testudo that filters, although the model has no firewall policy")
		}
		return nil
	}
	if !st.current {
		return errors.New("the kernel does not hold the ruleset that was just loaded")
	}
	return nil
}

// Drift is what a reconcile found.
type Drift struct {
	// InSync: the kernel holds the ruleset the model wants.
	InSync bool `json:"in_sync"`
	// Reloaded: it did not, and the ruleset was loaded again.
	Reloaded bool   `json:"reloaded,omitempty"`
	Error    string `json:"error,omitempty"`
}

// Reconcile checks that the kernel still holds the model's ruleset and
// loads it again when it does not (a reboot, someone's nft flush). Before
// the first apply there is nothing to compare with.
func (s *Stage) Reconcile() Drift {
	s.mu.Lock()
	loaded := s.loaded
	s.mu.Unlock()
	if !loaded {
		return Drift{InSync: true}
	}
	st, err := s.read()
	if err != nil {
		return Drift{Error: err.Error()}
	}
	if (st.exists || s.hasPolicy()) && !st.current {
		if !s.Runner.WritesAllowed() {
			return Drift{Error: "the kernel's ruleset differs from the model's, and writes are disabled"}
		}
		s.mu.Lock()
		s.applied, s.held = "", nil
		err := s.loadLocked()
		s.mu.Unlock()
		if err != nil {
			return Drift{Error: "reloading the ruleset: " + err.Error()}
		}
		return Drift{InSync: true, Reloaded: true}
	}
	return Drift{InSync: true}
}

func (s *Stage) hasPolicy() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.frags.HasPolicy
}

// Status is the running packet filter as the UIs show it.
type Status struct {
	Loaded      bool   `json:"loaded"`
	HasPolicy   bool   `json:"has_policy"`
	DefaultDeny bool   `json:"default_deny"`
	InSync      bool   `json:"in_sync"`
	Error       string `json:"error,omitempty"`
}

// Status reads the kernel and says whether it holds the model's ruleset.
func (s *Stage) Status() Status {
	s.mu.Lock()
	out := Status{Loaded: s.loaded, HasPolicy: s.frags.HasPolicy, DefaultDeny: s.frags.Policy.DefaultDeny}
	s.mu.Unlock()
	st, err := s.read()
	switch {
	case err != nil:
		out.Error = err.Error()
	case !out.HasPolicy:
		out.InSync = !st.exists || st.current
	default:
		out.InSync = st.current
	}
	return out
}

// loadLocked loads the assembled ruleset unless the kernel already has it.
func (s *Stage) loadLocked() error {
	text := assemble(s.frags)
	if text == s.applied {
		return nil
	}
	if names := s.contentOnly(); len(names) > 0 {
		// Only lists changed: emptying and filling their sets in one
		// transaction is much faster than replacing a table that holds
		// hundreds of thousands of elements.
		if err := s.Runner.NftApply(fwrender.Elements(s.frags, names, true)); err == nil {
			s.applied, s.held = text, cloneFrags(s.frags)
			return nil
		}
		// The kernel's table is not what we believed: load it whole.
	}
	// The reload starts every counter at zero: what the rules matched so
	// far is kept first.
	prev, prevErr := s.kernelCounters()
	if err := s.Runner.NftApply(text); err != nil {
		return err
	}
	if prevErr == nil {
		s.carryLocked(prev)
	}
	s.applied, s.held = text, cloneFrags(s.frags)
	s.accountingLocked()
	return s.trackingLocked(s.frags.SynProxy())
}

// accountingKeys make the kernel count bytes and packets per connection
// and note when it began (ADR flow counters C1). Without them every
// counter of a connection is missing; Health and Doctor say so.
var accountingKeys = []string{"net/netfilter/nf_conntrack_acct", "net/netfilter/nf_conntrack_timestamp"}

// accountingLocked switches connection accounting on, once per process; a
// failure is logged, not fatal: the firewall works without it.
func (s *Stage) accountingLocked() {
	if s.accounting {
		return
	}
	sr, ok := s.Runner.(sysctlRunner)
	if !ok {
		return
	}
	for _, k := range accountingKeys {
		if err := sr.SetSysctl(k, "1"); err != nil {
			log.Printf("fwstage: connection accounting: %s: %v", k, err)
			return
		}
	}
	s.accounting = true
}

// sysctlRunner changes kernel settings. *netops.Writer implements it.
type sysctlRunner interface {
	SetSysctl(key, value string) error
}

const (
	looseKey    = "net/netfilter/nf_conntrack_tcp_loose"
	looseMarker = "tcp-loose-off"
)

// trackingLocked makes connection tracking refuse TCP connections it did
// not see begin while a rule uses the SYN proxy (the last packet of the
// handshake it answered must be invalid to reach it), and lets it pick
// them up again once none does, if it was this stage that stopped it.
func (s *Stage) trackingLocked(proxy bool) error {
	sr, ok := s.Runner.(sysctlRunner)
	if !ok {
		if proxy {
			return errors.New("the SYN proxy needs the privileged side to change connection tracking")
		}
		return nil
	}
	marker := ""
	if s.Dir != "" {
		marker = filepath.Join(s.Dir, looseMarker)
	}
	set := s.looseOff
	if marker != "" {
		_, err := os.Stat(marker)
		set = set || err == nil
	}
	switch {
	case proxy:
		if err := sr.SetSysctl(looseKey, "0"); err != nil {
			return fmt.Errorf("the SYN proxy: %w", err)
		}
		s.looseOff = true
		if marker != "" {
			_ = os.WriteFile(marker, nil, 0o600)
		}
	case set:
		if err := sr.SetSysctl(looseKey, "1"); err != nil {
			return err
		}
		s.looseOff = false
		if marker != "" {
			_ = os.Remove(marker)
		}
	}
	return nil
}

// contentOnly names the run-time sets whose content is all that differs
// from what was loaded, or nothing when more than that changed.
func (s *Stage) contentOnly() []string {
	h := s.held
	if h == nil || s.applied == "" || !s.frags.HasPolicy || fwrender.Generation(*h) != fwrender.Generation(s.frags) {
		return nil
	}
	var names []string
	for n, elems := range s.frags.Dynamic {
		if !slices.Equal(elems, h.Dynamic[n]) {
			names = append(names, n)
		}
	}
	for n := range h.Dynamic {
		if _, ok := s.frags.Dynamic[n]; !ok {
			return nil // a set went: the table changed
		}
	}
	return names
}

func cloneFrags(f fwrender.Fragments) *fwrender.Fragments {
	c := f
	c.Dynamic = make(map[string][]string, len(f.Dynamic))
	for k, v := range f.Dynamic {
		c.Dynamic[k] = slices.Clone(v)
	}
	return &c
}

// Counter is the traffic one object has matched.
type Counter struct {
	Packets uint64 `json:"packets"`
	Bytes   uint64 `json:"bytes"`
}

type kernelRule struct {
	chain   string
	handle  uint64
	comment string
	Counter
	hasCounter bool
}

type kernelState struct {
	exists   bool
	current  bool // the generation marker matches what was loaded
	policies map[string]string
	rules    []kernelRule
}

var genRe = regexp.MustCompile(`^gen_[0-9a-f]{16}$`)

// read lists the table and decodes the generation marker and the counters.
func (s *Stage) read() (kernelState, error) {
	st := kernelState{policies: map[string]string{}}
	raw, err := s.Runner.NftListTable("inet", fwrender.Table)
	if errors.Is(err, netops.ErrNftTableMissing) {
		s.forget()
		return st, nil
	}
	if err != nil {
		return st, err
	}
	var doc struct {
		Nftables []struct {
			Chain *struct {
				Name   string `json:"name"`
				Policy string `json:"policy"`
			} `json:"chain"`
			Set *struct {
				Name string `json:"name"`
			} `json:"set"`
			Rule *struct {
				Chain   string            `json:"chain"`
				Handle  uint64            `json:"handle"`
				Comment string            `json:"comment"`
				Expr    []json.RawMessage `json:"expr"`
			} `json:"rule"`
		} `json:"nftables"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		return st, fmt.Errorf("decode nft listing: %w", err)
	}
	st.exists = true
	s.mu.Lock()
	want := fwrender.Generation(s.frags)
	s.mu.Unlock()
	for _, o := range doc.Nftables {
		switch {
		case o.Chain != nil && o.Chain.Policy != "":
			st.policies[o.Chain.Name] = o.Chain.Policy
		case o.Set != nil && genRe.MatchString(o.Set.Name):
			st.current = o.Set.Name == want
		case o.Rule != nil:
			r := kernelRule{chain: o.Rule.Chain, handle: o.Rule.Handle, comment: o.Rule.Comment}
			for _, e := range o.Rule.Expr {
				var c struct {
					Counter *Counter `json:"counter"`
				}
				if json.Unmarshal(e, &c) == nil && c.Counter != nil {
					r.Counter, r.hasCounter = *c.Counter, true
				}
			}
			st.rules = append(st.rules, r)
		}
	}
	if !st.current {
		s.forget()
	}
	return st, nil
}

// forget makes the next load unconditional: the kernel no longer holds what
// was loaded last.
func (s *Stage) forget() {
	s.mu.Lock()
	s.applied, s.held = "", nil
	s.mu.Unlock()
}

// LineCounter is what one rule of the kernel's table has matched.
type LineCounter struct {
	Comment string `json:"comment"`
	Counter
	HasCounter bool `json:"has_counter"`
}

// Lines returns the rules of the kernel's table per chain, in their order,
// with their counters, and whether the kernel holds exactly the ruleset
// loaded last: only then does the n-th rule of a chain belong to the n-th
// line of the rendered text (fwrender.ParseListing).
func (s *Stage) Lines() (map[string][]LineCounter, bool, error) {
	st, err := s.read()
	if err != nil {
		return nil, false, err
	}
	out := map[string][]LineCounter{}
	for _, r := range st.rules {
		out[r.chain] = append(out[r.chain], LineCounter{Comment: r.comment, Counter: r.Counter, HasCounter: r.hasCounter})
	}
	return out, st.exists && st.current, nil
}

var uuidRe = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

// Counters returns what each model object has matched, by object id, since
// it was first applied: the kernel's counters plus what earlier rulesets
// counted. A model rule can be several kernel rules; their counters are
// added up.
func (s *Stage) Counters() (map[string]Counter, error) {
	st, err := s.read()
	if err != nil {
		return nil, err
	}
	out := byObject(st.rules)
	s.mu.Lock()
	s.loadCarriedLocked()
	for id, c := range s.carried {
		o := out[id]
		o.Packets += c.Packets
		o.Bytes += c.Bytes
		out[id] = o
	}
	s.mu.Unlock()
	return out, nil
}

// byObject adds the kernel rules' counters up per model object.
func byObject(rules []kernelRule) map[string]Counter {
	out := map[string]Counter{}
	for _, r := range rules {
		// The SYN proxy's lines count for their rule: the connection
		// attempts it answers never reach the rule's own line.
		id := strings.TrimPrefix(r.comment, "synproxy:")
		if uuidRe.MatchString(id) {
			c := out[id]
			c.Packets += r.Packets
			c.Bytes += r.Bytes
			out[id] = c
		}
	}
	return out
}

// kernelCounters reads the kernel's table's counters per model object,
// without the stage's lock (it runs under it, before a reload).
func (s *Stage) kernelCounters() (map[string]Counter, error) {
	raw, err := s.Runner.NftListTable("inet", fwrender.Table)
	if err != nil {
		return nil, err
	}
	var doc struct {
		Nftables []struct {
			Rule *struct {
				Comment string            `json:"comment"`
				Expr    []json.RawMessage `json:"expr"`
			} `json:"rule"`
		} `json:"nftables"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		return nil, err
	}
	var rules []kernelRule
	for _, o := range doc.Nftables {
		if o.Rule == nil {
			continue
		}
		r := kernelRule{comment: o.Rule.Comment}
		for _, e := range o.Rule.Expr {
			var c struct {
				Counter *Counter `json:"counter"`
			}
			if json.Unmarshal(e, &c) == nil && c.Counter != nil {
				r.Counter = *c.Counter
			}
		}
		rules = append(rules, r)
	}
	return byObject(rules), nil
}

const carriedFile = "rule-counters.json"

// loadCarriedLocked reads the carried counters once (they outlive a
// restart: the next load would otherwise start the rules at zero again).
func (s *Stage) loadCarriedLocked() {
	if s.carriedLoaded {
		return
	}
	s.carriedLoaded = true
	if s.carried == nil {
		s.carried = map[string]Counter{}
	}
	if s.Dir == "" {
		return
	}
	if b, err := os.ReadFile(filepath.Join(s.Dir, carriedFile)); err == nil {
		_ = json.Unmarshal(b, &s.carried)
	}
}

// carryLocked adds what the replaced ruleset counted to the carried totals
// and keeps them on disk.
func (s *Stage) carryLocked(prev map[string]Counter) {
	s.loadCarriedLocked()
	for id, c := range prev {
		o := s.carried[id]
		o.Packets += c.Packets
		o.Bytes += c.Bytes
		s.carried[id] = o
	}
	if s.Dir != "" {
		if b, err := json.Marshal(s.carried); err == nil {
			_ = os.WriteFile(filepath.Join(s.Dir, carriedFile), b, 0o600)
		}
	}
}

// Kinds are the kinds of the model Render reads (ADR 0013).
func (s *Stage) Kinds() []model.Kind {
	return []model.Kind{
		model.KindAccessGrant,
		model.KindAccessPolicy,
		model.KindAccessResource,
		model.KindAlias,
		model.KindCaptivePortal,
		model.KindDHCPv6Client,
		model.KindFilterRule,
		model.KindFirewallPolicy,
		model.KindGeoRegion,
		model.KindGroup,
		model.KindHolidayCalendar,
		model.KindHost,
		model.KindHostGroup,
		model.KindInterface,
		model.KindIPsecTunnel,
		model.KindIPSPolicy,
		model.KindLBBackendPool,
		model.KindLBService,
		model.KindNATRule,
		model.KindService,
		model.KindServiceGroup,
		model.KindUser,
		model.KindWGPeer,
		model.KindWGTunnel,
		model.KindZone,
	}
}
