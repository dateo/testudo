// Package spirectl keeps a SPIRE server's registration entries in step
// with the model (docs/decisions/0053-spiffe-registration-from-the-model.md):
// it derives the entries the model asks for, compares them with what the
// server holds, and creates, updates and deletes until they agree. The
// server is Testudo's: an entry the model does not explain is drift and
// goes. Build and Diff are pure; Server is the slice of SPIRE's Entry API
// the controller uses.
package spirectl

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/spiffe/go-spiffe/v2/spiffeid"

	"github.com/dateo/testudo/internal/spiffeids"
)

// Entry is the controller's view of a registration entry.
type Entry struct {
	ID        string
	SPIFFEID  spiffeid.ID
	ParentID  spiffeid.ID
	Selectors []Selector
	X509TTL   time.Duration
	JWTTTL    time.Duration
	DNSNames  []string
	Hint      string
}

// Selector is one workload selector, such as unix uid:0.
type Selector struct{ Type, Value string }

func (s Selector) String() string { return s.Type + ":" + s.Value }

// Node is a member whose components get entries.
type Node struct {
	ID string // the cluster_node's UUID
}

// Desired is everything the model says the server must hold.
type Desired struct {
	Entries map[string]Entry // by entry ID
}

// Plan is what one reconcile round changes.
type Plan struct {
	Create, Update []Entry
	Delete         []string
}

// Empty reports whether the plan changes nothing.
func (p Plan) Empty() bool { return len(p.Create)+len(p.Update)+len(p.Delete) == 0 }

// EntryPrefix starts every entry ID Testudo sets.
const EntryPrefix = "testudo-"

// EntryID is the entry ID of one model object on one node: the same on
// every leader, so that reconciling is idempotent across failovers.
// kind is four letters naming what the entry is for.
func EntryID(kind, objectID, nodeID string) string {
	sum := sha256.Sum256([]byte(objectID + "/" + nodeID))
	return EntryPrefix + kind + "-" + hex.EncodeToString(sum[:8])
}

// The path and unit of Testudo's engine, as the unix and systemd
// workload attestors see them.
const (
	CoreBinary = "/usr/bin/testudo"
	CoreUnit   = "testudo.service"
)

// CoreSelectors attest Testudo's engine: its unit, root, and its binary.
// The path tells it apart from Traefik, which runs in the same unit
// (docs/decisions/0051-spiffe-spire-design.md §3.3).
func CoreSelectors() []Selector {
	return []Selector{{"systemd", "id:" + CoreUnit}, {"unix", "uid:0"}, {"unix", "path:" + CoreBinary}}
}

// Build derives the entries of Testudo's own components on every node.
// core overrides the engine's selectors (tests run it from elsewhere);
// nil is CoreSelectors.
func Build(td spiffeid.TrustDomain, nodes []Node, componentTTL time.Duration, core []Selector) (Desired, error) {
	if core == nil {
		core = CoreSelectors()
	}
	d := Desired{Entries: map[string]Entry{}}
	for _, n := range nodes {
		id, err := spiffeids.NodeComponent(td, n.ID, spiffeids.Core)
		if err != nil {
			return Desired{}, err
		}
		parent, err := spiffeids.NodeAgent(td, n.ID)
		if err != nil {
			return Desired{}, err
		}
		e := Entry{ID: EntryID("c0re", "core", n.ID), SPIFFEID: id, ParentID: parent,
			Selectors: slices.Clone(core), X509TTL: componentTTL, JWTTTL: 5 * time.Minute, Hint: "core"}
		d.Entries[e.ID] = e.normal()
	}
	return d, nil
}

// normal sorts what has no order, so that equal entries compare equal.
func (e Entry) normal() Entry {
	e.Selectors = slices.Clone(e.Selectors)
	slices.SortFunc(e.Selectors, func(a, b Selector) int { return strings.Compare(a.String(), b.String()) })
	e.Selectors = slices.Compact(e.Selectors)
	e.DNSNames = slices.Clone(e.DNSNames)
	slices.Sort(e.DNSNames)
	return e
}

// same reports whether the server's entry already is the desired one, in
// every field Testudo sets.
func same(want, have Entry) bool {
	w, h := want.normal(), have.normal()
	return w.SPIFFEID == h.SPIFFEID && w.ParentID == h.ParentID &&
		slices.Equal(w.Selectors, h.Selectors) && w.X509TTL == h.X509TTL && w.JWTTTL == h.JWTTTL &&
		slices.Equal(w.DNSNames, h.DNSNames) && w.Hint == h.Hint
}

// Diff compares the desired entries with the server's: what is missing is
// created, what differs is updated, and what the model does not explain
// is deleted.
func Diff(want Desired, have []Entry) Plan {
	var p Plan
	seen := map[string]bool{}
	for _, h := range have {
		seen[h.ID] = true
		w, ok := want.Entries[h.ID]
		switch {
		case !ok:
			p.Delete = append(p.Delete, h.ID)
		case !same(w, h):
			p.Update = append(p.Update, w)
		}
	}
	for id, w := range want.Entries {
		if !seen[id] {
			p.Create = append(p.Create, w)
		}
	}
	slices.SortFunc(p.Create, func(a, b Entry) int { return strings.Compare(a.ID, b.ID) })
	slices.SortFunc(p.Update, func(a, b Entry) int { return strings.Compare(a.ID, b.ID) })
	slices.Sort(p.Delete)
	return p
}

// String says what a plan does, for the log.
func (p Plan) String() string {
	return fmt.Sprintf("%d to create, %d to update, %d to delete", len(p.Create), len(p.Update), len(p.Delete))
}
