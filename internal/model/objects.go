package model

// Hosts, services and their groups (ADR 0009): a purpose defined once and
// referenced by every rule that serves it.

const (
	KindHost         Kind = "host"
	KindHostGroup    Kind = "host_group"
	KindService      Kind = "service"
	KindServiceGroup Kind = "service_group"
)

func init() {
	register("hosts", "Host", "objects/hosts", allLevels, func() Entity { return &Host{} })
	register("host-groups", "Host group", "objects/host-groups", allLevels, func() Entity { return &HostGroup{} })
	register("services", "Service", "objects/services", allLevels, func() Entity { return &Service{} })
	register("service-groups", "Service group", "objects/service-groups", allLevels, func() Entity { return &ServiceGroup{} })
}

// Host is an address object: one machine or network by its addresses, its
// DNS names, or both. A name is resolved through the node's resolver and
// its addresses follow the answers.
type Host struct {
	Meta      `yaml:",inline"`
	Addresses []string `json:"addresses,omitempty" yaml:"addresses,omitempty" validate:"max=256,dive,hostaddr" ui:"label=Addresses,widget=list,list=address,order=10,help=Addresses or networks or ranges such as 10.0.0.10-10.0.0.20; IPv4 and IPv6,fact=1"`
	FQDNs     []string `json:"fqdns,omitempty" yaml:"fqdns,omitempty" validate:"max=16,dive,hostname_rfc1123" ui:"label=DNS names,widget=list,list=fqdn,order=20,help=Resolved through the node's resolver and followed as the answers change; a name with a wildcard is not supported,fact=2"`
	MAC       string   `json:"mac,omitempty" yaml:"mac,omitempty" validate:"omitempty,mac" ui:"label=Hardware address,order=30,fact=3"`
	Tags      []string `json:"tags,omitempty" yaml:"tags,omitempty" validate:"max=32,dive,objname" ui:"label=Tags,widget=list,list=text,order=40"`
}

func (Host) Kind() Kind { return KindHost }

// HostGroup is a named set of hosts and host groups.
type HostGroup struct {
	Meta    `yaml:",inline"`
	Members []ObjRef `json:"members,omitempty" yaml:"members,omitempty" validate:"max=256" ui:"label=Members,widget=ref-picker,ref=host|host_group,role=includes,order=10,fact=1"`
	Tags    []string `json:"tags,omitempty" yaml:"tags,omitempty" validate:"max=32,dive,objname" ui:"label=Tags,widget=list,list=text,order=40"`
}

func (HostGroup) Kind() Kind { return KindHostGroup }

// Service is a protocol and its ports. Bound to hosts it is one
// application on those servers ("web-1 HTTPS 8443/tcp").
type Service struct {
	Meta        `yaml:",inline"`
	Protocol    string   `json:"protocol" yaml:"protocol" validate:"required,oneof=tcp udp tcp+udp sctp icmp icmpv6 any" ui:"label=Protocol,widget=select,order=10,fact=1"`
	Ports       []string `json:"ports,omitempty" yaml:"ports,omitempty" validate:"max=64,dive,portrange" ui:"label=Ports,widget=list,list=port-range,order=20,help=Destination ports and ranges such as 8000-8100,fact=2"`
	SourcePorts []string `json:"source_ports,omitempty" yaml:"source_ports,omitempty" validate:"max=16,dive,portrange" ui:"label=Source ports,widget=list,list=port-range,order=30"`
	ICMPType    string   `json:"icmp_type,omitempty" yaml:"icmp_type,omitempty" validate:"omitempty,max=32" ui:"label=ICMP type,order=40,help=For ICMP: a name such as echo-request or a number"`
	Hosts       []ObjRef `json:"hosts,omitempty" yaml:"hosts,omitempty" validate:"max=64" ui:"label=On hosts,widget=ref-picker,ref=host|host_group,role=runs_on,order=50,help=Bound to hosts it is this application on these servers"`
	Tags        []string `json:"tags,omitempty" yaml:"tags,omitempty" validate:"max=32,dive,objname" ui:"label=Tags,widget=list,list=text,order=60"`
}

func (Service) Kind() Kind { return KindService }

// ServiceGroup is a named set of services, service groups and entries of
// the built-in catalogue, for one purpose.
type ServiceGroup struct {
	Meta    `yaml:",inline"`
	Members []ObjRef `json:"members,omitempty" yaml:"members,omitempty" validate:"max=256" ui:"label=Members,widget=ref-picker,ref=service|service_group,role=includes,order=10"`
	Catalog []string `json:"catalog,omitempty" yaml:"catalog,omitempty" validate:"max=128,dive,max=64" ui:"label=Built-in services,widget=catalog-picker,order=20,help=Names from the service catalogue such as HTTPS or DNS"`
	Tags    []string `json:"tags,omitempty" yaml:"tags,omitempty" validate:"max=32,dive,objname" ui:"label=Tags,widget=list,list=text,order=40"`
}

func (ServiceGroup) Kind() Kind { return KindServiceGroup }
