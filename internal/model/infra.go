package model

import (
	"net/netip"
	"time"
)

// Infrastructure discovery over SNMP (ADR 0018): how to ask the switches
// and firewalls (SNMPProfile), and what to ask (InfraDiscovery).

// SNMPProfile is a way to ask devices over SNMP: SNMPv3 with a user and
// its keys (or v2c with a community). Its secrets are credentials.
type SNMPProfile struct {
	Meta           `yaml:",inline"`
	Version        string          `json:"version" yaml:"version" validate:"required,oneof=v3 v2c" ui:"label=Version,widget=select,order=10,help=v3 with authentication and privacy; v2c only for gear that knows nothing else"`
	Username       string          `json:"username,omitempty" yaml:"username,omitempty" validate:"required_if=Version v3,max=64" ui:"label=User,order=20"`
	SecurityLevel  string          `json:"security_level,omitempty" yaml:"security_level,omitempty" validate:"omitempty,oneof=authPriv authNoPriv" ui:"label=Security level,widget=select,order=30,help=Empty is authPriv"`
	AuthProtocol   string          `json:"auth_protocol,omitempty" yaml:"auth_protocol,omitempty" validate:"omitempty,oneof=SHA SHA-224 SHA-256 SHA-384 SHA-512" ui:"label=Authentication,widget=select,order=40,help=Empty is SHA; MD5 is not offered"`
	AuthCredential Ref[Credential] `json:"auth_credential,omitzero" yaml:"auth_credential,omitempty" validate:"-" ui:"label=Authentication password,widget=ref-picker,ref=credential,role=authenticates_with,order=50"`
	PrivProtocol   string          `json:"priv_protocol,omitempty" yaml:"priv_protocol,omitempty" validate:"omitempty,oneof=AES AES-192 AES-256" ui:"label=Privacy,widget=select,order=60,help=Empty is AES; DES is not offered"`
	PrivCredential Ref[Credential] `json:"priv_credential,omitzero" yaml:"priv_credential,omitempty" validate:"-" ui:"label=Privacy password,widget=ref-picker,ref=credential,role=authenticates_with,order=70"`
	Context        string          `json:"context,omitempty" yaml:"context,omitempty" validate:"max=64" ui:"label=Context,order=80"`
	Community      Ref[Credential] `json:"community_credential,omitzero" yaml:"community_credential,omitempty" validate:"-" ui:"label=Community (v2c),widget=ref-picker,ref=credential,role=authenticates_with,order=90"`
	Port           int             `json:"port,omitempty" yaml:"port,omitempty" validate:"omitempty,min=1,max=65535" ui:"label=Port,order=100,help=Empty is 161"`
	Timeout        string          `json:"timeout,omitempty" yaml:"timeout,omitempty" validate:"omitempty,duration" ui:"label=Timeout,order=110,help=Per request; empty is 2s"`
	Retries        int             `json:"retries,omitempty" yaml:"retries,omitempty" validate:"min=0,max=5" ui:"label=Retries,order=120,help=Empty is 1"`
}

func (SNMPProfile) Kind() Kind { return KindSNMPProfile }

// KindSNMPProfile is the SNMP profile's kind.
const KindSNMPProfile Kind = "snmp_profile"

// Rules: v3 needs its keys; v2c its community.
func (p *SNMPProfile) Rules() []FieldError {
	var out []FieldError
	switch p.Version {
	case "v3":
		if p.AuthCredential.IsZero() {
			out = append(out, FieldError{Field: "auth_credential", Rule: "required", Message: "SNMPv3 needs the authentication password"})
		}
		if p.SecurityLevel != "authNoPriv" && p.PrivCredential.IsZero() {
			out = append(out, FieldError{Field: "priv_credential", Rule: "required", Message: "authPriv needs the privacy password"})
		}
	case "v2c":
		if p.Community.IsZero() {
			out = append(out, FieldError{Field: "community_credential", Rule: "required", Message: "v2c needs the community"})
		}
	}
	return out
}

// InfraDiscovery is what the node asks over SNMP, and how often: the
// devices at the seeds and, following their LLDP and CDP neighbours, the
// devices those name, within the networks given.
type InfraDiscovery struct {
	Meta            `yaml:",inline"`
	Enabled         bool               `json:"enabled" yaml:"enabled" validate:"-" ui:"label=Enabled,order=5"`
	Seeds           []string           `json:"seeds" yaml:"seeds" validate:"required,min=1,max=64,dive,cidr_or_ip" ui:"label=Start at,widget=list,order=10,help=Addresses or networks of at most a /22 whose devices are asked first"`
	Networks        []string           `json:"networks,omitempty" yaml:"networks,omitempty" validate:"max=64,dive,cidr" ui:"label=Only within,widget=list,order=20,help=The networks a poll may go to; a neighbour elsewhere is drawn but not asked. Empty: the seeds"`
	Profiles        []Ref[SNMPProfile] `json:"profiles" yaml:"profiles" validate:"required,min=1,max=8" ui:"label=SNMP profiles,widget=ref-picker,ref=snmp_profile,role=authenticates_with,order=30,help=Tried in order; the first that answers is kept for the device"`
	Every           string             `json:"every" yaml:"every" validate:"required,duration" ui:"label=Every,order=40,help=Such as 15m; at least 5m"`
	FollowNeighbors bool               `json:"follow_neighbors,omitempty" yaml:"follow_neighbors,omitempty" validate:"-" ui:"label=Follow neighbours,order=50,help=Also ask the management addresses LLDP and CDP name"`
	MaxDevices      int                `json:"max_devices,omitempty" yaml:"max_devices,omitempty" validate:"min=0,max=4096" ui:"label=Devices at most,order=60,help=Empty is 256"`
}

func (InfraDiscovery) Kind() Kind { return KindInfraDiscovery }

// KindInfraDiscovery is the infrastructure discovery's kind.
const KindInfraDiscovery Kind = "infra_discovery"

// Rules: at most every 5 minutes, and seeds no wider than a /22.
func (d *InfraDiscovery) Rules() []FieldError {
	var out []FieldError
	if e, err := time.ParseDuration(d.Every); err == nil && e < 5*time.Minute {
		out = append(out, FieldError{Field: "every", Rule: "min", Message: "a discovery runs at most every 5 minutes"})
	}
	for _, s := range d.Seeds {
		if p, err := netip.ParsePrefix(s); err == nil && p.Addr().Is4() && p.Bits() < 22 {
			out = append(out, FieldError{Field: "seeds", Rule: "max", Message: s + " is larger than a /22"})
		}
	}
	return out
}

// DeviceClass is an operator's word on what a device or host of the
// infrastructure map is: its class, and a name to show for it. It matches
// by MAC, chassis id, address or system name.
type DeviceClass struct {
	Meta        `yaml:",inline"`
	Match       string `json:"match" yaml:"match" validate:"required,max=128" ui:"label=Device,order=10,help=Its MAC or chassis id or address or system name"`
	Class       string `json:"class" yaml:"class" validate:"required,oneof=router switch firewall access-point wireless-controller load-balancer server workstation printer phone camera iot console-server storage hypervisor host other" ui:"label=Class,widget=select,order=20"`
	DisplayName string `json:"display_name,omitempty" yaml:"display_name,omitempty" validate:"max=64" ui:"label=Name on the map,order=30,help=Empty: what the device calls itself"`
}

func (DeviceClass) Kind() Kind { return KindDeviceClass }

// KindDeviceClass is the device classification's kind.
const KindDeviceClass Kind = "device_class"

func init() {
	register("device-classes", "Device class", "discovery/device-classes", globalOny, func() Entity { return &DeviceClass{} })
	register("snmp-profiles", "SNMP profile", "discovery/snmp-profiles", globalOny, func() Entity { return &SNMPProfile{} })
	register("infra-discoveries", "Infrastructure discovery", "discovery/infrastructure", allLevels, func() Entity { return &InfraDiscovery{} })
}
