package engine

import (
	"github.com/noahzmr/testudo/internal/aliasfeed"
	"github.com/noahzmr/testudo/internal/intel"
	"github.com/noahzmr/testudo/internal/ips"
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
