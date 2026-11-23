// Package infra maps the network infrastructure from what its switches and
// firewalls report over SNMP (ADR 0018): their identity, their ports with
// state and VLAN configuration, their LLDP and CDP neighbours, the MACs they
// learned and their ARP tables. Read only: nothing is ever set on a device.
package infra

import "time"

// Device is what one device reported in one poll.
type Device struct {
	// ID is the device's key in the map: its LLDP chassis id, else its
	// system name, else the address it was polled at.
	ID       string    `json:"id"`
	Address  string    `json:"address"`
	Profile  string    `json:"profile"`
	PolledAt time.Time `json:"polled_at"`
	Took     string    `json:"took,omitempty"`

	System  System  `json:"system"`
	Chassis Chassis `json:"chassis"`
	// ChassisID is the LLDP chassis id (a MAC as aa:bb:..., or text).
	ChassisID string `json:"chassis_id,omitempty"`

	Addresses []IfAddress `json:"addresses,omitempty"`
	Ports     []Port      `json:"ports"`
	VLANs     []VLAN      `json:"vlans,omitempty"`
	Neighbors []Neighbor  `json:"neighbors,omitempty"`
	FDB       []FDBEntry  `json:"fdb,omitempty"`
	ARP       []ARPEntry  `json:"arp,omitempty"`
	// Missing names the tables the device does not have or refused.
	Missing []string `json:"missing,omitempty"`
}

// System is SNMPv2-MIB's system group.
type System struct {
	Name     string `json:"name,omitempty"`
	Descr    string `json:"descr,omitempty"`
	ObjectID string `json:"object_id,omitempty"`
	Location string `json:"location,omitempty"`
	Contact  string `json:"contact,omitempty"`
	Uptime   string `json:"uptime,omitempty"`
}

// Chassis is ENTITY-MIB's first chassis row.
type Chassis struct {
	Vendor   string `json:"vendor,omitempty"`
	Model    string `json:"model,omitempty"`
	Serial   string `json:"serial,omitempty"`
	Hardware string `json:"hardware,omitempty"`
	Firmware string `json:"firmware,omitempty"`
	Software string `json:"software,omitempty"`
}

// IfAddress is one of the device's own addresses.
type IfAddress struct {
	Address string `json:"address"` // CIDR
	IfIndex int    `json:"if_index,omitempty"`
}

// Port is one interface (IF-MIB) with its bridge and VLAN configuration.
type Port struct {
	IfIndex    int    `json:"if_index"`
	Name       string `json:"name"`
	Descr      string `json:"descr,omitempty"`
	Alias      string `json:"alias,omitempty"`
	Type       int    `json:"type,omitempty"` // IANAifType
	MAC        string `json:"mac,omitempty"`
	Admin      string `json:"admin,omitempty"` // up, down, testing
	Oper       string `json:"oper,omitempty"`  // up, down, ...
	SpeedMbps  uint64 `json:"speed_mbps,omitempty"`
	MTU        int    `json:"mtu,omitempty"`
	LastChange string `json:"last_change,omitempty"` // uptime at the last change
	// BridgePort is the port's number in BRIDGE-MIB, 0 when not bridged.
	BridgePort int   `json:"bridge_port,omitempty"`
	PVID       int   `json:"pvid,omitempty"`
	Untagged   []int `json:"untagged,omitempty"`
	Tagged     []int `json:"tagged,omitempty"`
}

// VLAN is one VLAN the device knows.
type VLAN struct {
	ID   int    `json:"id"`
	Name string `json:"name,omitempty"`
}

// Neighbor is a device seen on a port through LLDP or CDP.
type Neighbor struct {
	Protocol   string   `json:"protocol"` // lldp, cdp
	IfIndex    int      `json:"if_index,omitempty"`
	LocalPort  string   `json:"local_port,omitempty"`
	ChassisID  string   `json:"chassis_id,omitempty"`
	PortID     string   `json:"port_id,omitempty"`
	PortDescr  string   `json:"port_descr,omitempty"`
	SysName    string   `json:"sys_name,omitempty"`
	SysDescr   string   `json:"sys_descr,omitempty"`
	Caps       []string `json:"caps,omitempty"`
	Management []string `json:"management,omitempty"`
}

// FDBEntry is a MAC the device learned on a port.
type FDBEntry struct {
	MAC     string `json:"mac"`
	VLAN    int    `json:"vlan,omitempty"`
	IfIndex int    `json:"if_index,omitempty"`
	// Status: learned, self, mgmt, other.
	Status string `json:"status,omitempty"`
}

// ARPEntry is an address the device resolved.
type ARPEntry struct {
	IP      string `json:"ip"`
	MAC     string `json:"mac"`
	IfIndex int    `json:"if_index,omitempty"`
}

// Port returns the port with this ifIndex, or nil.
func (d *Device) Port(ifIndex int) *Port {
	for i := range d.Ports {
		if d.Ports[i].IfIndex == ifIndex {
			return &d.Ports[i]
		}
	}
	return nil
}
