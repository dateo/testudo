package confstore

import (
	"time"

	"github.com/spiffe/go-spiffe/v2/spiffeid"

	"github.com/dateo/testudo/internal/model"
	"github.com/dateo/testudo/internal/spiffeids"
)

// maxSVIDTTL is the longest SVID SPIRE's CA rotation guarantees, whatever
// the CA's lifetime (SPIRE v1.16.1, pkg/server/ca/lifetime.go).
const maxSVIDTTL = 7 * 24 * time.Hour

// spiffeChecks: one SPIFFE settings object, a trust domain SPIFFE accepts,
// and lifetimes SPIRE can keep: it guarantees an SVID, an agent's own
// included, at most a sixth of the signing certificate's lifetime and
// never more than 7 days (docs/decisions/0051-spiffe-spire-design.md §6.1).
func spiffeChecks(s *State, add func(e model.Entity, field, format string, args ...any)) {
	all := sortedByName(s.objects[model.KindSPIFFESettings])
	for _, e := range all[min(1, len(all)):] {
		add(e, "name", "there is one SPIFFE settings object, %q already exists", all[0].GetMeta().Name)
	}
	if len(all) == 0 {
		return
	}
	st := all[0].(*model.SPIFFESettings)
	if st.TrustDomain != "" {
		if _, err := spiffeids.TrustDomain(st.TrustDomain); err != nil {
			add(st, "trust_domain", "%q is not a trust domain: lowercase letters, digits, dots, dashes and underscores only", st.TrustDomain)
		}
	}
	if st.PoCAllow != "" {
		td, err := spiffeids.TrustDomain(st.TrustDomain)
		if st.TrustDomain == "" {
			td, err = spiffeids.DefaultTrustDomain(st.ID)
		}
		id, perr := spiffeid.FromString(st.PoCAllow)
		switch {
		case perr != nil:
			add(st, "poc_allow", "%q is not a SPIFFE ID", st.PoCAllow)
		case err == nil && !id.MemberOf(td):
			add(st, "poc_allow", "%q is not of the trust domain %s", st.PoCAllow, td)
		}
	}
	svid, component, ca, agent := st.TTLs()
	limit := min(ca/6, maxSVIDTTL)
	for _, c := range []struct {
		field string
		ttl   time.Duration
	}{{"x509_svid_ttl", svid}, {"component_svid_ttl", component}, {"agent_ttl", agent}} {
		if c.ttl > limit {
			add(st, c.field, "%s is longer than SPIRE guarantees with a %s signing certificate (a sixth of it, at most 7 days: %s)", c.ttl, ca, limit)
		}
	}
	for field, v := range map[string]string{"x509_svid_ttl": st.SVIDTTL, "component_svid_ttl": st.ComponentSVIDTTL, "ca_ttl": st.CATTL, "agent_ttl": st.AgentTTL} {
		if v == "" {
			continue
		}
		if d, err := time.ParseDuration(v); err != nil || d < time.Minute {
			add(st, field, "%q: at least one minute", v)
		}
	}
}
