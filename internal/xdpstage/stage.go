// Package xdpstage applies the model's early-drop filter: the networks of
// its aliases, run-time content included, are dropped in the driver of its
// interfaces by the privileged side's XDP program.
package xdpstage

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"sort"
	"strings"
	"sync"

	"github.com/noahzmr/testudo/internal/confstore"
	"github.com/noahzmr/testudo/internal/fwrender"
	"github.com/noahzmr/testudo/internal/model"
	"github.com/noahzmr/testudo/internal/netops"
	"github.com/noahzmr/testudo/internal/xdp"
)

// Runner is the privileged side. *netops.Writer implements it.
type Runner interface {
	SyncXDP(spec netops.XDPSpec) error
	XDPStatus() (xdp.Status, error)
}

// Stage implements confapply.Stage.
type Stage struct {
	Runner Runner
	Locate func(*confstore.State) (siteID, nodeID string)
	// Elements returns the run-time content of aliases, as the packet
	// filter has it.
	Elements func(*confstore.State) map[string][]string
	// State is the model Apply resolves the aliases against: the store's
	// current state, which holds the change being applied.
	State func() *confstore.State
	// Lists, when set, resolves the aliases of external data (intel,
	// GeoIP, URL tables) into named lists, one per selector, so that the
	// drops are counted per data object (ADR 0032, E7); the aliases it
	// leaves out are dropped without a name.
	Lists func(st *confstore.State, aliases []string) (lists []netops.XDPList, rest []string)

	mu      sync.Mutex
	applied *artifact
}

func (s *Stage) Name() string { return "xdp" }

// artifact names what the filter drops; the networks themselves are
// resolved when it is applied, so a list of a million networks is not
// part of the configuration's history.
type artifact struct {
	Interfaces []xdp.Iface `json:"interfaces,omitempty"`
	Aliases    []string    `json:"aliases,omitempty"`
	SiteID     string      `json:"site,omitempty"`
	NodeID     string      `json:"node,omitempty"`
	// Static is a hash of the aliases' own entries, so that a change of
	// them is a change of the stage.
	Static string `json:"static,omitempty"`
	// Ports and SourcePorts (tcp/N, udp/N-M) and SYNRate: the node's
	// filters work together, in one program on all their interfaces.
	Ports       []string `json:"ports,omitempty"`
	SourcePorts []string `json:"source_ports,omitempty"`
	SYNRate     uint32   `json:"syn_rate,omitempty"`
}

// Render picks the node's filters.
func (s *Stage) Render(st *confstore.State) ([]byte, error) {
	var site, node string
	if s.Locate != nil {
		site, node = s.Locate(st)
	}
	a := artifact{SiteID: site, NodeID: node}
	ifaces := map[string]string{}
	var errs []error
	for _, o := range st.List(model.KindXDPFilter) {
		if !model.AppliesTo(o, site, node) {
			continue
		}
		eff, _, err := model.Effective(o, site, node)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		f := eff.(*model.XDPFilter)
		if !f.Enabled {
			continue
		}
		for _, ref := range f.Interfaces {
			i := st.Device(ref.ID, site, node)
			if m, ok := ifaces[i]; ok && m != f.Mode {
				errs = append(errs, fmt.Errorf("early drop on %s in two modes", i))
			}
			ifaces[i] = f.Mode
		}
		if len(f.Aliases) == 0 && len(f.TCPPorts) == 0 && len(f.UDPPorts) == 0 && len(f.UDPSourcePorts) == 0 && f.SYNRate == 0 {
			errs = append(errs, fmt.Errorf("early drop %s drops nothing: give it aliases or ports or a rate", f.Name))
		}
		for _, r := range f.Aliases {
			a.Aliases = append(a.Aliases, r.ID)
		}
		for _, l := range []struct {
			proto string
			in    []string
			out   *[]string
		}{{"tcp", f.TCPPorts, &a.Ports}, {"udp", f.UDPPorts, &a.Ports}, {"udp", f.UDPSourcePorts, &a.SourcePorts}} {
			for _, p := range l.in {
				*l.out = append(*l.out, l.proto+"/"+p)
			}
		}
		// The strictest rate of the node's filters.
		if r := uint32(f.SYNRate); r > 0 && (a.SYNRate == 0 || r < a.SYNRate) {
			a.SYNRate = r
		}
	}
	sort.Strings(a.Ports)
	a.Ports = slices.Compact(a.Ports)
	sort.Strings(a.SourcePorts)
	a.SourcePorts = slices.Compact(a.SourcePorts)
	for _, p := range append(slices.Clone(a.Ports), a.SourcePorts...) {
		if _, err := xdp.ParsePort(p); err != nil {
			errs = append(errs, err)
		}
	}
	for name, mode := range ifaces {
		a.Interfaces = append(a.Interfaces, xdp.Iface{Name: name, Mode: mode})
	}
	sort.Slice(a.Interfaces, func(i, j int) bool { return a.Interfaces[i].Name < a.Interfaces[j].Name })
	sort.Strings(a.Aliases)
	a.Aliases = slices.Compact(a.Aliases)
	if len(a.Interfaces) > 0 {
		// The aliases must resolve; a missing one stops the apply.
		nets, err := fwrender.AliasNetworks(st, fwrender.Options{SiteID: site, NodeID: node}, a.Aliases)
		if err != nil {
			errs = append(errs, err)
		}
		sum := sha256.Sum256([]byte(strings.Join(nets, "\n")))
		a.Static = hex.EncodeToString(sum[:8])
	}
	if err := errors.Join(errs...); err != nil {
		return nil, err
	}
	return json.MarshalIndent(a, "", " ")
}

func decode(raw []byte) (artifact, error) {
	var a artifact
	err := json.Unmarshal(raw, &a)
	return a, err
}

func (s *Stage) spec(st *confstore.State, a artifact) (netops.XDPSpec, error) {
	spec := netops.XDPSpec{Interfaces: a.Interfaces, Ports: a.Ports, SourcePorts: a.SourcePorts, SYNRate: a.SYNRate}
	if len(a.Interfaces) == 0 {
		return spec, nil
	}
	opt := fwrender.Options{SiteID: a.SiteID, NodeID: a.NodeID}
	if s.Elements != nil {
		opt.Elements = s.Elements(st)
	}
	aliases := a.Aliases
	if s.Lists != nil {
		spec.Lists, aliases = s.Lists(st, aliases)
	}
	nets, err := fwrender.AliasNetworks(st, opt, aliases)
	spec.Networks = nets
	return spec, err
}

// Check needs the privileged side when the filter runs.
func (s *Stage) Check(_ context.Context, raw []byte) error {
	a, err := decode(raw)
	if err != nil || len(a.Interfaces) == 0 {
		return err
	}
	if s.Runner == nil {
		return errors.New("early drop is not available on this node (no network privileges)")
	}
	return nil
}

// Apply has the privileged side run the filter, or release it.
func (s *Stage) Apply(_ context.Context, raw []byte) error {
	a, err := decode(raw)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(a.Interfaces) == 0 && (s.applied == nil || len(s.applied.Interfaces) == 0) {
		s.applied = &a
		return nil
	}
	if s.Runner == nil {
		return errors.New("early drop is not available on this node (no network privileges)")
	}
	return s.syncLocked(a, nil)
}

func (s *Stage) syncLocked(a artifact, st *confstore.State) error {
	if st == nil {
		st = s.state()
	}
	spec, err := s.spec(st, a)
	if err != nil {
		return err
	}
	if err := s.Runner.SyncXDP(spec); err != nil {
		return err
	}
	s.applied = &a
	return nil
}

func (s *Stage) state() *confstore.State {
	if s.State != nil {
		return s.State()
	}
	return nil
}

// Refresh loads the aliases' current content into the filter.
func (s *Stage) Refresh(st *confstore.State) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.applied == nil || len(s.applied.Interfaces) == 0 || s.Runner == nil {
		return nil
	}
	return s.syncLocked(*s.applied, st)
}

// Healthy reports whether the filter runs on every interface it should.
func (s *Stage) Healthy(context.Context) error {
	s.mu.Lock()
	a := s.applied
	s.mu.Unlock()
	if a == nil || len(a.Interfaces) == 0 {
		return nil
	}
	st, err := s.Runner.XDPStatus()
	if err != nil {
		return err
	}
	var missing []string
	for _, i := range a.Interfaces {
		if st.Interfaces[i.Name] == "" {
			missing = append(missing, i.Name)
		}
	}
	if len(missing) > 0 {
		return fmt.Errorf("early drop does not run on %v", missing)
	}
	return nil
}

// Status reports what the filter does, or nothing without one.
func (s *Stage) Status() (xdp.Status, bool) {
	s.mu.Lock()
	a := s.applied
	s.mu.Unlock()
	if a == nil || len(a.Interfaces) == 0 || s.Runner == nil {
		return xdp.Status{}, false
	}
	st, err := s.Runner.XDPStatus()
	return st, err == nil
}

// Kinds are the kinds of the model Render reads (ADR 0013).
func (s *Stage) Kinds() []model.Kind {
	return []model.Kind{
		model.KindAlias,
		model.KindXDPFilter,
	}
}
