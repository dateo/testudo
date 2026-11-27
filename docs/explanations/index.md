# Explanation

* [802.1X, EAP and MAC authentication](8021x-and-eap.md) - How a switch port asks a RADIUS server whether a device may join, what EAP-TLS and PEAP are, why MAB is weaker, and how a VLAN is assigned.
* [Connection tracking](connection-tracking.md) - How the kernel remembers connections so that a firewall can be stateful, what the states mean, and how Testudo uses and syncs the table.
* [Consensus and quorum](consensus-and-quorum.md) - Why a cluster needs a majority to change its configuration, what a voter and a witness are, and what happens when the majority is lost.
* [DHCP, router advertisements and SLAAC](dhcp-and-slaac.md) - How devices get addresses: the DHCP exchange, relays, reservations and leases, and IPv6's router advertisements, SLAAC, DHCPv6 and prefix delegation.
* [DNS](dns.md) - How a name becomes an address, recursive resolution against forwarding, DNSSEC, local zones and response policy zones, and why flows need DNS.
* [Flows](flows.md) - What a flow is, why Testudo stores flows instead of packets, where flows come from, and what a flow knows about its two ends.
* [Intrusion detection and prevention](ids-and-ips.md) - IDS against IPS, signatures and protocol detection, inline inspection through NFQUEUE, fail-open against fail-closed, and dropping early in the driver.
* [Network address translation](nat.md) - Source NAT, masquerading, destination NAT and one-to-one NAT: what each rewrites, where in the packet's path, and how Testudo renders them.
* [Routing, OSPF and BGP](routing-bgp-ospf.md) - How a router picks the next hop, static routes against dynamic routing, and what OSPF and BGP are each for.
* [VPNs: WireGuard and IPsec](vpns-wireguard-and-ipsec.md) - What a VPN tunnel does, how WireGuard's keys and allowed IPs route traffic, how IKEv2 and IPsec security associations work, and when Testudo uses which.
* [VRRP and high availability](vrrp-and-ha.md) - How two firewalls share addresses with VRRP, why connection state must be synchronised, and what split brain and fencing are.
* [Zones and policies](zones-and-policies.md) - Why a firewall groups interfaces into zones, how rules between zones are evaluated, and what default-deny means in Testudo.
