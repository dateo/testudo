package engine

import (
	"context"
	"encoding/json"
	"io"
	"net/netip"
	"time"

	"github.com/noahzmr/testudo/internal/aliasfeed"
	"github.com/noahzmr/testudo/internal/dnstap"
	"github.com/noahzmr/testudo/internal/intel"
	"github.com/noahzmr/testudo/internal/ips"
	"github.com/noahzmr/testudo/internal/model"
	"github.com/noahzmr/testudo/internal/storage"
)

// ExtDataStatus is what each store of external data says of its sources
// (ADR 0032, E1): the intel store, the alias feed and the IPS rule store.
func (e *Engine) ExtDataStatus() (map[string]intel.Status, map[string]aliasfeed.Status, map[string]ips.SourceStatus) {
	in := map[string]intel.Status{}
	if e.intel.store != nil {
		for _, s := range e.intel.store.Statuses() {
			in[s.ID] = s
		}
	}
	var feeds map[string]aliasfeed.Status
	if e.conf.feed != nil {
		feeds = e.conf.feed.StatusOf()
	}
	rules := map[string]ips.SourceStatus{}
	for _, s := range e.IPSRuleStatus() {
		rules[s.ID] = s
	}
	return in, feeds, rules
}

// ExtUpdates are a source's updates, newest first (ADR 0032, E3).
func (e *Engine) ExtUpdates(ctx context.Context, source string, limit int) ([]storage.ExtUpdate, error) {
	if e.store == nil {
		return nil, nil
	}
	return e.store.ExtUpdates(ctx, source, limit)
}

// ExtUpdate is one update with its changes.
func (e *Engine) ExtUpdate(ctx context.Context, id int64) (storage.ExtUpdate, error) {
	if e.store == nil {
		return storage.ExtUpdate{}, storage.ErrNoExtUpdate
	}
	return e.store.ExtUpdate(ctx, id)
}

// HeldBack is the version of an intel source the sanity bounds held back.
func (e *Engine) HeldBack(source string) (intel.Held, bool) {
	if e.intel.store == nil {
		return intel.Held{}, false
	}
	return e.intel.store.HeldBack(source)
}

// AcceptHeld makes a held-back version of a source its records, as actor
// decided; the decision is audited.
func (e *Engine) AcceptHeld(ctx context.Context, source, actor string) error {
	if e.intel.store == nil || e.conf.store == nil {
		return intel.ErrNothingHeld
	}
	o, ok := e.conf.store.Current().Get(model.KindIntelSource, source)
	if !ok {
		return intel.ErrNothingHeld
	}
	h, _ := e.intel.store.HeldBack(source)
	err := e.intel.store.AcceptHeld(toIntelSource(o.(*model.IntelSource)), actor)
	args, _ := json.Marshal(map[string]any{"source": source, "name": o.GetMeta().Name, "records": h.Records, "reason": h.Reason})
	e.Audit(actor, "extdata_accept_held", string(args), err)
	if err == nil {
		// The filter, DNS and IPS read the new records on the next pass.
		select {
		case e.intel.poke <- struct{}{}:
		default:
		}
	}
	return err
}

// AddressNames is what the resolver's answers of the last day said of an
// address: a reverse query's answer and the names clients resolved to it.
func (e *Engine) AddressNames(a netip.Addr) (dnstap.Seen, bool) {
	if e.answers == nil {
		return dnstap.Seen{}, false
	}
	return e.answers.Names().Of(a, time.Now())
}

// ExtEntries pages through an intel source's records (ADR 0032, E9).
func (e *Engine) ExtEntries(id, q, typ string, cursor, limit int) (intel.EntryPage, error) {
	if e.intel.store == nil {
		return intel.EntryPage{Next: -1}, intel.ErrNoRecords
	}
	return e.intel.store.Entries(id, q, intel.Type(typ), cursor, limit)
}

// ListElements is a URL table's current content.
func (e *Engine) ListElements(id string) []string {
	if e.conf.feed == nil {
		return nil
	}
	return e.conf.feed.Snapshot()[id]
}

// ExtExport writes an intel source's records in a format.
func (e *Engine) ExtExport(w io.Writer, id, name, format string) error {
	if e.intel.store == nil {
		return intel.ErrNoRecords
	}
	return e.intel.store.Export(w, id, name, format)
}
