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
	_         KindDesc `kind:"name=host,label=Host,group=objects,perm=objects.host,ai=read+propose,risk=low" doc:"Host is an address object: one machine or network by its addresses, its DNS names, or both. A name is resolved through the node's resolver and its addresses follow the answers."`
	Meta      `yaml:",inline"`
	Addresses []string `json:"addresses,omitempty" yaml:"addresses,omitempty" validate:"max=256,dive,hostaddr" ui:"label=Addresses,widget=list,list=address,order=10,help=Addresses or networks or ranges such as 10.0.0.10-10.0.0.20; IPv4 and IPv6,fact=1" doc:"Addresses or networks or ranges such as 10.0.0.10-10.0.0.20; IPv4 and IPv6." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	FQDNs     []string `json:"fqdns,omitempty" yaml:"fqdns,omitempty" validate:"max=16,dive,hostname_rfc1123" ui:"label=DNS names,widget=list,list=fqdn,order=20,help=Resolved through the node's resolver and followed as the answers change; a name with a wildcard is not supported,fact=2" doc:"Resolved through the node's resolver and followed as the answers change; a name with a wildcard is not supported." sensitive:"none" perm:"field=general" audit:"diff" ai:"read" format:"fqdn"`
	MAC       string   `json:"mac,omitempty" yaml:"mac,omitempty" validate:"omitempty,mac" ui:"label=Hardware address,order=30,fact=3" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" format:"mac" doc:"The host's hardware address; used to find it on the network and for DHCP."`
	Tags      []string `json:"tags,omitempty" yaml:"tags,omitempty" validate:"max=32,dive,objname" ui:"label=Tags,widget=list,list=text,order=40" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"Words for grouping and filtering hosts."`
	// Devices are the inventory's devices this host is (J6 of
	// docs/development/testing/journeys.md): the link holds when the device's
	// address or private MAC changes.
	Devices []string `json:"devices,omitempty" yaml:"devices,omitempty" validate:"max=16,dive,deviceid" ui:"label=Devices,widget=list,list=text,order=45,help=The inventory's devices this host is; set when a device is made a host" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" format:"uuid" doc:"The inventory's devices this host is; set when a device is made a host."`
}

func (Host) Kind() Kind { return KindHost }

// HostGroup is a named set of hosts and host groups.
type HostGroup struct {
	_       KindDesc `kind:"name=host_group,label=Host group,group=objects,perm=objects.host_group,ai=read+propose,risk=low" doc:"HostGroup is a named set of hosts and host groups."`
	Meta    `yaml:",inline"`
	Members []ObjRef `json:"members,omitempty" yaml:"members,omitempty" validate:"max=256" ui:"label=Members,widget=ref-picker,ref=host|host_group,role=includes,order=10,fact=1" ref:"role=includes" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"The hosts, host groups and networks in the group."`
	Tags    []string `json:"tags,omitempty" yaml:"tags,omitempty" validate:"max=32,dive,objname" ui:"label=Tags,widget=list,list=text,order=40" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"Words for grouping and filtering host groups."`
}

func (HostGroup) Kind() Kind { return KindHostGroup }

// Service is a protocol and its ports. Bound to hosts it is one
// application on those servers ("web-1 HTTPS 8443/tcp").
type Service struct {
	_           KindDesc `kind:"name=service,label=Service,group=objects,perm=objects.service,ai=read+propose,risk=low" doc:"Service is a protocol and its ports. Bound to hosts it is one application on those servers (\"web-1 HTTPS 8443/tcp\")."`
	Meta        `yaml:",inline"`
	Protocol    string   `json:"protocol" yaml:"protocol" validate:"required,oneof=tcp udp tcp+udp sctp icmp icmpv6 any" ui:"label=Protocol,widget=select,order=10,fact=1" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"The protocol of the service."`
	Ports       []string `json:"ports,omitempty" yaml:"ports,omitempty" validate:"max=64,dive,portrange" ui:"label=Ports,widget=list,list=port-range,order=20,help=Destination ports and ranges such as 8000-8100,fact=2" doc:"Destination ports and ranges such as 8000-8100." sensitive:"none" perm:"field=general" audit:"diff" ai:"read" format:"port-range"`
	SourcePorts []string `json:"source_ports,omitempty" yaml:"source_ports,omitempty" validate:"max=16,dive,portrange" ui:"label=Source ports,widget=list,list=port-range,order=30" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" format:"port-range" doc:"Source ports the service matches; empty matches any."`
	ICMPType    string   `json:"icmp_type,omitempty" yaml:"icmp_type,omitempty" validate:"omitempty,max=32" ui:"label=ICMP type,order=40,help=For ICMP: a name such as echo-request or a number" doc:"For ICMP: a name such as echo-request or a number." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	Hosts       []ObjRef `json:"hosts,omitempty" yaml:"hosts,omitempty" validate:"max=64" ui:"label=On hosts,widget=ref-picker,ref=host|host_group,role=runs_on,order=50,help=Bound to hosts it is this application on these servers" doc:"Bound to hosts it is this application on these servers." ref:"role=runs_on" sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	Tags        []string `json:"tags,omitempty" yaml:"tags,omitempty" validate:"max=32,dive,objname" ui:"label=Tags,widget=list,list=text,order=60" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"Words for grouping and filtering services."`
}

func (Service) Kind() Kind { return KindService }

// ServiceGroup is a named set of services, service groups and entries of
// the built-in catalogue, for one purpose.
type ServiceGroup struct {
	_       KindDesc `kind:"name=service_group,label=Service group,group=objects,perm=objects.service_group,ai=read+propose,risk=low" doc:"ServiceGroup is a named set of services, service groups and entries of the built-in catalogue, for one purpose."`
	Meta    `yaml:",inline"`
	Members []ObjRef `json:"members,omitempty" yaml:"members,omitempty" validate:"max=256" ui:"label=Members,widget=ref-picker,ref=service|service_group,role=includes,order=10" ref:"role=includes" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"The services and service groups in the group."`
	Catalog []string `json:"catalog,omitempty" yaml:"catalog,omitempty" validate:"max=128,dive,max=64" ui:"label=Built-in services,widget=catalog-picker,order=20,help=Names from the service catalogue such as HTTPS or DNS" doc:"Names from the service catalogue such as HTTPS or DNS." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	Tags    []string `json:"tags,omitempty" yaml:"tags,omitempty" validate:"max=32,dive,objname" ui:"label=Tags,widget=list,list=text,order=40" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"Words for grouping and filtering service groups."`
}

func (ServiceGroup) Kind() Kind { return KindServiceGroup }
