package fwrender

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"

	"github.com/dateo/testudo/internal/confstore"
	"github.com/dateo/testudo/internal/model"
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

// IdentitySelection is one rule's From identities (ADR I3 in
// docs/development/design-system/identity): users, groups and WireGuard peers by ID, or any
// signed-in user.
type IdentitySelection struct {
	Users, Groups, Devices []string
	Anyone                 bool
}

// identityKey names a selection: the key Options.Elements fills it by.
func identityKey(refs []model.ObjRef) string {
	ids := make([]string, 0, len(refs))
	for _, r := range refs {
		ids = append(ids, r.ID)
	}
	return "id:" + strings.Join(uniq(ids), ",")
}

func idNames(key string) (n4, n6 string) {
	sum := sha256.Sum256([]byte(key))
	h := hex.EncodeToString(sum[:])[:12]
	return "id4_" + h, "id6_" + h
}

// IdentitySelections are the identity selections the node's enabled rules
// use, by key, with each ID sorted into its kind: what the engine fills
// from who is at which address.
func IdentitySelections(st *confstore.State, siteID, nodeID string) map[string]IdentitySelection {
	r := &renderer{st: st, opt: Options{SiteID: siteID, NodeID: nodeID}}
	out := map[string]IdentitySelection{}
	for _, fr := range effective[*model.FilterRule](r, model.KindFilterRule) {
		if !fr.Enabled || len(fr.FromIdentities) == 0 {
			continue
		}
		var sel IdentitySelection
		for _, ref := range fr.FromIdentities {
			switch {
			case ref.ID == model.AnySignedIn:
				sel.Anyone = true
			case has(st, model.KindUser, ref.ID):
				sel.Users = append(sel.Users, ref.ID)
			case has(st, model.KindGroup, ref.ID):
				sel.Groups = append(sel.Groups, ref.ID)
			case has(st, model.KindWGPeer, ref.ID):
				sel.Devices = append(sel.Devices, ref.ID)
			}
		}
		out[identityKey(fr.FromIdentities)] = sel
	}
	// Access used from zones (ADR 0041): the people of standing policies
	// and the users of grants in force.
	for _, refs := range r.accessIdentities() {
		var sel IdentitySelection
		for _, ref := range refs {
			switch {
			case ref.ID == model.AnySignedIn:
				sel.Anyone = true
			case has(st, model.KindUser, ref.ID):
				sel.Users = append(sel.Users, ref.ID)
			case has(st, model.KindGroup, ref.ID):
				sel.Groups = append(sel.Groups, ref.ID)
			}
		}
		out[identityKey(refs)] = sel
	}
	return out
}

func has(st *confstore.State, k model.Kind, id string) bool { _, ok := st.Get(k, id); return ok }

// NetworkKindKey is the key Options.Elements fills a network kind's set
// by (ADR 0032, E10): the ranges of the networks of that kind.
func NetworkKindKey(kind string) string { return "netkind:" + kind }

// netKindNames are a network kind's set names, shared by every rule that
// leaves the kind out.
func netKindNames(kind string) (n4, n6 string) { return "nk4_" + kind, "nk6_" + kind }

// NetworkKindsUsed are the network kinds the node's enabled rules leave
// out: what the engine fills from the external data.
func NetworkKindsUsed(st *confstore.State, siteID, nodeID string) []string {
	r := &renderer{st: st, opt: Options{SiteID: siteID, NodeID: nodeID}}
	seen := map[string]bool{}
	for _, fr := range effective[*model.FilterRule](r, model.KindFilterRule) {
		if !fr.Enabled {
			continue
		}
		for _, l := range []*model.Locations{fr.FromLocations, fr.ToLocations} {
			if l != nil {
				for _, k := range l.ExcludeNetworkKinds {
					seen[k] = true
				}
			}
		}
	}
	var out []string
	for k := range seen {
		out = append(out, k)
	}
	return uniq(out)
}
