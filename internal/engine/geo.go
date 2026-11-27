package engine

import (
	"context"
	"net/netip"
	"time"

	"github.com/noahzmr/testudo/internal/discovery"
	"github.com/noahzmr/testudo/internal/intel"
)

// Countries, networks and their kind come from the intelligence store's
// enrichment (ADR 0032): the MaxMind integration is an mmdb source like any
// other since Q4, and there is no second path.

// GeoOf is what the external data says of an address: its country, AS,
// whether it is a hosting or cloud network, and the threat lists' word.
func (e *Engine) GeoOf(ip string) (discovery.GeoAnnotation, bool) {
	a, err := netip.ParseAddr(ip)
	x := e.IntelIndex()
	if err != nil || x == nil || !isPublic(a) {
		return discovery.GeoAnnotation{}, false
	}
	info := x.Lookup(a)
	var en intel.Enriched
	if s := e.Intel(); s != nil {
		en = s.Enrichment().Lookup(a)
	}
	g := discovery.GeoAnnotation{CountryISO: info.Country, ASN: uint(info.ASN), ASOrg: info.Org,
		IsHosting: en.NetKind == intel.KindHosting || en.NetKind == intel.KindCloud}
	for _, t := range info.Threats {
		switch t.Category {
		case "tor":
			g.IsTor, g.IsAnonymous = true, true
		case "anonymizer":
			g.IsAnonymous, g.IsPublicProxy = true, true
		case "c2", "malware", "botnet", "phishing":
			g.ThreatLevel = "high"
		case "attacker", "scanner", "spam":
			if g.ThreatLevel == "" {
				g.ThreatLevel = "medium"
			}
		}
	}
	return g, g.CountryISO != "" || g.ASN != 0 || g.ThreatLevel != "" || g.IsTor || g.IsAnonymous
}

// startGeoAnnotator puts what the external data says onto the inventory's
// devices with a public address, on a slow tick.
func (e *Engine) startGeoAnnotator(ctx context.Context) {
	e.wg.Add(1)
	go func() {
		defer e.wg.Done()
		t := time.NewTicker(5 * time.Second)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				if e.inventory == nil {
					continue
				}
				for _, d := range e.inventory.Snapshot() {
					if g, ok := e.GeoOf(d.IP); ok {
						e.inventory.AnnotateGeo(d.IP, g)
					}
				}
			}
		}
	}()
}
