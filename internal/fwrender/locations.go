package fwrender

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"

	"github.com/noahzmr/testudo/internal/confstore"
	"github.com/noahzmr/testudo/internal/model"
)

// Selection is one location match with its regions resolved: countries
// (ISO codes, upper case) and autonomous systems (AS14061).
type Selection struct {
	Countries []string
	ASNs      []string
}

// LocationKey names a selection: the key Options.Elements fills it by,
// the same for every rule that selects the same.
func LocationKey(s Selection) string {
	return "loc:" + strings.Join(s.Countries, ",") + "|" + strings.Join(s.ASNs, ",")
}

// ParseLocationKey reads a key back.
func ParseLocationKey(key string) (Selection, bool) {
	rest, ok := strings.CutPrefix(key, "loc:")
	if !ok {
		return Selection{}, false
	}
	c, a, _ := strings.Cut(rest, "|")
	var s Selection
	if c != "" {
		s.Countries = strings.Split(c, ",")
	}
	if a != "" {
		s.ASNs = strings.Split(a, ",")
	}
	return s, true
}

// locNames are a selection's set names, one per family (a short hash: the
// key can be long and set names are limited).
func locNames(key string) (n4, n6 string) {
	sum := sha256.Sum256([]byte(key))
	h := hex.EncodeToString(sum[:])[:12]
	return "loc4_" + h, "loc6_" + h
}

// LocationSelections are the location selections the node's enabled
// rules use, by key: what the engine fills from the country and AS data.
func LocationSelections(st *confstore.State, siteID, nodeID string) map[string]Selection {
	r := &renderer{st: st, opt: Options{SiteID: siteID, NodeID: nodeID}}
	out := map[string]Selection{}
	for _, fr := range effective[*model.FilterRule](r, model.KindFilterRule) {
		if !fr.Enabled {
			continue
		}
		for _, l := range []*model.Locations{fr.FromLocations, fr.ToLocations} {
			if !l.Empty() {
				s := r.selection(l)
				out[LocationKey(s)] = s
			}
		}
	}
	return out
}
