package model

import (
	"fmt"
	"net/netip"
	"time"
)

// Network access control (docs/design/nac/adr-nac.md R3): switches,
// access points and controllers ask FreeRADIUS, FreeRADIUS asks Testudo,
// and these objects are what Testudo decides with.

const (
	KindRADIUSClient         Kind = "radius_client"
	KindNACScope             Kind = "nac_scope"
	KindNACSettings          Kind = "nac_settings"
	KindNACRole              Kind = "nac_role"
	KindNACPolicy            Kind = "nac_policy"
	KindNACEndpoint          Kind = "nac_endpoint"
	KindCertificateAuthority Kind = "certificate_authority"
)

func init() {
	register("radius-clients", "RADIUS client", "nac/clients", allLevels, func() Entity { return &RADIUSClient{} })
	register("nac-scopes", "Network access scope", "nac/scopes", allLevels, func() Entity { return &NACScope{} })
	register("nac-settings", "Network access settings", "nac/settings", []string{"global", "site"}, func() Entity { return &NACSettings{} })
	register("nac-roles", "Access role", "nac/roles", globalOny, func() Entity { return &NACRole{} })
	register("nac-policies", "Network access policy", "nac/policies", allLevels, func() Entity { return &NACPolicy{} })
	register("nac-endpoints", "Endpoint", "nac/endpoints", globalOny, func() Entity { return &NACEndpoint{} })
	register("certificate-authorities", "Certificate authority", "system/authorities", globalOny, func() Entity { return &CertificateAuthority{} })
}

// RADIUSClient is a switch, access point or controller that may ask for
// network access, or a device that only reports accounting (a VPN
// concentrator: R9 moved the old accounting listener's sources here).
type RADIUSClient struct {
	Meta      `yaml:",inline"`
	Enabled   bool               `json:"enabled" yaml:"enabled" validate:"-" ui:"label=Enabled,order=5"`
	Device    Ref[NetworkDevice] `json:"device,omitzero" yaml:"device,omitempty" validate:"-" ui:"label=Network device,widget=ref-picker,ref=network_device,role=authenticates,order=10,help=The switch or access point it is; its ports and VLANs come from there"`
	Addresses []string           `json:"addresses" yaml:"addresses" validate:"required,min=1,max=64,dive,cidr_or_ip" ui:"label=Source addresses,widget=list,list=address,order=20,help=Where its requests come from: an address or a network,fact=1"`
	Secret    Ref[Credential]    `json:"secret" yaml:"secret" validate:"required" ui:"label=Shared secret,widget=ref-picker,ref=credential,role=authenticates_with,order=30"`
	Vendor    string             `json:"vendor" yaml:"vendor" validate:"required,oneof=generic exos voss routeros cisco aruba-cx unifi hostapd" ui:"label=Vendor,widget=select,order=40,help=Which attributes it understands; generic sends RFC attributes only,fact=2"`
	// AccountingOnly reports sessions and asks for nothing: no policy is
	// evaluated for it, its accounting feeds the identity map.
	AccountingOnly bool `json:"accounting_only,omitempty" yaml:"accounting_only,omitempty" validate:"-" ui:"label=Accounting only,order=45,help=It reports who is behind an address and asks for no decisions (VPN concentrators and the like)"`
	// What accounting carries (moved from radius_accounting, R9).
	GroupAttribute string             `json:"group_attribute,omitempty" yaml:"group_attribute,omitempty" validate:"omitempty,oneof=Class Filter-Id" ui:"label=Group attribute,widget=select,group=Accounting,order=50,help=Where its reports carry the user's groups"`
	Directory      Ref[LDAPDirectory] `json:"directory,omitzero" yaml:"directory,omitempty" validate:"-" ui:"label=Group lookup,widget=ref-picker,ref=ldap_directory,role=looks_up,group=Accounting,order=55,help=A directory that finds the groups of users whose report carries none"`
	SessionTimeout string             `json:"session_timeout,omitempty" yaml:"session_timeout,omitempty" validate:"omitempty,duration" ui:"label=Session timeout,group=Accounting,order=60,help=How long a session lives without an update; empty is 12h"`
	AccountingPort int                `json:"accounting_port,omitempty" yaml:"accounting_port,omitempty" validate:"omitempty,min=1024,max=65535" ui:"label=Accounting port,group=Accounting,order=65,help=Empty is 1813; another port is an extra listener"`
	CoA            bool               `json:"coa,omitempty" yaml:"coa,omitempty" validate:"-" ui:"label=Change of authorization,group=Changes,order=70,help=Testudo re-authenticates and disconnects sessions on it when policy or quarantine changes"`
	CoAPort        int                `json:"coa_port,omitempty" yaml:"coa_port,omitempty" validate:"omitempty,min=1,max=65535" ui:"label=CoA port,group=Changes,order=75,help=Empty is 3799"`
	RadSec         bool               `json:"radsec,omitempty" yaml:"radsec,omitempty" validate:"-" ui:"label=RADIUS over TLS,group=Changes,order=80,help=It connects on 2083/TCP with a client certificate"`
}

func (RADIUSClient) Kind() Kind { return KindRADIUSClient }

// Prefixes are the client's source addresses as networks.
func (c *RADIUSClient) Prefixes() []netip.Prefix {
	var out []netip.Prefix
	for _, a := range c.Addresses {
		if p, err := netip.ParsePrefix(a); err == nil {
			out = append(out, p.Masked())
		} else if ip, err := netip.ParseAddr(a); err == nil {
			out = append(out, netip.PrefixFrom(ip, ip.BitLen()))
		}
	}
	return out
}

func (c *RADIUSClient) Rules() []FieldError {
	var out []FieldError
	if c.AccountingOnly && (c.CoA || c.RadSec) {
		out = append(out, FieldError{Field: "coa", Rule: "accounting_only", Message: "a client that only reports accounting gets no changes of authorization"})
	}
	return out
}

// NAC modes (R5).
const (
	NACOff     = "off"
	NACMonitor = "monitor"
	NACEnforce = "enforce"
)

// NACModeRank orders modes for "the lower mode wins" on overlaps.
func NACModeRank(m string) int {
	switch m {
	case NACMonitor:
		return 1
	case NACEnforce:
		return 2
	}
	return 0
}

// NACScope says where network access applies and how strictly: a site, a
// zone, a Wi-Fi network, a switch or a range of its ports.
type NACScope struct {
	Meta    `yaml:",inline"`
	Applies string            `json:"applies" yaml:"applies" validate:"required,oneof=site zone ssid switch ports" ui:"label=Applies to,widget=select,order=10,help=The most specific scope wins: ports then switch then Wi-Fi network then zone then site,fact=1"`
	Mode    string            `json:"mode" yaml:"mode" validate:"required,oneof=off monitor enforce" ui:"label=Mode,widget=select,order=20,help=Off: no checks. Monitor: allow and record what would happen. Enforce: policies and registration and quarantine,fact=2"`
	Zone    Ref[Zone]         `json:"zone,omitzero" yaml:"zone,omitempty" validate:"-" ui:"label=Zone,widget=ref-picker,ref=zone,role=applies_to,order=30"`
	SSID    string            `json:"ssid,omitempty" yaml:"ssid,omitempty" validate:"max=32" ui:"label=Wi-Fi network,order=35"`
	Client  Ref[RADIUSClient] `json:"client,omitzero" yaml:"client,omitempty" validate:"-" ui:"label=Switch or access point,widget=ref-picker,ref=radius_client,role=applies_to,order=40"`
	Ports   string            `json:"ports,omitempty" yaml:"ports,omitempty" validate:"max=256" ui:"label=Ports,order=45,help=Port names or ranges such as Gi1/0/1-24 or 1:1-1:48"`
	Site    Ref[Site]         `json:"site,omitzero" yaml:"site,omitempty" validate:"-" ui:"label=Site,widget=ref-picker,ref=site,role=applies_to,order=50"`
	Default Ref[NACRole]      `json:"default_role,omitzero" yaml:"default_role,omitempty" validate:"-" ui:"label=Default role,widget=ref-picker,ref=nac_role,role=assigns,order=60,help=What Monitor hands out and what the fallback gives a valid certificate; empty keeps the port's own VLAN"`
	Until   *time.Time        `json:"monitor_until,omitempty" yaml:"monitor_until,omitempty" validate:"-" ui:"label=Monitor until,widget=datetime,order=70,help=The planned end of a Monitor rollout; a reminder; nothing switches by itself"`
	Note    string            `json:"note,omitempty" yaml:"note,omitempty" validate:"max=256" ui:"label=Note,order=80"`
}

func (NACScope) Kind() Kind { return KindNACScope }

func (s *NACScope) Rules() []FieldError {
	need := func(field, msg string, missing bool) []FieldError {
		if missing {
			return []FieldError{{Field: field, Rule: "required", Message: msg}}
		}
		return nil
	}
	switch s.Applies {
	case "site":
		return need("site", "a site scope names its site", s.Site.IsZero())
	case "zone":
		return need("zone", "a zone scope names its zone", s.Zone.IsZero())
	case "ssid":
		return need("ssid", "a Wi-Fi scope names its network", s.SSID == "")
	case "switch":
		return need("client", "a switch scope names the switch", s.Client.IsZero())
	case "ports":
		return append(need("client", "a port scope names the switch", s.Client.IsZero()),
			need("ports", "a port scope names its ports", s.Ports == "")...)
	}
	return nil
}

// Fail modes (R4): what FreeRADIUS answers when Testudo gives no decision.
const (
	NACFailDefaults = "defaults"
	NACFailReject   = "reject"
	NACFailNoAnswer = "no_answer"
)

// NACSettings is how network access works at a site (or everywhere).
type NACSettings struct {
	Meta        `yaml:",inline"`
	Enabled     bool                        `json:"enabled" yaml:"enabled" validate:"-" ui:"label=Enabled,order=5,help=FreeRADIUS answers access requests here"`
	EAPTLS      bool                        `json:"eap_tls" yaml:"eap_tls" validate:"-" ui:"label=EAP-TLS,group=Methods,order=10,help=Certificates from a trusted authority; recommended"`
	MAB         bool                        `json:"mab" yaml:"mab" validate:"-" ui:"label=MAC authentication (MAB),group=Methods,order=20,help=For printers and phones and IoT that cannot do 802.1X"`
	PEAP        bool                        `json:"peap,omitempty" yaml:"peap,omitempty" validate:"-" ui:"label=PEAP-MSCHAPv2 (opt-in),group=Methods,order=30,help=Password logins against Active Directory through ntlm_auth. MSCHAPv2 can be cracked offline if a client trusts the wrong server"`
	TTLS        bool                        `json:"ttls,omitempty" yaml:"ttls,omitempty" validate:"-" ui:"label=EAP-TTLS with inner PAP,group=Methods,order=40,help=Passwords checked against the directory inside a TLS tunnel"`
	Server      Ref[Certificate]            `json:"server_certificate,omitzero" yaml:"server_certificate,omitempty" validate:"-" ui:"label=Server certificate,widget=ref-picker,ref=certificate,role=signs_with,group=Certificates,order=50"`
	TrustedCAs  []Ref[CertificateAuthority] `json:"trusted_cas,omitempty" yaml:"trusted_cas,omitempty" validate:"max=16" ui:"label=Trusted for client certificates,widget=ref-picker,ref=certificate_authority,role=trusts,group=Certificates,order=60"`
	TLSMin      string                      `json:"tls_min_version,omitempty" yaml:"tls_min_version,omitempty" validate:"omitempty,oneof=1.2 1.3" ui:"label=Lowest TLS version,widget=select,group=Certificates,order=70,help=Empty is 1.2"`
	Reauth      string                      `json:"reauthenticate,omitempty" yaml:"reauthenticate,omitempty" validate:"omitempty,duration" ui:"label=Re-authenticate every,order=80,help=Sent as the session timeout when a role sets none; empty is 8h"`
	FailMode    string                      `json:"fail_mode,omitempty" yaml:"fail_mode,omitempty" validate:"omitempty,oneof=defaults reject no_answer" ui:"label=If Testudo cannot decide,widget=select,order=90,help=defaults: FreeRADIUS answers from its fallback table. reject: refuse. no_answer: switches use their own default such as a critical VLAN. Empty is defaults"`
	DefaultMode string                      `json:"default_mode,omitempty" yaml:"default_mode,omitempty" validate:"omitempty,oneof=off monitor enforce" ui:"label=Where no scope applies,widget=select,order=95,help=Empty is off"`
	StaleGroups string                      `json:"stale_groups,omitempty" yaml:"stale_groups,omitempty" validate:"omitempty,duration" ui:"label=Directory answers kept,order=100,help=How long a user's last known groups are used while the directory cannot be asked; empty is 24h"`
}

func (NACSettings) Kind() Kind { return KindNACSettings }

// EffectiveFailMode is the fail mode with its default.
func (s *NACSettings) EffectiveFailMode() string {
	if s == nil || s.FailMode == "" {
		return NACFailDefaults
	}
	return s.FailMode
}

// NACVLANChoice picks one of the zone's VLANs where it has several (R3a).
type NACVLANChoice struct {
	Site   Ref[Site]         `json:"site,omitzero" yaml:"site,omitempty" validate:"-" ui:"label=Site,widget=ref-picker,ref=site,role=belongs_to,order=10"`
	Client Ref[RADIUSClient] `json:"client,omitzero" yaml:"client,omitempty" validate:"-" ui:"label=Switch or access point,widget=ref-picker,ref=radius_client,role=applies_to,order=20,help=Empty: every one at the site"`
	VID    int               `json:"vid" yaml:"vid" validate:"required,min=1,max=4094" ui:"label=VLAN ID,order=30"`
}

// NACRole is what a session gets: a zone (its VLAN is resolved per site and
// switch), timeouts and an optional filter.
type NACRole struct {
	Meta    `yaml:",inline"`
	Zone    Ref[Zone]       `json:"zone" yaml:"zone" validate:"required" ui:"label=Zone,widget=ref-picker,ref=zone,role=assigns_zone,order=10,help=Sessions arrive in this zone; Testudo resolves its VLAN per site and switch,fact=1"`
	VLANs   []NACVLANChoice `json:"vlans,omitempty" yaml:"vlans,omitempty" validate:"max=64,dive" ui:"label=VLAN choices,widget=table,order=20,help=Only where the zone has several VLANs on a switch"`
	Session string          `json:"session_timeout,omitempty" yaml:"session_timeout,omitempty" validate:"omitempty,duration" ui:"label=Session timeout,order=30,help=Re-authentication after this; empty: the site's setting"`
	Idle    string          `json:"idle_timeout,omitempty" yaml:"idle_timeout,omitempty" validate:"omitempty,duration" ui:"label=Idle timeout,order=40"`
	Filter  string          `json:"filter,omitempty" yaml:"filter,omitempty" validate:"max=64" ui:"label=Switch filter,order=50,help=An ACL or role name the switch knows (Filter-Id and the vendor's own attribute)"`
	// Identity: the session's user is put into the identity map, so user
	// and group rules apply to it.
	Identity bool `json:"identity" yaml:"identity" validate:"-" ui:"label=Use for user rules,order=60,help=The session's user is known at its address to firewall rules for users and groups"`
	// Builtin marks Registration and Quarantine: they cannot be deleted.
	Builtin string `json:"builtin,omitempty" yaml:"builtin,omitempty" validate:"omitempty,oneof=registration quarantine" ui:"label=Built in,widget=readonly,order=70"`
}

func (NACRole) Kind() Kind { return KindNACRole }

// NACCondition is one part of a policy's "when". Empty fields match
// anything; a policy matches when every set field matches.
type NACCondition struct {
	Methods    []string                    `json:"methods,omitempty" yaml:"methods,omitempty" validate:"max=4,dive,oneof=eap-tls mab peap ttls" ui:"label=Method,widget=list,list=text,order=10"`
	Users      []Ref[User]                 `json:"users,omitempty" yaml:"users,omitempty" validate:"max=64" ui:"label=Users,widget=ref-picker,ref=user,role=matches_device,order=20"`
	Groups     []Ref[Group]                `json:"groups,omitempty" yaml:"groups,omitempty" validate:"max=64" ui:"label=Groups,widget=ref-picker,ref=group,role=matches_device,order=30"`
	Issuers    []Ref[CertificateAuthority] `json:"issuers,omitempty" yaml:"issuers,omitempty" validate:"max=16" ui:"label=Certificate issued by,widget=ref-picker,ref=certificate_authority,role=matches_device,order=40"`
	CertName   string                      `json:"cert_name,omitempty" yaml:"cert_name,omitempty" validate:"max=128" ui:"label=Certificate name,order=45,help=Subject CN or a SAN (UPN or DNS name); * matches any run of characters"`
	Template   string                      `json:"cert_template,omitempty" yaml:"cert_template,omitempty" validate:"max=128" ui:"label=Certificate template,order=50,help=The Microsoft template OID or name"`
	Hosts      []ObjRef                    `json:"hosts,omitempty" yaml:"hosts,omitempty" validate:"max=64" ui:"label=Hosts or host groups,widget=ref-picker,ref=host|host_group,role=matches_device,order=60"`
	DeviceKind []Ref[DeviceClass]          `json:"device_kinds,omitempty" yaml:"device_kinds,omitempty" validate:"max=16" ui:"label=Device kind,widget=ref-picker,ref=device_class,role=matches_device,order=70"`
	OUIs       []string                    `json:"ouis,omitempty" yaml:"ouis,omitempty" validate:"max=64,dive,min=8,max=8" ui:"label=Vendor prefix (OUI),widget=list,list=text,order=80,help=Such as 00:1b:4f"`
	State      string                      `json:"endpoint_state,omitempty" yaml:"endpoint_state,omitempty" validate:"omitempty,oneof=quarantined registered unknown" ui:"label=Endpoint is,widget=select,order=90"`
	Clients    []Ref[RADIUSClient]         `json:"clients,omitempty" yaml:"clients,omitempty" validate:"max=64" ui:"label=Switch or access point,widget=ref-picker,ref=radius_client,role=matches_device,order=100"`
	Ports      string                      `json:"ports,omitempty" yaml:"ports,omitempty" validate:"max=256" ui:"label=Ports,order=110"`
	SSIDs      []string                    `json:"ssids,omitempty" yaml:"ssids,omitempty" validate:"max=16,dive,max=32" ui:"label=Wi-Fi networks,widget=list,list=text,order=120"`
	Sites      []Ref[Site]                 `json:"sites,omitempty" yaml:"sites,omitempty" validate:"max=16" ui:"label=Sites,widget=ref-picker,ref=site,role=matches_device,order=130"`
	Schedule   string                      `json:"schedule,omitempty" yaml:"schedule,omitempty" validate:"max=64" ui:"label=Schedule,order=140,help=Such as Mon-Fri 07:00-19:00"`
}

// NACPolicy is one rule of network access: first match wins.
type NACPolicy struct {
	Meta     `yaml:",inline"`
	Enabled  bool         `json:"enabled" yaml:"enabled" validate:"-" ui:"label=Enabled,order=5"`
	Sequence int          `json:"sequence" yaml:"sequence" validate:"min=0,max=1000000" ui:"label=Order,order=10,fact=1"`
	When     NACCondition `json:"when" yaml:"when" validate:"-" ui:"label=When,widget=group,order=20"`
	Result   string       `json:"result" yaml:"result" validate:"required,oneof=role reject registration quarantine" ui:"label=Then,widget=select,order=30,fact=2"`
	Role     Ref[NACRole] `json:"role,omitzero" yaml:"role,omitempty" validate:"-" ui:"label=Role,widget=ref-picker,ref=nac_role,role=assigns,order=40"`
}

func (NACPolicy) Kind() Kind { return KindNACPolicy }

func (p *NACPolicy) Rules() []FieldError {
	if p.Result == "role" && p.Role.IsZero() {
		return []FieldError{{Field: "role", Rule: "required", Message: "a policy that gives a role names it"}}
	}
	return nil
}

// NACEndpoint is what is durable and decided about one device: who owns
// it, whether it is registered or quarantined, which certificate it uses.
// When it was seen and its sessions are run-time records, not stored here.
type NACEndpoint struct {
	Meta       `yaml:",inline"`
	MAC        string           `json:"mac" yaml:"mac" validate:"required,mac" ui:"label=Hardware address,order=10,fact=1"`
	Owner      Ref[User]        `json:"owner,omitzero" yaml:"owner,omitempty" validate:"-" ui:"label=Owner,widget=ref-picker,ref=user,role=belongs_to,order=20"`
	Host       Ref[Host]        `json:"host,omitzero" yaml:"host,omitempty" validate:"-" ui:"label=Host,widget=ref-picker,ref=host,role=uses,order=30"`
	DeviceKind Ref[DeviceClass] `json:"device_kind,omitzero" yaml:"device_kind,omitempty" validate:"-" ui:"label=Device kind,widget=ref-picker,ref=device_class,role=uses,order=40"`
	// Registration.
	RegisteredBy string     `json:"registered_by,omitempty" yaml:"registered_by,omitempty" validate:"max=128" ui:"label=Registered by,group=Registration,order=50"`
	RegisteredAt *time.Time `json:"registered_at,omitempty" yaml:"registered_at,omitempty" validate:"-" ui:"label=Registered,widget=readonly,group=Registration,order=55"`
	RegisteredTo *time.Time `json:"registered_until,omitempty" yaml:"registered_until,omitempty" validate:"-" ui:"label=Registered until,widget=datetime,group=Registration,order=60,help=Empty: until removed"`
	// Quarantine.
	Quarantined  bool       `json:"quarantined,omitempty" yaml:"quarantined,omitempty" validate:"-" ui:"label=In quarantine,group=Quarantine,order=70"`
	QuarantineBy string     `json:"quarantined_by,omitempty" yaml:"quarantined_by,omitempty" validate:"max=128" ui:"label=Quarantined by,group=Quarantine,order=75,help=A person or what raised it such as an IPS alert"`
	QuarantineAt *time.Time `json:"quarantined_at,omitempty" yaml:"quarantined_at,omitempty" validate:"-" ui:"label=Since,widget=readonly,group=Quarantine,order=80"`
	Reason       string     `json:"quarantine_reason,omitempty" yaml:"quarantine_reason,omitempty" validate:"max=256" ui:"label=Reason,group=Quarantine,order=85"`
	// Certificate binding: only this certificate (its issuing authority and
	// serial) may authenticate as this endpoint.
	CertIssuer Ref[CertificateAuthority] `json:"cert_issuer,omitzero" yaml:"cert_issuer,omitempty" validate:"-" ui:"label=Issued by,widget=ref-picker,ref=certificate_authority,role=trusts,group=Certificate,order=90"`
	CertSerial string                    `json:"cert_serial,omitempty" yaml:"cert_serial,omitempty" validate:"omitempty,max=64,hexadecimal" ui:"label=Certificate serial,group=Certificate,order=95,help=Hexadecimal"`
	Note       string                    `json:"note,omitempty" yaml:"note,omitempty" validate:"max=256" ui:"label=Note,order=100"`
}

func (NACEndpoint) Kind() Kind { return KindNACEndpoint }

// Registered says whether the endpoint is registered at t.
func (e *NACEndpoint) Registered(t time.Time) bool {
	if e.RegisteredAt == nil {
		return false
	}
	return e.RegisteredTo == nil || t.Before(*e.RegisteredTo)
}

// CertificateAuthority is an authority whose certificates are trusted:
// one of Testudo's own (internal/pki) or an existing PKI's (R11).
type CertificateAuthority struct {
	Meta   `yaml:",inline"`
	Source string `json:"source" yaml:"source" validate:"required,oneof=testudo external" ui:"label=Source,widget=select,order=10,help=testudo: one of this appliance's authorities. external: an existing PKI such as AD CS,fact=1"`
	// Testudo: the name of the internal/pki authority ("nac").
	Authority string `json:"authority,omitempty" yaml:"authority,omitempty" validate:"omitempty,objname" ui:"label=Authority,order=20,help=For testudo: nac issues client certificates"`
	// External: the chain, root last.
	ChainPEM string `json:"chain_pem,omitempty" yaml:"chain_pem,omitempty" validate:"max=65536" ui:"label=Certificates (PEM),widget=textarea,order=30,help=The issuing authority and those above it"`
	// Revocation.
	CRLURLs  []string `json:"crl_urls,omitempty" yaml:"crl_urls,omitempty" validate:"max=8,dive,url" ui:"label=CRL addresses,widget=list,list=text,group=Revocation,order=40,help=Empty: the CRL distribution points in its certificates"`
	OCSPURL  string   `json:"ocsp_url,omitempty" yaml:"ocsp_url,omitempty" validate:"omitempty,url" ui:"label=OCSP responder,group=Revocation,order=50,help=Empty: the address in its certificates; none: OCSP is not asked"`
	OCSP     bool     `json:"ocsp,omitempty" yaml:"ocsp,omitempty" validate:"-" ui:"label=Ask OCSP,group=Revocation,order=55"`
	CRLEvery string   `json:"crl_every,omitempty" yaml:"crl_every,omitempty" validate:"omitempty,duration" ui:"label=Fetch the CRL every,group=Revocation,order=60,help=At most this long; sooner when the CRL says so. Empty is 1h"`
	// Enrolment through this authority's EST service (proxy, R11).
	ESTURL        string          `json:"est_url,omitempty" yaml:"est_url,omitempty" validate:"omitempty,url,startswith=https://" ui:"label=EST service,group=Enrolment,order=70,help=Enrolments for this authority are passed on to its EST service"`
	ESTCredential Ref[Credential] `json:"est_credential,omitzero" yaml:"est_credential,omitempty" validate:"-" ui:"label=EST account,widget=ref-picker,ref=credential,role=authenticates_with,group=Enrolment,order=80"`
}

func (CertificateAuthority) Kind() Kind { return KindCertificateAuthority }

func (c *CertificateAuthority) Rules() []FieldError {
	switch {
	case c.Source == "testudo" && c.Authority == "":
		return []FieldError{{Field: "authority", Rule: "required", Message: "name the appliance's authority"}}
	case c.Source == "external" && c.ChainPEM == "":
		return []FieldError{{Field: "chain_pem", Rule: "required", Message: "an existing PKI needs its certificates"}}
	}
	return nil
}

// String names a scope for findings and logs.
func (s *NACScope) String() string { return fmt.Sprintf("%s (%s, %s)", s.Name, s.Applies, s.Mode) }
