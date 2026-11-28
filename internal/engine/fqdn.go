package engine

import (
	"context"
	"fmt"
	"log"
	"net"
	"net/netip"
	"sort"
	"strings"
	"time"

	"github.com/noahzmr/testudo/internal/aliasfeed"
	"github.com/noahzmr/testudo/internal/confstore"
	"github.com/noahzmr/testudo/internal/events"
	"github.com/noahzmr/testudo/internal/model"
	"github.com/noahzmr/testudo/internal/namewatch"
)

// Names that follow their address (ADR 0035, DD5): the entries of aliases
// of type fqdn, and WireGuard peer endpoints that are names. One watcher
// asks each name again when its TTL runs out (1 minute to 1 hour); a name
// that stops resolving keeps its last addresses for 24 hours. An alias's
// set is filled in place (fwstage loads only the sets' content: no reload,
// no confirmation); a peer whose endpoint's address changed has it set
// again.

// newNameWatcher asks names the way host names are asked.
func (e *Engine) newNameWatcher() *namewatch.Watcher {
	return namewatch.New(func(ctx context.Context, name string) ([]string, time.Duration, error) {
		st := e.conf.store.Current()
		site, node := e.locate(st)
		return lookupWithTTL(ctx, e.hostNameServer(st, site, node), name, e.Resolver())
	})
}

// fqdnAliases are the aliases of type fqdn that apply to this node.
func (e *Engine) fqdnAliases(st *confstore.State) []*model.Alias {
	site, node := e.locate(st)
	var out []*model.Alias
	for _, o := range st.List(model.KindAlias) {
		a := o.(*model.Alias)
		if a.Type == "fqdn" && model.AppliesTo(a, site, node) {
			out = append(out, a)
		}
	}
	return out
}

// endpointHost is the host of a peer endpoint when it is a name.
func endpointHost(ep string) (host, port string, ok bool) {
	h, p, err := net.SplitHostPort(ep)
	if err != nil || h == "" {
		return "", "", false
	}
	if _, err := netip.ParseAddr(h); err == nil {
		return "", "", false
	}
	return strings.ToLower(strings.TrimSuffix(h, ".")), p, true
}

// endpointNames are the names of the endpoints of the WireGuard peers.
func endpointNames(st *confstore.State) map[string]bool {
	out := map[string]bool{}
	for _, o := range st.List(model.KindWGPeer) {
		if p := o.(*model.WGPeer); p.Enabled {
			if h, _, ok := endpointHost(p.Endpoint); ok {
				out[h] = true
			}
		}
	}
	return out
}

// namesLoop keeps the names resolved and acts on a change.
func (e *Engine) namesLoop(ctx context.Context) {
	tick := time.NewTicker(5 * time.Second)
	defer tick.Stop()
	dirtySets, dirtyWG := false, false
	for {
		st := e.conf.store.Current()
		aliasNames := map[string]bool{}
		for _, a := range e.fqdnAliases(st) {
			for _, n := range a.Entries {
				aliasNames[strings.ToLower(strings.TrimSuffix(n, "."))] = true
			}
		}
		wgNames := endpointNames(st)
		var all []string
		for n := range aliasNames {
			all = append(all, n)
		}
		for n := range wgNames {
			if !aliasNames[n] {
				all = append(all, n)
			}
		}
		res := e.conf.dnsNames.Resolve(ctx, all)
		for _, n := range res.Changed {
			dirtySets = dirtySets || aliasNames[n]
			dirtyWG = dirtyWG || wgNames[n]
		}
		for _, n := range res.Expired {
			if e.bus != nil {
				e.bus.Publish(events.Event{Kind: events.KindAnomaly, Time: time.Now(), Source: "aliases",
					Payload: events.AnomalyPayload{Severity: string(events.SevWarn),
						Message: fmt.Sprintf("%s has not resolved for 24 hours; the rules and peers that name it no longer match its old addresses", n)}})
			}
		}
		if (dirtySets || dirtyWG) && e.conf.apply != nil {
			if _, pending := e.conf.apply.Pending(); !pending {
				if dirtySets {
					// Only the sets' content changed: fwstage loads it in
					// place.
					e.refreshRuntime(st, "DNS names of aliases")
					dirtySets = false
				}
				if dirtyWG && e.conf.wg != nil {
					if err := e.conf.wg.Refresh(ctx, st); err != nil {
						log.Printf("config: WireGuard endpoints after a name changed: %v", err)
					}
					dirtyWG = false
				}
			}
		}
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
}

// fqdnElements adds the addresses of fqdn aliases to the run-time
// elements, by alias id.
func (e *Engine) fqdnElements(st *confstore.State, out map[string][]string) {
	if e.conf.dnsNames == nil {
		return
	}
	for _, a := range e.fqdnAliases(st) {
		addrs := []string{}
		for _, n := range a.Entries {
			if en, ok := e.conf.dnsNames.Get(strings.ToLower(strings.TrimSuffix(n, "."))); ok {
				addrs = append(addrs, en.Addresses...)
			}
		}
		sort.Strings(addrs)
		out[a.ID] = addrs
	}
}

// fqdnStatus is the state of the fqdn aliases as the console shows a
// run-time alias: how many addresses, when the oldest answer came, and
// which names fail.
func (e *Engine) fqdnStatus(st *confstore.State, out map[string]aliasfeed.Status) {
	if e.conf.dnsNames == nil {
		return
	}
	for _, a := range e.fqdnAliases(st) {
		var s aliasfeed.Status
		var errs []string
		for _, n := range a.Entries {
			en, ok := e.conf.dnsNames.Get(strings.ToLower(strings.TrimSuffix(n, ".")))
			if !ok {
				continue
			}
			s.Entries += len(en.Addresses)
			if !en.Resolved.IsZero() && (s.Refreshed.IsZero() || en.Resolved.Before(s.Refreshed)) {
				s.Refreshed = en.Resolved
			}
			if en.Error != "" {
				errs = append(errs, n+": "+en.Error)
			}
		}
		s.Error = strings.Join(errs, "; ")
		out[a.ID] = s
	}
}

// endpointResolved is the address a peer endpoint that is a name resolves
// to now (IPv4 first), as host:port; empty when it is not a name or not
// resolved yet.
func (e *Engine) endpointResolved(ep string) string {
	h, port, ok := endpointHost(ep)
	if !ok || e.conf.dnsNames == nil {
		return ""
	}
	en, ok := e.conf.dnsNames.Get(h)
	if !ok || len(en.Addresses) == 0 {
		return ""
	}
	pick := en.Addresses[0]
	for _, a := range en.Addresses {
		if ip, err := netip.ParseAddr(a); err == nil && ip.Is4() {
			pick = a
			break
		}
	}
	return net.JoinHostPort(pick, port)
}
