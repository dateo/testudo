package engine

import (
	"context"
	"encoding/json"
	"log"
	"os"
	"runtime/debug"

	"github.com/dateo/testudo/internal/config"
	"github.com/dateo/testudo/internal/confstore"
	"github.com/dateo/testudo/internal/intel"
	"github.com/dateo/testudo/internal/model"
)

// Default data (ADR 0016): at the first start the engine makes the
// intelligence sources of the chosen mode, and keeps a ledger of every
// default it made or offered. A source the operator deleted or switched
// off is in the ledger and is never made again; a default that a later
// release brings is offered (Settings → Data), not made. Seeding makes
// sources only: no rule, no alias a rule uses, no IPS policy, no DNS
// block.

// release names this build for the ledger: its module version, else its
// revision, else "dev".
func release() string {
	bi, ok := debug.ReadBuildInfo()
	if !ok {
		return "dev"
	}
	if v := bi.Main.Version; v != "" && v != "(devel)" {
		return v
	}
	for _, s := range bi.Settings {
		if s.Key == "vcs.revision" && len(s.Value) >= 12 {
			return s.Value[:12]
		}
	}
	return "dev"
}

// ledger is the model's data_defaults object, or nil.
func ledger(st *confstore.State) *model.DataDefaults {
	for _, o := range st.List(model.KindDataDefaults) {
		return o.(*model.DataDefaults)
	}
	return nil
}

// defaultOps are the operations that bring the model's default data in
// line: at the first start of a new installation (no ledger, fresh) the
// sources of mode are made; after it, and on an installation that was in
// use before the ledger existed, defaults the ledger has not seen are
// offered. Nothing when there is nothing new.
//
// factory, when set, is the appliance's network out of the box
// (factorynet.go): made at the first start only, and only on a model with
// no network of its own; recorded in the ledger either way.
func defaultOps(st *confstore.State, mode, rel string, fresh bool, factory *config.FactoryNetwork) ([]confstore.Op, error) {
	l := ledger(st)
	first := l == nil && fresh
	if l == nil {
		if mode == "" {
			mode = "all"
		}
		l = &model.DataDefaults{Meta: model.Meta{ID: confstore.NewID(), Name: "default-data", Scope: model.ScopeGlobal,
			Description: "The default data sources made or offered so far"}, Mode: mode}
	} else {
		cp := *l
		cp.Offered = append([]model.DefaultOffer(nil), l.Offered...)
		l = &cp
	}
	have := map[string]bool{}
	for _, o := range st.List(model.KindIntelSource) {
		have[o.GetMeta().Name] = true
	}
	var ops []confstore.Op
	changed := ledger(st) == nil
	for _, c := range intel.Defaults(l.Mode) {
		if l.WasOffered(c.Name) {
			continue
		}
		changed = true
		if !first || have[c.Name] {
			// A later release's default, or one already there: offered.
			l.Offered = append(l.Offered, model.DefaultOffer{Name: c.Name, Release: rel})
			continue
		}
		src := &model.IntelSource{
			Meta: model.Meta{ID: confstore.NewID(), Name: c.Name, Scope: model.ScopeGlobal,
				Labels:   map[string]string{"default": c.Name, "release": rel},
				MadeWith: &model.OwnerRef{Kind: model.KindDataDefaults, ID: l.ID}},
			Enabled: true, Importer: c.Importer, URL: c.URL, Refresh: c.Refresh, Category: string(c.Category),
			Service: c.Service, Confidence: int(c.Confidence), License: c.License,
		}
		raw, err := json.Marshal(src)
		if err != nil {
			return nil, err
		}
		ops = append(ops, confstore.Op{Type: confstore.OpCreate, Kind: model.KindIntelSource, ID: src.ID, Object: raw})
		l.Offered = append(l.Offered, model.DefaultOffer{Name: c.Name, Release: rel, Made: true})
	}
	// The built-in regions (ADR P3) are made on every installation, not
	// only a fresh one: they change nothing until a rule names one. The
	// ledger keeps one the operator deleted from coming back.
	haveRegion := map[string]bool{}
	for _, o := range st.List(model.KindGeoRegion) {
		haveRegion[o.GetMeta().Name] = true
	}
	for _, g := range model.BuiltInRegions {
		key := "region:" + g.Name
		if l.WasOffered(key) {
			continue
		}
		changed = true
		if haveRegion[g.Name] {
			l.Offered = append(l.Offered, model.DefaultOffer{Name: key, Release: rel})
			continue
		}
		reg := &model.GeoRegion{Meta: model.Meta{ID: confstore.NewID(), Name: g.Name, Scope: model.ScopeGlobal, Description: g.Description,
			Labels: map[string]string{"default": key, "release": rel}, MadeWith: &model.OwnerRef{Kind: model.KindDataDefaults, ID: l.ID}},
			Countries: model.RegionCountries(g.Countries), BuiltIn: true}
		raw, err := json.Marshal(reg)
		if err != nil {
			return nil, err
		}
		ops = append(ops, confstore.Op{Type: confstore.OpCreate, Kind: model.KindGeoRegion, ID: reg.ID, Object: raw})
		l.Offered = append(l.Offered, model.DefaultOffer{Name: key, Release: rel, Made: true})
	}
	if factory != nil && !l.WasOffered(factoryNetworkKey) {
		changed = true
		made := first && !networkSetUp(st)
		if made {
			fops, err := factoryNetworkOps(st, factory, l.ID, rel)
			if err != nil {
				return nil, err
			}
			ops = append(ops, fops...)
		}
		l.Offered = append(l.Offered, model.DefaultOffer{Name: factoryNetworkKey, Release: rel, Made: made})
	}
	if !changed {
		return nil, nil
	}
	raw, err := json.Marshal(l)
	if err != nil {
		return nil, err
	}
	op := confstore.Op{Type: confstore.OpUpdate, Kind: model.KindDataDefaults, ID: l.ID, Object: raw, IfMatch: l.Version}
	if ledger(st) == nil {
		op = confstore.Op{Type: confstore.OpCreate, Kind: model.KindDataDefaults, ID: l.ID, Object: raw}
	}
	// The ledger first: the sources are made with it.
	return append([]confstore.Op{op}, ops...), nil
}

// seedDefaults commits defaultOps as the system, on the node that writes
// the model (the leader in a cluster).
func (e *Engine) seedDefaults(ctx context.Context) {
	if _, pending := e.conf.apply.Pending(); pending {
		return
	}
	if _, forward := e.ClusterWritable(); forward {
		return
	}
	// An installation someone has used before is upgraded: offered only.
	fresh := false
	if ledger(e.conf.store.Current()) == nil {
		var err error
		if fresh, err = e.conf.store.OnlyBy("system"); err != nil {
			log.Printf("default data: %v", err)
			return
		}
	}
	factory := e.cfg.FactoryNetwork
	if factory != nil {
		// This node, as locate finds it in the model.
		f := *factory
		if f.Node = e.cfg.NodeName; f.Node == "" {
			h, err := os.Hostname()
			if err != nil {
				log.Printf("default data: factory network: %v", err)
				return
			}
			f.Node = h
		}
		f.WiFiPresent = f.WiFi != "" && wifiDevice(f.WiFi)
		factory = &f
	}
	ops, err := defaultOps(e.conf.store.Current(), e.cfg.DefaultData, release(), fresh, factory)
	if err != nil || len(ops) == 0 {
		if err != nil {
			log.Printf("default data: %v", err)
		}
		return
	}
	if _, err := e.conf.apply.ApplyConfirmed(ctx, "system", "system defaults", ops); err != nil {
		log.Printf("default data: %v (tried again at the next start)", err)
		return
	}
	log.Printf("default data: %d objects made, the rest offered under Settings → Data", len(ops)-1)
}
