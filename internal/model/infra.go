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
	_    KindDesc `kind:"name=snmp_profile,label=SNMP profile,group=discovery,perm=discovery.snmp_profile,ai=read+propose,risk=low" doc:"SNMPProfile is a way to ask devices over SNMP: SNMPv3 with a user and its keys (or v2c with a community). Its secrets are credentials."`
	Meta `yaml:",inline"`
	// SNMPVersion is not called Version: that is Meta's revision, which a
	// field of the same JSON name would hide (dateo/testudo#46).
	SNMPVersion    string          `json:"snmp_version" yaml:"snmp_version" validate:"required,oneof=v3 v2c" ui:"label=Version,widget=select,order=10,help=v3 with authentication and privacy; v2c only for gear that knows nothing else" doc:"V3 with authentication and privacy; v2c only for gear that knows nothing else." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	Username       string          `json:"username,omitempty" yaml:"username,omitempty" validate:"required_if=SNMPVersion v3,max=64" ui:"label=User,order=20" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"The SNMPv3 user devices are polled as."`
	SecurityLevel  string          `json:"security_level,omitempty" yaml:"security_level,omitempty" validate:"omitempty,oneof=authPriv authNoPriv" ui:"label=Security level,widget=select,order=30,help=Empty is authPriv" doc:"Empty is authPriv." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	AuthProtocol   string          `json:"auth_protocol,omitempty" yaml:"auth_protocol,omitempty" validate:"omitempty,oneof=SHA SHA-224 SHA-256 SHA-384 SHA-512" ui:"label=Authentication,widget=select,order=40,help=Empty is SHA; MD5 is not offered" doc:"Empty is SHA; MD5 is not offered." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	AuthCredential Ref[Credential] `json:"auth_credential,omitzero" yaml:"auth_credential,omitempty" validate:"-" ui:"label=Authentication password,widget=ref-picker,ref=credential,role=authenticates_with,order=50" ref:"role=authenticates_with" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"The credential with the SNMPv3 authentication password."`
	PrivProtocol   string          `json:"priv_protocol,omitempty" yaml:"priv_protocol,omitempty" validate:"omitempty,oneof=AES AES-192 AES-256 AES-192-C AES-256-C" ui:"label=Privacy,widget=select,order=60,help=Empty is AES; -C is the key extension Cisco uses; DES is not offered" doc:"Empty is AES; -C is the key extension Cisco uses; DES is not offered." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	PrivCredential Ref[Credential] `json:"priv_credential,omitzero" yaml:"priv_credential,omitempty" validate:"-" ui:"label=Privacy password,widget=ref-picker,ref=credential,role=authenticates_with,order=70" ref:"role=authenticates_with" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"The credential with the SNMPv3 privacy password."`
	Context        string          `json:"context,omitempty" yaml:"context,omitempty" validate:"max=64" ui:"label=Context,order=80" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"The SNMPv3 context polled; empty is the default context."`
	Community      Ref[Credential] `json:"community_credential,omitzero" yaml:"community_credential,omitempty" validate:"-" ui:"label=Community (v2c),widget=ref-picker,ref=credential,role=authenticates_with,order=90" ref:"role=authenticates_with" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"The credential with the SNMPv2c community."`
	Port           int             `json:"port,omitempty" yaml:"port,omitempty" validate:"omitempty,min=1,max=65535" ui:"label=Port,order=100,help=Empty is 161" doc:"Empty is 161." sensitive:"none" perm:"field=general" audit:"diff" ai:"read" unit:"none" format:"port"`
	Timeout        string          `json:"timeout,omitempty" yaml:"timeout,omitempty" validate:"omitempty,duration" ui:"label=Timeout,order=110,help=Per request; empty is 2s" doc:"Per request; empty is 2s." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	Retries        int             `json:"retries,omitempty" yaml:"retries,omitempty" validate:"min=0,max=5" ui:"label=Retries,order=120,help=Empty is 1" doc:"Empty is 1." sensitive:"none" perm:"field=general" audit:"diff" ai:"read" unit:"count"`
}

func (SNMPProfile) Kind() Kind { return KindSNMPProfile }

// KindSNMPProfile is the SNMP profile's kind.
const KindSNMPProfile Kind = "snmp_profile"

// Rules: v3 needs its keys; v2c its community.
func (p *SNMPProfile) Rules() []FieldError {
	var out []FieldError
	switch p.SNMPVersion {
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
	_               KindDesc `kind:"name=infra_discovery,label=Infrastructure discovery,group=discovery,perm=discovery.infra_discovery,ai=read+propose,risk=low" doc:"InfraDiscovery is what the node asks over SNMP, and how often: the devices at the seeds and, following their LLDP and CDP neighbours, the devices those name, within the networks given."`
	Meta            `yaml:",inline"`
	Enabled         bool               `json:"enabled" yaml:"enabled" validate:"-" ui:"label=Enabled,order=5" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"A disabled discovery polls no devices."`
	Seeds           []string           `json:"seeds" yaml:"seeds" validate:"required,min=1,max=64,dive,cidr_or_ip" ui:"label=Start at,widget=list,list=address,order=10,help=Addresses or networks of at most a /22 whose devices are asked first" doc:"Addresses or networks of at most a /22 whose devices are asked first." sensitive:"none" perm:"field=general" audit:"diff" ai:"read" format:"ip-or-cidr"`
	Networks        []string           `json:"networks,omitempty" yaml:"networks,omitempty" validate:"max=64,dive,cidr" ui:"label=Only within,widget=list,list=address,order=20,help=The networks a poll may go to; a neighbour elsewhere is drawn but not asked. Empty: the seeds" doc:"The networks a poll may go to; a neighbour elsewhere is drawn but not asked. Empty: the seeds." sensitive:"none" perm:"field=general" audit:"diff" ai:"read" format:"cidr"`
	Profiles        []Ref[SNMPProfile] `json:"profiles" yaml:"profiles" validate:"required,min=1,max=8" ui:"label=SNMP profiles,widget=ref-picker,ref=snmp_profile,role=authenticates_with,order=30,help=Tried in order; the first that answers is kept for the device" doc:"Tried in order; the first that answers is kept for the device." ref:"role=authenticates_with" sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	Every           string             `json:"every" yaml:"every" validate:"required,duration" ui:"label=Every,order=40,help=Such as 15m; at least 5m" doc:"Such as 15m; at least 5m." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	FollowNeighbors bool               `json:"follow_neighbors,omitempty" yaml:"follow_neighbors,omitempty" validate:"-" ui:"label=Follow neighbours,order=50,help=Also ask the management addresses LLDP and CDP name" doc:"Also ask the management addresses LLDP and CDP name." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	MaxDevices      int                `json:"max_devices,omitempty" yaml:"max_devices,omitempty" validate:"min=0,max=4096" ui:"label=Devices at most,order=60,help=Empty is 256" doc:"Empty is 256." sensitive:"none" perm:"field=general" audit:"diff" ai:"read" unit:"count"`
	AllowV2C        bool               `json:"allow_v2c,omitempty" yaml:"allow_v2c,omitempty" validate:"-" ui:"label=Allow SNMPv2c,order=70,help=SNMPv2c sends its community in clear text; without this a v2c profile is never used here" doc:"SNMPv2c sends its community in clear text; without this a v2c profile is never used here." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	CheckPublic     bool               `json:"check_public,omitempty" yaml:"check_public,omitempty" validate:"-" ui:"label=Check for community public,order=80,help=Once a day each device found is asked with the community public; an answer is a finding. Needs Allow SNMPv2c" doc:"Once a day each device found is asked with the community public; an answer is a finding. Needs Allow SNMPv2c." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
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
	_           KindDesc `kind:"name=device_class,label=Device class,group=discovery,perm=discovery.device_class,ai=read+propose,risk=low" doc:"DeviceClass is an operator's word on what a device or host of the infrastructure map is: its class, and a name to show for it. It matches by MAC, chassis id, address or system name."`
	Meta        `yaml:",inline"`
	Match       string `json:"match" yaml:"match" validate:"required,max=128" ui:"label=Device,order=10,help=Its MAC or chassis id or address or system name" doc:"Its MAC or chassis id or address or system name." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	Class       string `json:"class" yaml:"class" validate:"required,oneof=router switch firewall access-point wireless-controller load-balancer server workstation printer phone camera iot console-server storage hypervisor host other" ui:"label=Class,widget=select,order=20" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"What kind of device the class stands for, such as switch or printer; it picks the icon and the checks that apply."`
	DisplayName string `json:"display_name,omitempty" yaml:"display_name,omitempty" validate:"max=64" ui:"label=Name on the map,order=30,help=Empty: what the device calls itself" doc:"Empty: what the device calls itself." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
}

func (DeviceClass) Kind() Kind { return KindDeviceClass }

// KindDeviceClass is the device classification's kind.
const KindDeviceClass Kind = "device_class"

func init() {
	register("device-classes", "Device class", "discovery/device-classes", globalOny, func() Entity { return &DeviceClass{} })
	register("snmp-profiles", "SNMP profile", "discovery/snmp-profiles", globalOny, func() Entity { return &SNMPProfile{} })
	register("infra-discoveries", "Infrastructure discovery", "discovery/infrastructure", allLevels, func() Entity { return &InfraDiscovery{} })
}

// The network devices (docs/decisions/0022-network-devices.md,
// N6, N8): adopting a device, recording a decision about a finding, and
// the firmware the admin expects.

// NetworkDevice adopts a device a discovery found: it gets a name, a site,
// a role and a profile, and is read even outside the discoveries'
// networks, by the node of its site. What the device reports stays
// discovery data and attaches to it by the match.
type NetworkDevice struct {
	_       KindDesc `kind:"name=network_device,label=Network device,group=discovery,perm=discovery.network_device,ai=read+propose,risk=low" doc:"NetworkDevice adopts a device a discovery found: it gets a name, a site, a role and a profile, and is read even outside the discoveries' networks, by the node of its site. What the device reports stays discovery data and attaches to it by the match."`
	Meta    `yaml:",inline"`
	Match   string           `json:"match" yaml:"match" validate:"required,max=128" ui:"label=Device,order=10,help=Its LLDP chassis id (a MAC) or its management address" doc:"Its LLDP chassis id (a MAC) or its management address." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	Address string           `json:"address" yaml:"address" validate:"required,ip" ui:"label=Management address,order=20" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" format:"ip" doc:"The address the device is managed and polled at."`
	Site    Ref[Site]        `json:"site,omitzero" yaml:"site,omitempty" validate:"-" ui:"label=Site,widget=ref-picker,ref=site,role=belongs_to,order=30,help=The node of this site reads it; empty is any node that has a discovery for it" doc:"The node of this site reads it; empty is any node that has a discovery for it." ref:"role=belongs_to" sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	Profile Ref[SNMPProfile] `json:"profile" yaml:"profile" validate:"required" ui:"label=SNMP profile,widget=ref-picker,ref=snmp_profile,role=authenticates_with,order=40" ref:"role=authenticates_with" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"The SNMP profile the device is polled with."`
	// AllowV2C is needed for a v2c profile, as on a discovery (N2).
	AllowV2C bool   `json:"allow_v2c,omitempty" yaml:"allow_v2c,omitempty" validate:"-" ui:"label=Allow SNMPv2c,order=45,help=SNMPv2c sends its community in clear text; without this a v2c profile is not used" doc:"AllowV2C is needed for a v2c profile, as on a discovery (N2)." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	Role     string `json:"role,omitempty" yaml:"role,omitempty" validate:"omitempty,oneof=core distribution access access-point router firewall other" ui:"label=Role,widget=select,order=50,help=What it is for; the checks use it" doc:"What it is for; the checks use it." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	// Where the device is (ADR T6 in docs/development/design-system/topology): the topology
	// groups switches by building and floor, from these when they are set,
	// else from the device's sysLocation.
	Building string `json:"building,omitempty" yaml:"building,omitempty" validate:"max=64" ui:"label=Building,order=52,help=Groups it on the topology; empty: from its sysLocation such as Building B / Floor 2" doc:"Where the device is (ADR T6 in docs/development/design-system/topology): the topology groups switches by building and floor, from these when they are set, else from the device's sysLocation." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	Floor    string `json:"floor,omitempty" yaml:"floor,omitempty" validate:"max=64" ui:"label=Floor,order=54,help=Empty: from its sysLocation" doc:"Empty: from its sysLocation." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	Adapter  string `json:"adapter,omitempty" yaml:"adapter,omitempty" validate:"omitempty,oneof=generic cisco aruba-cx" ui:"label=Vendor adapter,widget=select,order=60,help=Empty: chosen by what the device reports" doc:"Empty: chosen by what the device reports." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	// Interval overrides (N3): a slow agent may need longer.
	StateEvery  string `json:"state_every,omitempty" yaml:"state_every,omitempty" validate:"omitempty,duration" ui:"label=Read the state every,group=Intervals,order=70,help=Default 1m" doc:"Interval overrides (N3): a slow agent may need longer." sensitive:"none" perm:"field=intervals" audit:"diff" ai:"read"`
	ConfigEvery string `json:"config_every,omitempty" yaml:"config_every,omitempty" validate:"omitempty,duration" ui:"label=Read the configuration every,group=Intervals,order=80,help=Default 15m" doc:"Default 15m." sensitive:"none" perm:"field=intervals" audit:"diff" ai:"read"`
}

func (NetworkDevice) Kind() Kind { return KindNetworkDevice }

// KindNetworkDevice is an adopted network device's kind.
const KindNetworkDevice Kind = "network_device"

// CheckException records "Mark as intended" for a finding of the checks
// against Testudo (N8): the finding is shown as intended, not raised.
type CheckException struct {
	_       KindDesc `kind:"name=check_exception,label=Intended finding,group=discovery,perm=discovery.check_exception,ai=read+propose,risk=low" doc:"CheckException records \"Mark as intended\" for a finding of the checks against Testudo (N8): the finding is shown as intended, not raised."`
	Meta    `yaml:",inline"`
	Check   string     `json:"check" yaml:"check" validate:"required,oneof=vlan-missing-on-trunk vlan-only-on-switch host-vlan-mismatch wlan-vlan-unreachable unknown-mac several-macs mac-moved half-duplex speed-below-capability errors-rising poe-budget snmp-public firmware-behind firmware-end-of-support" ui:"label=Check,widget=select,order=10" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"The network check this exception silences."`
	Subject string     `json:"subject" yaml:"subject" validate:"required,max=256" ui:"label=About,order=20,help=The finding's subject: a device or port or VLAN or MAC" doc:"The finding's subject: a device or port or VLAN or MAC." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	Reason  string     `json:"reason,omitempty" yaml:"reason,omitempty" validate:"max=500" ui:"label=Why,widget=textarea,order=30" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"Why the finding is accepted, for whoever reads it later."`
	Until   *time.Time `json:"until,omitempty" yaml:"until,omitempty" validate:"-" ui:"label=Until,widget=datetime,order=40,help=Empty: until removed" doc:"Empty: until removed." sensitive:"none" perm:"field=general" audit:"diff" ai:"read" format:"datetime"`
}

func (CheckException) Kind() Kind { return KindCheckException }

// KindCheckException is "Mark as intended"'s kind.
const KindCheckException Kind = "check_exception"

// FirmwareBaseline is the firmware the admin expects for a vendor's
// models (N8): the console runs offline and looks nothing up.
type FirmwareBaseline struct {
	_              KindDesc `kind:"name=firmware_baseline,label=Firmware baseline,group=discovery,perm=discovery.firmware_baseline,ai=read+propose,risk=low" doc:"FirmwareBaseline is the firmware the admin expects for a vendor's models (N8): the console runs offline and looks nothing up."`
	Meta           `yaml:",inline"`
	Vendor         string `json:"vendor" yaml:"vendor" validate:"required,max=64" ui:"label=Vendor,order=10,help=As the device reports it such as Cisco" doc:"As the device reports it such as Cisco." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	Models         string `json:"models" yaml:"models" validate:"required,max=128" ui:"label=Models,order=20,help=A pattern such as C9300-* (* is any text)" doc:"A pattern such as C9300-* (* is any text)." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	MinimumVersion string `json:"minimum_version,omitempty" yaml:"minimum_version,omitempty" validate:"max=64" ui:"label=At least version,order=30,help=Older firmware is a finding" doc:"Older firmware is a finding." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	EndOfSupport   string `json:"end_of_support,omitempty" yaml:"end_of_support,omitempty" validate:"omitempty,datetime=2006-01-02" ui:"label=End of support,order=40,help=After this date every such device is a finding" doc:"After this date every such device is a finding." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
}

func (FirmwareBaseline) Kind() Kind { return KindFirmwareBaseline }

// KindFirmwareBaseline is the firmware baseline's kind.
const KindFirmwareBaseline Kind = "firmware_baseline"

func init() {
	register("network-devices", "Network device", "discovery/network-devices", globalOny, func() Entity { return &NetworkDevice{} })
	register("check-exceptions", "Intended finding", "discovery/check-exceptions", globalOny, func() Entity { return &CheckException{} })
	register("firmware-baselines", "Firmware baseline", "discovery/firmware", globalOny, func() Entity { return &FirmwareBaseline{} })
}

// WirelessController is a controller the access point views read (network
// devices ADR N9), read only, with a read-only local account.
type WirelessController struct {
	_        KindDesc `kind:"name=wireless_controller,label=Wireless controller,group=discovery,perm=discovery.wireless_controller,ai=read+propose,risk=low" doc:"WirelessController is a controller the access point views read (network devices ADR N9), read only, with a read-only local account."`
	Meta     `yaml:",inline"`
	Enabled  bool            `json:"enabled" yaml:"enabled" validate:"-" ui:"label=Enabled,order=5" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"A disabled controller is not polled."`
	Type     string          `json:"type" yaml:"type" validate:"required,oneof=unifi" ui:"label=Controller,widget=select,order=10,help=UniFi Network (a controller or a UniFi OS console)" doc:"UniFi Network (a controller or a UniFi OS console)." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	URL      string          `json:"url" yaml:"url" validate:"required,url,startswith=https://,max=512" ui:"label=Address,order=20,help=Such as https://unifi.example.org:8443" doc:"Such as https://unifi.example.org:8443." sensitive:"none" perm:"field=general" audit:"diff" ai:"read" format:"url"`
	Site     string          `json:"site,omitempty" yaml:"site,omitempty" validate:"max=64" ui:"label=Site,order=30,help=The controller's short site name; empty is default" doc:"The controller's short site name; empty is default." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	Username string          `json:"username" yaml:"username" validate:"required,max=128" ui:"label=User,order=40,help=A local account with read-only rights" doc:"A local account with read-only rights." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	Password Ref[Credential] `json:"password_credential" yaml:"password_credential" validate:"required" ui:"label=Password,widget=ref-picker,ref=credential,role=authenticates_with,order=50" ref:"role=authenticates_with" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"The credential with the controller account's password."`
	// TLSFingerprint pins the controller's certificate (SHA-256 of its DER,
	// hex); empty trusts the system's CAs.
	TLSFingerprint string `json:"tls_fingerprint,omitempty" yaml:"tls_fingerprint,omitempty" validate:"omitempty,min=64,max=64,hexadecimal" ui:"label=Certificate fingerprint,order=60,help=SHA-256 of a self-signed certificate; empty trusts the system's CAs" doc:"TLSFingerprint pins the controller's certificate (SHA-256 of its DER, hex); empty trusts the system's CAs." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	Every          string `json:"every,omitempty" yaml:"every,omitempty" validate:"omitempty,duration" ui:"label=Every,order=70,help=Default 1m" doc:"Default 1m." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
}

func (WirelessController) Kind() Kind { return KindWirelessController }

// KindWirelessController is a wireless controller's kind.
const KindWirelessController Kind = "wireless_controller"

func init() {
	register("wireless-controllers", "Wireless controller", "discovery/wireless-controllers", allLevels, func() Entity { return &WirelessController{} })
}
