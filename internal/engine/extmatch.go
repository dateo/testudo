package engine

import (
	"bufio"
	"context"
	"io"
	"log"
	"net/netip"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/noahzmr/testudo/internal/confstore"
	"github.com/noahzmr/testudo/internal/extdata"
	"github.com/noahzmr/testudo/internal/flows"
	"github.com/noahzmr/testudo/internal/intel"
	"github.com/noahzmr/testudo/internal/model"
	"github.com/noahzmr/testudo/internal/netops"
	"github.com/noahzmr/testudo/internal/storage"
)

// Matches of external data per object and day (ADR 0032, E7): flows count
// as allowed, logged packets by their rule's action, refused DNS answers
// as DNS-blocked. Every list an address is on counts, not only the first,
// and so do its country and AS. Counts are kept in memory and added to the
// store every minute.

// Who counted a match.
const (
	matchFlows       = "flows"
	matchFirewallLog = "firewall_log"
	matchDNS         = "dns"
	matchRules       = "rule_counters"
	matchEarlyDrop   = "early_drop"
)

type matchCounter struct {
	mu       sync.Mutex
	counts   map[[2]string]*storage.ExtMatch // key and day, who counted
	flows    map[string]bool                 // flows counted today, by identity
	flowsDay string
	// lastHits are the rules' counters at the last reading, lastDrops the
	// early-drop lists'.
	lastHits  map[string]uint64
	lastDrops map[string]uint64
}

func isPublic(a netip.Addr) bool {
	a = a.Unmap()
	return a.IsGlobalUnicast() && !a.IsPrivate() && !netip.MustParsePrefix("100.64.0.0/10").Contains(a)
}

// sourceIDs maps intel source names to their IDs.
func (e *Engine) sourceIDs() map[string]string {
	ids := map[string]string{}
	if e.conf.store == nil {
		return ids
	}
	for _, o := range e.conf.store.Current().List(model.KindIntelSource) {
		m := o.GetMeta()
		ids[m.Name] = m.ID
	}
	return ids
}

// matchKeys are the data objects an address belongs to: every list it is
// on and that list's category, its country and its AS.
func matchKeys(info intel.Info, en intel.Enriched, ids map[string]string) []string {
	var keys []string
	seen := map[string]bool{}
	add := func(k string) {
		if !seen[k] {
			seen[k] = true
			keys = append(keys, k)
		}
	}
	for _, t := range info.Threats {
		if id, ok := ids[t.Source]; ok {
			add("source:" + id)
		}
		if t.Category != "" {
			add("category:" + string(t.Category))
		}
	}
	country, asn := en.Country, uint32(0)
	if en.AS != nil {
		asn = en.AS.ASN
	}
	if country == "" {
		country = info.Country
	}
	if asn == 0 {
		asn = info.ASN
	}
	if country != "" {
		add("country:" + country)
	}
	if asn != 0 {
		add("as:" + strconv.FormatUint(uint64(asn), 10))
	}
	return keys
}

func (e *Engine) addrKeys(a netip.Addr, ids map[string]string) []string {
	x := e.IntelIndex()
	if x == nil || !a.IsValid() || !isPublic(a) {
		return nil
	}
	var en intel.Enriched
	if st := e.Intel(); st != nil {
		en = st.Enrichment().Lookup(a)
	}
	return matchKeys(x.Lookup(a), en, ids)
}

// count adds one to a field of each key, on the day of at.
func (e *Engine) count(keys []string, who string, at time.Time, field func(*storage.ExtMatch)) {
	if len(keys) == 0 {
		return
	}
	day := at.UTC().Format("2006-01-02")
	c := &e.extMatch
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.counts == nil {
		c.counts = map[[2]string]*storage.ExtMatch{}
	}
	for _, k := range keys {
		m := c.counts[[2]string{k + "\x00" + day, who}]
		if m == nil {
			m = &storage.ExtMatch{Key: k, Day: day, Source: who}
			c.counts[[2]string{k + "\x00" + day, who}] = m
		}
		field(m)
	}
}

// maxCountedFlows bounds the flows remembered as counted: past it the
// memory starts over, and a flow seen again counts again.
const maxCountedFlows = 200_000

// countFlows counts every flow once a day, by its remote public end.
func (e *Engine) countFlows(fs []flows.FlowStats) {
	if len(fs) == 0 {
		return
	}
	ids := e.sourceIDs()
	now := time.Now()
	day := now.UTC().Format("2006-01-02")
	for _, f := range fs {
		id := f.Key.Proto + "|" + f.Key.A.String() + "|" + f.Key.B.String() + "|" + strconv.FormatInt(f.FirstSeen.UnixNano(), 10)
		c := &e.extMatch
		c.mu.Lock()
		if c.flowsDay != day || len(c.flows) > maxCountedFlows {
			c.flowsDay, c.flows = day, map[string]bool{}
		}
		done := c.flows[id]
		c.flows[id] = true
		c.mu.Unlock()
		if done {
			continue
		}
		for _, ip := range []string{f.Key.B.IP, f.Key.A.IP} {
			a, err := netip.ParseAddr(ip)
			if err != nil || !isPublic(a) {
				continue
			}
			e.count(e.addrKeys(a, ids), matchFlows, now, func(m *storage.ExtMatch) { m.Allowed++ })
			break
		}
	}
}

// countLogged counts a logged packet by its rule's action.
func (e *Engine) countLogged(src, dst netip.Addr, action string, at time.Time) {
	var field func(*storage.ExtMatch)
	switch action {
	case "drop", "reject":
		field = func(m *storage.ExtMatch) { m.Blocked++ }
	case "accept":
		field = func(m *storage.ExtMatch) { m.Allowed++ }
	default:
		return
	}
	ids := e.sourceIDs()
	for _, a := range []netip.Addr{src, dst} {
		if a.IsValid() && isPublic(a) {
			e.count(e.addrKeys(a, ids), matchFirewallLog, at, field)
			return
		}
	}
}

// rpzApplied reads a name from Unbound's log line of an applied response
// policy: "... rpz: applied [testudo-block] bad.example. nxdomain
// 10.0.0.5@53213 bad.example. A IN".
func rpzApplied(line string) (string, bool) {
	_, rest, ok := strings.Cut(line, "rpz: applied [testudo-block] ")
	if !ok {
		return "", false
	}
	f := strings.Fields(rest)
	if len(f) == 0 {
		return "", false
	}
	return strings.TrimSuffix(f[0], "."), true
}

// countRefused counts a name DNS filtering refused.
func (e *Engine) countRefused(name string, at time.Time) {
	x := e.IntelIndex()
	if x == nil {
		return
	}
	keys := matchKeys(x.LookupDomain(name), intel.Enriched{}, e.sourceIDs())
	e.count(keys, matchDNS, at, func(m *storage.ExtMatch) { m.DNSBlocked++ })
}

// rpzLoop follows Unbound's log for applied response policies.
func (e *Engine) rpzLoop(ctx context.Context, path string) {
	var off int64 = -1 // from the end on the first read: what was before was counted before
	tick := time.NewTicker(10 * time.Second)
	defer tick.Stop()
	for {
		off = e.readRPZ(path, off)
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
}

func (e *Engine) readRPZ(path string, off int64) int64 {
	f, err := os.Open(path)
	if err != nil {
		return off
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return off
	}
	if off < 0 || st.Size() < off { // first read, or the log was rotated
		if off < 0 {
			return st.Size()
		}
		off = 0
	}
	if _, err := f.Seek(off, io.SeekStart); err != nil {
		return off
	}
	r := bufio.NewReader(f)
	now := time.Now()
	for {
		line, err := r.ReadString('\n')
		if err != nil {
			break // a partial line is read again next time
		}
		off += int64(len(line))
		if name, ok := rpzApplied(line); ok {
			e.countRefused(name, now)
		}
	}
	return off
}

// flushMatches adds the counts to the store every minute.
func (e *Engine) flushLoop(ctx context.Context) {
	tick := time.NewTicker(time.Minute)
	defer tick.Stop()
	var pruned time.Time
	for {
		select {
		case <-ctx.Done():
			e.flushMatches(context.WithoutCancel(ctx))
			return
		case <-tick.C:
		}
		e.countRules(e.RuleHits(), time.Now())
		if e.conf.xdp != nil {
			if st, ok := e.conf.xdp.Status(); ok {
				e.countEarlyDrops(st.ListDrops, time.Now())
			}
		}
		e.flushMatches(ctx)
		if time.Since(pruned) > 24*time.Hour && e.store != nil {
			pruned = time.Now()
			_ = e.store.PruneExtMatches(ctx, pruned)
		}
	}
}

// countRules adds what the rule counters grew by since the last reading,
// for every rule that matches on one external data object and does not
// log (a logged rule is counted from its log): blocked for drop and
// reject, allowed for accept. A counter that went down was reset; its new
// value is what it counted since.
func (e *Engine) countRules(hits map[string]uint64, now time.Time) {
	if e.conf.store == nil {
		return
	}
	st := e.conf.store.Current()
	keys := extdata.BuildUsage(extdata.UsageOf(st)).RuleKeys()
	c := &e.extMatch
	c.mu.Lock()
	last := c.lastHits
	c.lastHits = hits
	c.mu.Unlock()
	if last == nil {
		return // the first reading is the baseline
	}
	for id, n := range hits {
		ks := keys[id]
		if len(ks) != 1 {
			continue
		}
		o, ok := st.Get(model.KindFilterRule, id)
		if !ok {
			continue
		}
		r := o.(*model.FilterRule)
		if r.Log {
			continue
		}
		delta := n
		if prev, ok := last[id]; ok && n >= prev {
			delta = n - prev
		}
		if delta == 0 {
			continue
		}
		d := int64(delta)
		switch r.Action {
		case "drop", "reject":
			e.count(ks, matchRules, now, func(m *storage.ExtMatch) { m.Blocked += d })
		case "accept":
			e.count(ks, matchRules, now, func(m *storage.ExtMatch) { m.Allowed += d })
		}
	}
}

func (e *Engine) flushMatches(ctx context.Context) {
	c := &e.extMatch
	c.mu.Lock()
	var ms []storage.ExtMatch
	for _, m := range c.counts {
		ms = append(ms, *m)
	}
	c.counts = nil
	c.mu.Unlock()
	if e.store == nil || len(ms) == 0 {
		return
	}
	if err := e.store.AddExtMatches(ctx, ms); err != nil {
		log.Printf("external data matches: %v", err)
	}
}

// startExtMatches starts the counters' loops.
func (e *Engine) startExtMatches(ctx context.Context) {
	e.wg.Add(2)
	go func() { defer e.wg.Done(); e.flushLoop(ctx) }()
	go func() {
		defer e.wg.Done()
		e.rpzLoop(ctx, filepath.Join(e.cfg.StorageDir, "services", "unbound.log"))
	}()
}

// ExtMatches are a key's counts from a day on (the API's matches).
func (e *Engine) ExtMatches(ctx context.Context, key string, from time.Time) ([]storage.ExtMatch, error) {
	if e.store == nil {
		return nil, nil
	}
	e.flushMatches(ctx)
	return e.store.ExtMatches(ctx, key, from.UTC().Format("2006-01-02"))
}

// RuleHits are the packets each model rule has matched since it was first
// applied, by rule ID.
func (e *Engine) RuleHits() map[string]uint64 {
	out := map[string]uint64{}
	if e.fwNft == nil {
		return out
	}
	cs, err := e.fwNft.Counters()
	if err != nil {
		return out
	}
	for id, c := range cs {
		out[id] = c.Packets
	}
	return out
}

// selectorKey is the data object an intel selector is about: its source,
// else its category, country or AS ("" for none).
func selectorKey(entry string, ids map[string]string) string {
	var source, category, country, asn string
	for _, part := range strings.Split(entry, "&") {
		k, v, ok := strings.Cut(strings.TrimSpace(part), ":")
		if !ok {
			continue
		}
		v = strings.TrimSpace(v)
		switch strings.ToLower(k) {
		case "source":
			if id, ok := ids[v]; ok {
				v = id
			}
			source = "source:" + strings.ToLower(v)
		case "category":
			category = "category:" + strings.ToLower(v)
		case "country":
			country = "country:" + strings.ToUpper(v)
		case "asn":
			if n, err := strconv.ParseUint(strings.TrimPrefix(strings.ToUpper(v), "AS"), 10, 32); err == nil {
				asn = "as:" + strconv.FormatUint(n, 10)
			}
		}
	}
	for _, k := range []string{source, category, country, asn} {
		if k != "" {
			return k
		}
	}
	return ""
}

// xdpLists resolves the early-drop filter's aliases of external data into
// one named list per selector (ADR 0032, E7): an intel alias's entries,
// a GeoIP alias's countries, a URL table as itself. The other aliases are
// left to the stage.
func (e *Engine) xdpLists(st *confstore.State, aliases []string) ([]netops.XDPList, []string) {
	x := e.IntelIndex()
	ids := e.sourceIDs()
	var elements map[string][]string
	if e.conf.feed != nil {
		elements = e.conf.feed.Snapshot()
	}
	var lists []netops.XDPList
	var rest []string
	strs := func(ps []netip.Prefix) []string {
		out := make([]string, len(ps))
		for i, p := range ps {
			out[i] = p.String()
		}
		return out
	}
	for _, id := range aliases {
		o, ok := st.Get(model.KindAlias, id)
		if !ok {
			rest = append(rest, id)
			continue
		}
		a := o.(*model.Alias)
		switch {
		case a.Type == "intel" && x != nil:
			for _, entry := range a.Entries {
				f, err := intel.ParseSelector(entry)
				if err != nil {
					continue
				}
				lists = append(lists, netops.XDPList{Key: selectorKey(entry, ids), Networks: strs(x.Networks([]intel.Filter{f}))})
			}
		case a.Type == "geoip" && x != nil:
			for _, c := range a.Entries {
				c = strings.ToUpper(strings.TrimSpace(c))
				lists = append(lists, netops.XDPList{Key: "country:" + c, Networks: strs(x.Networks([]intel.Filter{{Country: c}}))})
			}
		case a.Type == "url_table":
			lists = append(lists, netops.XDPList{Key: "list:" + a.ID, Networks: elements[a.ID]})
		default:
			rest = append(rest, id)
		}
	}
	return lists, rest
}

// countEarlyDrops adds what each list's drops grew by since the last
// reading to its data object's day.
func (e *Engine) countEarlyDrops(drops map[string]uint64, now time.Time) {
	c := &e.extMatch
	c.mu.Lock()
	last := c.lastDrops
	c.lastDrops = drops
	c.mu.Unlock()
	if last == nil {
		return
	}
	for key, n := range drops {
		delta := n
		if prev, ok := last[key]; ok && n >= prev {
			delta = n - prev
		}
		if delta == 0 {
			continue
		}
		d := int64(delta)
		e.count([]string{key}, matchEarlyDrop, now, func(m *storage.ExtMatch) { m.EarlyDropped += d })
	}
}
