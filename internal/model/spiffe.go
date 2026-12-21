package model

import "time"

// KindSPIFFESettings is the kind of the SPIFFE settings.
const KindSPIFFESettings Kind = "spiffe_settings"

func init() {
	register("spiffe-settings", "SPIFFE settings", "system/settings", globalOny, func() Entity { return &SPIFFESettings{} })
}

// The lifetimes SPIRE issues with when the settings leave them empty
// (docs/decisions/0051-spiffe-spire-design.md §6.1).
const (
	DefaultSVIDTTL          = time.Hour
	DefaultComponentSVIDTTL = 12 * time.Hour
	DefaultSPIRECATTL       = 7 * 24 * time.Hour
	DefaultAgentTTL         = 24 * time.Hour
)

// SPIFFESettings are how the cluster issues SPIFFE identities
// (docs/decisions/0051-spiffe-spire-design.md): whether it does, the name
// of its trust domain and the lifetimes SPIRE issues with. There is at
// most one, global. SPIFFE stays off until it is enabled.
type SPIFFESettings struct {
	_    KindDesc `kind:"name=spiffe_settings,label=SPIFFE settings,group=iam,perm=iam.spiffe_settings,ai=read+propose,risk=high" doc:"SPIFFESettings are how the cluster issues SPIFFE identities: whether it does, the name of its trust domain and the lifetimes SPIRE issues with. There is at most one, global. SPIFFE stays off until it is enabled."`
	Meta `yaml:",inline"`
	// Enabled starts the SPIRE agent on every node and the server on the
	// cluster's leader.
	Enabled bool `json:"enabled,omitempty" yaml:"enabled,omitempty" validate:"-" ui:"label=Issue SPIFFE identities,order=10,help=Starts the SPIRE agent on every node and its server on the cluster's leader" doc:"Starts the SPIRE agent on every node and the SPIRE server on the cluster's leader, so Testudo's components and registered workloads get SPIFFE identities. Off by default." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	// TrustDomain names the cluster's trust domain; empty is
	// <this object's UUID>.testudo.invalid, one name per cluster.
	TrustDomain string `json:"trust_domain,omitempty" yaml:"trust_domain,omitempty" validate:"omitempty,max=255" ui:"label=Trust domain,order=20,help=A DNS name your organisation controls. Changing it later means issuing every identity again" doc:"The cluster's SPIFFE trust domain, a DNS name the organisation controls such as fw.example.com: lowercase letters, digits, dots, dashes and underscores. Empty is <the UUID of these settings>.testudo.invalid, a name of this cluster alone that federation partners cannot use. Changing it means a new trust domain: every identity is issued again." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	// SVIDTTL is how long a workload's X.509-SVID lasts; empty is 1h.
	SVIDTTL string `json:"x509_svid_ttl,omitempty" yaml:"x509_svid_ttl,omitempty" validate:"omitempty,duration" ui:"label=Workload certificate lifetime,order=30,help=Empty is 1h" doc:"How long a workload's X.509-SVID lasts, such as 1h; empty is 1h. Shorter limits what a stolen key is worth, longer keeps workloads working through a longer loss of the cluster's quorum." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	// ComponentSVIDTTL is how long the SVIDs of Testudo's own components
	// last; empty is 12h.
	ComponentSVIDTTL string `json:"component_svid_ttl,omitempty" yaml:"component_svid_ttl,omitempty" validate:"omitempty,duration" ui:"label=Component certificate lifetime,order=40,help=Testudo's own daemons. Empty is 12h" doc:"How long the X.509-SVIDs of Testudo's own components (the engine, the proxy) last, such as 12h; empty is 12h." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	// CATTL is how long the SPIRE server's signing certificate lasts;
	// empty is 168h (7 days).
	CATTL string `json:"ca_ttl,omitempty" yaml:"ca_ttl,omitempty" validate:"omitempty,duration" ui:"label=Signing certificate lifetime,order=50,help=Empty is 168h (7 days). SPIRE issues no certificate for longer than a sixth of it" doc:"How long the SPIRE server's signing certificate lasts, such as 168h; empty is 168h (7 days). SPIRE guarantees no SVID, the agents' own included, a lifetime longer than a sixth of it, and never more than 7 days." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	// AgentTTL is how long an agent's own SVID lasts; empty is 24h.
	AgentTTL string `json:"agent_ttl,omitempty" yaml:"agent_ttl,omitempty" validate:"omitempty,duration" ui:"label=Agent certificate lifetime,order=60,help=Empty is 24h" doc:"How long a SPIRE agent's own SVID lasts, such as 24h; empty is 24h." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	// PoCAllow is the one workload identity the proof of concept's
	// mTLS listener lets in (ADR 0051 §9, PR 5); empty lets none in.
	// The API listener's policies replace it.
	PoCAllow string `json:"poc_allow,omitempty" yaml:"poc_allow,omitempty" validate:"omitempty,max=2048" ui:"label=Allowed workload (proof of concept),order=70,help=One SPIFFE ID of this trust domain that may call the mTLS listener on 127.0.0.1:8444. Empty lets none in" doc:"The one SPIFFE ID, of this trust domain, that the proof of concept's mTLS listener (127.0.0.1:8444) lets in; empty lets none in." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
}

func (SPIFFESettings) Kind() Kind { return KindSPIFFESettings }

// TTLs returns the lifetimes, with the defaults for empty or unreadable
// fields; s may be nil.
func (s *SPIFFESettings) TTLs() (svid, component, ca, agent time.Duration) {
	svid, component, ca, agent = DefaultSVIDTTL, DefaultComponentSVIDTTL, DefaultSPIRECATTL, DefaultAgentTTL
	if s == nil {
		return
	}
	pick := func(v string, d *time.Duration) {
		if t, err := time.ParseDuration(v); err == nil && t > 0 {
			*d = t
		}
	}
	pick(s.SVIDTTL, &svid)
	pick(s.ComponentSVIDTTL, &component)
	pick(s.CATTL, &ca)
	pick(s.AgentTTL, &agent)
	return
}
