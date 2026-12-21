package engine

import (
	"context"
	"errors"
	"fmt"
	"github.com/dateo/testudo/internal/fwrender"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/dateo/testudo/internal/confstore"
	"github.com/dateo/testudo/internal/events"
	"github.com/dateo/testudo/internal/flows"
	"github.com/dateo/testudo/internal/intel"
	"github.com/dateo/testudo/internal/jobs"
	"github.com/dateo/testudo/internal/model"
)

// Network intelligence: the model's sources are fetched into the node's
// store at their own pace (a cluster member copies its leader's records),
// and the packet filter, the flow view and the alerts read the store.

type intelState struct {
	store *intel.Store
	// poke wakes the loop after records changed outside it (an upload).
	poke chan struct{}

	mu   sync.Mutex
	seen map[string]time.Time // threat alerts raised, by address and list
}

// Intel is the node's intelligence store, or nil without a model.
func (e *Engine) Intel() *intel.Store { return e.intel.store }

// IntelIndex is the current view of the records, or nil.
func (e *Engine) IntelIndex() *intel.Index {
	if e.intel.store == nil {
		return nil
	}
	return e.intel.store.Index()
}

// toIntelSource is the store's view of a model source.
func toIntelSource(s *model.IntelSource) intel.Source {
	src := intel.Source{ID: s.ID, Name: s.Name, Importer: s.Importer, URL: s.URL, Token: s.Token, Priority: s.Priority,
		License: s.License, Defaults: intel.Attrs{Category: intel.Category(s.Category), Service: s.Service,
			Confidence: uint8(s.Confidence)}}
	src.Refresh, _ = time.ParseDuration(s.Refresh)
	src.Transport, src.Entries = s.Transport, s.Entries
	src.Options = intel.Options{ValueType: intel.Type(s.ValueType), Column: s.ValueColumn, CategoryColumn: s.CategoryColumn,
		TagsColumn: s.TagsColumn, Delimiter: s.Delimiter, Header: s.SkipHeader, Path: s.JSONPath}
	return src
}

// PreviewIntel reads an unsaved source once, from content when given:
// what it would bring, what it could not read and why, what it shares
// with the sources here. Nothing is kept.
func (e *Engine) PreviewIntel(ctx context.Context, m *model.IntelSource, content io.Reader) (intel.Preview, error) {
	if e.intel.store == nil || e.conf.store == nil {
		return intel.Preview{}, errors.New("intel: this node keeps no intelligence")
	}
	src := toIntelSource(m)
	if src.ID == "" {
		src.ID = "preview"
	}
	if m.Credential.ID != "" {
		tok, auth, err := e.credentialAuth(e.conf.store.Current(), m.Credential)
		if err != nil {
			return intel.Preview{}, err
		}
		src.Token, src.Auth = tok, auth
	}
	ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	return e.intel.store.Preview(ctx, src, content), nil
}

func intelSources(st *confstore.State) []intel.Source {
	var out []intel.Source
	for _, o := range st.List(model.KindIntelSource) {
		s := o.(*model.IntelSource)
		if !s.Enabled {
			continue
		}
		out = append(out, toIntelSource(s))
	}
	return out
}

func (e *Engine) openIntel(dir string) {
	s := intel.NewStore(dir)
	// Downloads resolve through the node's own setting (ADR 0015) and
	// each one is a job in the activity centre (ADR 0012).
	s.Client.Transport = e.outboundTransport()
	s.Around = func(ctx context.Context, src intel.Source, fn func(context.Context) (string, error)) error {
		j := e.jobs.Start(ctx, jobs.Spec{Kind: "intel-fetch", Title: "Fetch " + src.Name, Actor: "system", Area: "firewall", Cancellable: true},
			func(ctx context.Context, h *jobs.Handle) (jobs.Result, error) {
				h.Progress(0, 0, "", "downloading")
				sum, err := fn(ctx)
				return jobs.Result{Summary: sum, Link: "#/intel-sources?open=" + src.ID}, err
			})
		done, err := e.jobs.Wait(ctx, j.ID)
		switch {
		case err != nil:
			// A job outlives the context that started it. The store must
			// not write once the engine stops: stop the download and wait
			// until it has.
			_, _ = e.jobs.Cancel(j.ID)
			wctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			_, _ = e.jobs.Wait(wctx, j.ID)
			cancel()
			return err
		case done.State == jobs.Cancelled:
			return errors.New("intel: the download was stopped")
		case done.State == jobs.Failed:
			return errors.New(done.Error)
		}
		return nil
	}
	// Every update that read a version goes into the history (ADR 0032,
	// E3), kept 90 days.
	var pruned time.Time
	s.OnUpdate = func(u intel.Update) {
		if e.store == nil {
			return
		}
		ctx := context.Background()
		if _, err := e.store.SaveExtUpdate(ctx, u); err != nil {
			log.Printf("intel: history of %s: %v", u.Name, err)
		}
		if time.Since(pruned) > time.Hour {
			pruned = time.Now()
			_ = e.store.PruneExtData(ctx, pruned)
		}
	}
	s.Fetch = func(ctx context.Context, src intel.Source, st intel.Status) (io.ReadCloser, string, error) {
		rc, sha, fromSource, err := e.leaderCopy(ctx, "/cluster/v1/intel/"+src.ID, st.SHA256)
		if fromSource {
			return nil, "", intel.ErrFromSource
		}
		if err != nil {
			return nil, "", fmt.Errorf("intel: %w", err)
		}
		return rc, sha, nil
	}
	e.intel.store = s
	e.intel.poke = make(chan struct{}, 1)
}

// UploadIntel takes a file sent to an upload source: its records replace
// the source's, and what reads them is told.
func (e *Engine) UploadIntel(id string, r io.Reader) (intel.Status, error) {
	if e.intel.store == nil || e.conf.store == nil {
		return intel.Status{}, errors.New("intel: this node keeps no intelligence")
	}
	for _, src := range e.sourcesWithCredentials(e.conf.store.Current()) {
		if src.ID != id {
			continue
		}
		if src.Transport != "upload" {
			return intel.Status{}, errors.New("intel: this source is fetched, not uploaded to; set From to upload")
		}
		st, err := e.intel.store.Upload(src, r)
		if err == nil {
			select {
			case e.intel.poke <- struct{}{}:
			default:
			}
		}
		return st, err
	}
	return intel.Status{}, errors.New("intel: no enabled source with that ID")
}

// leaderCopy asks the cluster's leader for its copy of a source, by
// hash: a nil reader when this member's (sha) is current. fromSource
// says there is nobody to ask: no cluster, or this member leads.
func (e *Engine) leaderCopy(ctx context.Context, path, sha string) (rc io.ReadCloser, etag string, fromSource bool, err error) {
	mgr := e.cluster.mgr
	if mgr == nil || !mgr.Member() {
		return nil, "", true, nil
	}
	h := http.Header{}
	if sha != "" {
		h.Set("If-None-Match", `"`+sha+`"`)
	}
	res, ok, err := mgr.LeaderGet(ctx, path, h)
	if !ok {
		return nil, "", true, nil
	}
	if err != nil {
		return nil, "", false, fmt.Errorf("the leader: %w", err)
	}
	switch res.StatusCode {
	case http.StatusNotModified:
		res.Body.Close()
		return nil, "", false, nil
	case http.StatusOK:
		return res.Body, strings.Trim(res.Header.Get("ETag"), `"`), false, nil
	}
	res.Body.Close()
	return nil, "", false, fmt.Errorf("the leader answered %s", res.Status)
}

// blockedDomains are the domains the records list in the categories, for
// the resolver's filtering.
func (e *Engine) blockedDomains(categories []string, minConfidence int) []string {
	x := e.IntelIndex()
	if x == nil {
		return nil
	}
	var filters []intel.Filter
	for _, c := range categories {
		filters = append(filters, intel.Filter{Category: intel.Category(c), MinConfidence: uint8(minConfidence)})
	}
	return x.Domains(filters)
}

// usesIntel reports whether the packet filter reads the store.
func usesIntel(st *confstore.State) bool {
	for _, o := range st.List(model.KindAlias) {
		if t := o.(*model.Alias).Type; t == "intel" || t == "geoip" {
			return true
		}
	}
	// A rule's locations read the country and AS data too (ADR P3).
	for _, o := range st.List(model.KindFilterRule) {
		if r := o.(*model.FilterRule); r.Enabled && (!r.FromLocations.Empty() || !r.ToLocations.Empty()) {
			return true
		}
	}
	return false
}

// intelElements fills the intel aliases, and the GeoIP aliases when a
// country source has records.
func (e *Engine) intelElements(st *confstore.State, out map[string][]string) {
	x := e.IntelIndex()
	if x == nil {
		return
	}
	// The location sets of the rules (ADR P3): their countries and
	// autonomous systems, from the default country and AS data.
	site, node := e.locate(st)
	// The network kinds rules leave out (ADR 0032, E10): the kind's AS
	// ranges from the enrichment; cloud also the providers' published
	// ranges.
	for _, k := range fwrender.NetworkKindsUsed(st, site, node) {
		var en *intel.Enrichment
		if s := e.Intel(); s != nil {
			en = s.Enrichment()
		}
		nets := en.KindNetworks(intel.NetKind(k))
		if k == string(intel.KindCloud) {
			nets = append(nets, x.Networks(intel.CloudServices)...)
		}
		elems := make([]string, 0, len(nets))
		for _, p := range nets {
			elems = append(elems, p.String())
		}
		out[fwrender.NetworkKindKey(k)] = elems
	}
	for key, sel := range fwrender.LocationSelections(st, site, node) {
		var filters []intel.Filter
		for _, c := range sel.Countries {
			filters = append(filters, intel.Filter{Country: c})
		}
		for _, a := range sel.ASNs {
			if n, err := strconv.ParseUint(strings.TrimPrefix(a, "AS"), 10, 32); err == nil {
				filters = append(filters, intel.Filter{ASN: uint32(n)})
			}
		}
		nets := x.Networks(filters)
		elems := make([]string, 0, len(nets))
		for _, p := range nets {
			elems = append(elems, p.String())
		}
		out[key] = elems
	}
	geo := x.HasKind(intel.KindGeo)
	for _, o := range st.List(model.KindAlias) {
		a := o.(*model.Alias)
		var filters []intel.Filter
		switch {
		case a.Type == "intel":
			for _, entry := range a.Entries {
				if f, err := intel.ParseSelector(entry); err == nil {
					filters = append(filters, f)
				}
			}
		case a.Type == "geoip" && geo:
			for _, c := range a.Entries {
				filters = append(filters, intel.Filter{Country: strings.ToUpper(strings.TrimSpace(c))})
			}
		default:
			continue
		}
		nets := x.Networks(filters)
		elems := make([]string, 0, len(nets))
		for _, p := range nets {
			elems = append(elems, p.String())
		}
		out[a.ID] = elems
	}
}

// startIntel follows the model's sources: they are asked when due and
// at once when the model changes them, and the ruleset is loaded again
// when records a rule reads changed.
func (e *Engine) startIntel(ctx context.Context) {
	if e.conf.store == nil || e.intel.store == nil {
		return
	}
	changes, cancel := e.conf.store.Subscribe(16)
	e.wg.Add(1)
	go func() {
		defer e.wg.Done()
		defer cancel()
		tick := time.NewTicker(time.Minute)
		defer tick.Stop()
		// dirty: records changed that the loaded ruleset does not have yet.
		// While a change waits for its confirmation the ruleset is not
		// touched; it is loaded once the change is settled.
		dirty := false
		var retry <-chan time.Time
		for {
			st := e.conf.store.Current()
			if e.intel.store.Sync(ctx, e.sourcesWithCredentials(st)) {
				dirty = true
			}
			if dirty {
				if _, pending := e.conf.apply.Pending(); pending {
					retry = time.After(2 * time.Second)
				} else {
					if usesIntel(st) {
						e.refreshRuntime(st, "intelligence update")
					}
					if e.conf.services != nil {
						if err := e.conf.services.RefreshBlocklist(ctx); err != nil {
							log.Printf("intel: DNS filtering: %v", err)
						}
					}
					if e.conf.ips != nil {
						if err := e.conf.ips.Refresh(ctx); err != nil {
							log.Printf("intel: IPS datasets: %v", err)
						}
					}
					dirty, retry = false, nil
				}
			}
			select {
			case <-ctx.Done():
				return
			case ev := <-changes:
				if !ev.Resync && !touches(ev.Changes, model.KindIntelSource) {
					continue
				}
			case <-retry:
			case <-e.intel.poke:
				dirty = true
			case <-tick.C:
			}
		}
	}()
}

func touches(changes []confstore.Change, kind model.Kind) bool {
	for _, c := range changes {
		if c.Kind == kind {
			return true
		}
	}
	return false
}

// threatAlerts raises an alert for each flow to or from an address a
// threat list names, once a day per address and list.
func (e *Engine) threatAlerts(fs []flows.FlowStats) {
	now := time.Now()
	e.intel.mu.Lock()
	defer e.intel.mu.Unlock()
	if e.intel.seen == nil {
		e.intel.seen = map[string]time.Time{}
	}
	for k, t := range e.intel.seen {
		if now.Sub(t) > 24*time.Hour {
			delete(e.intel.seen, k)
		}
	}
	for _, f := range fs {
		if f.Attrs.Threat == "" {
			continue
		}
		key := f.Key.A.IP + "|" + f.Key.B.IP + "|" + f.Attrs.Threat
		if _, ok := e.intel.seen[key]; ok {
			continue
		}
		e.intel.seen[key] = now
		e.bus.Publish(events.Event{Kind: events.KindAnomaly, Time: now, Source: "intel",
			Payload: events.AnomalyPayload{Severity: string(events.SevWarn),
				Message: fmt.Sprintf("%s traffic between %s and %s (%s, listed as %s)", strings.ToUpper(f.Key.Proto), f.Key.A.IP, f.Key.B.IP,
					f.Key.Iface, f.Attrs.Threat)}})
	}
}
