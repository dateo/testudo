# Glossary Term

* [Access grant](access-grant.md) - Time-limited access of a user to a resource, rendered into firewall rules for the user's devices (WireGuard peers, or their devices in the policy's zones) and removed, with its sessions, when it ends.
* [AF_PACKET](af-packet.md) - The Linux socket family that lets a program read the packets of an interface; Testudo's capture uses it without libpcap.
* [Alert](alert.md) - A recorded anomaly or event with a severity: INFO, WARN, ERROR or CRITICAL.
* [Allow](allow.md) - The verdict that lets a packet through.
* [Anomaly](anomaly.md) - A measurement over its threshold (loss, latency, jitter, retransmissions, a stale handshake).
* [Applied](applied.md) - The state of a change the node runs; the others are Pending and Failed.
* [ARP](arp.md) - Address Resolution Protocol: finds the MAC address that belongs to an IPv4 address on the local network; one of Testudo's passive sources of devices.
* [Binding](binding.md) - A record that an address belonged to a device, host, lease, peer or user from one time to another; flows are resolved through bindings as of their time.
* [Block](block.md) - The verdict that discards a packet without an answer; Reject discards it and answers.
* [Break-glass](break-glass.md) - Emergency access without approval: for the console, a host account in `testudo-admin` or root on the control socket; for resources, an administrator's grant of at most four hours that raises a WARN.
* [Bridge](bridge.md) - A virtual switch inside Linux that joins interfaces into one network segment.
* [Broadcast](broadcast.md) - An address that reaches every device of a subnet; ARP requests and DHCP discovers are broadcasts and do not cross routers.
* [Capabilities](capabilities.md) - Linux privileges split into parts (`CAP_NET_ADMIN`, `CAP_NET_RAW`, …) so a process needs only the ones it uses; Testudo's helper keeps only those.
* [Chain](chain.md) - An ordered list of nftables rules attached to a point in the packet's path: input (to the firewall), forward (through it), output (from it).
* [Change set](change-set.md) - Several model changes collected and applied together, confirmed or rolled back as one.
* [Cluster](cluster.md) - Nodes that share the model through Raft; changes need a majority of voters.
* [Commit-confirm](commit-confirm.md) - Every change applies at once and rolls back after 60 seconds unless confirmed.
* [Connection tracking](connection-tracking.md) - The kernel's table of connections that makes a firewall stateful.
* [Credential](credential.md) - A secret of the model (a password, a key, a shared secret) kept in the secret store; objects refer to it and never hold the secret themselves.
* [Default-deny](default-deny.md) - A policy that blocks whatever no rule allows; Testudo always keeps established connections, loopback, ICMP, SSH, the console and the cluster's ports open.
* [Device](device.md) - Something Testudo has observed on the network, keyed by its MAC address, with the evidence each source gave about it.
* [dnstap](dnstap.md) - A format in which a DNS server logs its queries and answers; Unbound writes it so flows can carry the name asked for.
* [Drift](drift.md) - The kernel or a daemon differing from what the model says; the firewall checks every 30 seconds and loads the model again.
* [Dynamic list](dynamic-list.md) - A list whose entries come from outside: a threat feed, a GeoIP country, a cloud provider's ranges or a URL table.
* [EAP-TLS](eap-tls.md) - 802.1X with certificates on both sides; the recommended method.
* [Early drop](early-drop.md) - Dropping packets from listed sources in the network driver, before the firewall, with an XDP program.
* [Emergency override](emergency-override.md) - A local change at a site cut off from the cluster, made by a break-glass administrator and kept visible until resolved.
* [Endpoint](endpoint.md) - The device that asks to join the network.
* [Evidence](evidence.md) - One fact about a device from one source (DHCP, ARP, LLDP, SNMP, nmap, NAC, a switch's MAC table) with its time and confidence.
* [Fabric](fabric.md) - The tunnels and BGP sessions between sites, built from the model.
* [Fencing](fencing.md) - Powering a failed node off through its management controller before taking over, so two nodes never both claim the addresses.
* [Firewall](firewall.md) - What decides which packets may pass between networks; in Testudo the model rendered into one nftables table.
* [Flow](flow.md) - The summary of one conversation: its two ends, protocol and ports, times and byte counts.
* [Gateway](gateway.md) - The router a device sends traffic to when the destination is not on its own subnet; DHCP hands it out.
* [HA pair](ha-pair.md) - Two nodes of a site that share virtual addresses and their sessions; one is active, one standby.
* [Hairpin NAT](hairpin-nat.md) - Translating traffic from inside to a public address that is forwarded back inside, so the reply returns through the firewall.
* [Handshake](handshake.md) - WireGuard's key exchange, repeated about every two minutes while there is traffic; its age is the tunnel's health signal.
* [Host group](host-group.md) - A named set of hosts and networks used in rules.
* [Host](host.md) - An object for one machine you know: its addresses, names and MAC; rules, DNS records, reservations and port forwards can name it and follow it.
* [ICMP](icmp.md) - The control protocol of IP: echo requests (`ping`), unreachable messages and the errors that path MTU discovery needs; Testudo's filter always lets it through.
* [Interface](interface.md) - A network attachment of a node: a physical port (`eth0`), Wi-Fi, a VLAN, a bond, a bridge or a tunnel (`wg0`); in the model an interface object configures one device.
* [IP address](ip-address.md) - The address of a device's interface on a network: 32 bits for IPv4 (`192.168.1.10`), 128 bits for IPv6 (`2001:db8::10`).
* [IPS](ips.md) - Intrusion prevention system: inspects the content of traffic inline and drops what its signatures match; an IDS only reports.
* [Jitter](jitter.md) - How much the round-trip time varies; high jitter hurts voice and video; the default threshold is 20 ms.
* [LLDP](lldp.md) - Link Layer Discovery Protocol: switches and devices announce their name, port and capabilities to their neighbours; Testudo reads it to place devices on switch ports.
* [Logging](logging.md) - Recording packets a rule matched: off, new connections only, or all.
* [Loopback](loopback.md) - The interface through which a machine talks to itself (`127.0.0.1`, `::1`); always allowed by Testudo's filter.
* [MAB](mab.md) - MAC authentication bypass: a switch sends a device's MAC address as its identity, for devices without 802.1X.
* [MAC address](mac-address.md) - The hardware address of a network interface (`aa:bb:cc:dd:ee:ff`), used on the local network segment only; Testudo keys devices by it.
* [Masquerade](masquerade.md) - Source NAT to the address of the outgoing interface, for uplinks whose address can change.
* [mDNS](mdns.md) - Multicast DNS: devices announce their names and services on the local network without a DNS server; a passive source of device names.
* [Merge](merge.md) - Joining device records that are the same machine (a laptop on Wi-Fi and cable), keeping all evidence; it can be undone.
* [Model](model.md) - The configuration of every object of the network in one replicated store; everything Testudo applies is rendered from it.
* [Monitor mode](monitor-mode.md) - A scope of network access that allows every device and records what Enforce would have done.
* [NAT](nat.md) - Network address translation: rewriting addresses and ports of packets as they pass.
* [Netlink](netlink.md) - The socket interface through which Linux programs configure and watch the network stack.
* [Network access](network-access.md) - Deciding per device and port which role a device gets when it joins the network.
* [Node](node.md) - One Testudo machine of the model, with its name, address and site.
* [Object](object.md) - One entry of the model, of one type (kind), with a stable ID, a name, a version and a scope.
* [Packet loss](packet-loss.md) - The share of packets that never arrive; the default threshold is 2 %.
* [Packet](packet.md) - A small unit of data sent across a network; files and conversations travel as many packets that are put together again at the other end.
* [PCAP](pcap.md) - The file format of captured packets that tcpdump and Wireshark read and write; Testudo captures only on purpose.
* [Peer](peer.md) - A WireGuard device of a tunnel, known by its public key and naming the user it belongs to.
* [Port forward](port-forward.md) - Destination NAT of a port outside to a server inside, together with the rule that lets the sources in.
* [Port](port.md) - A number from 0 to 65535 that names which program on a host a TCP or UDP packet is for: 443 for HTTPS, 53 for DNS, 22 for SSH.
* [Privileged helper](privileged-helper.md) - The small process that holds the privileges and runs the narrow, audited operations the engine asks for.
* [Protocol](protocol.md) - The rules two programs agree to speak; on the network layer usually TCP, UDP or ICMP.
* [Quarantine](quarantine.md) - The built-in role of devices Testudo has quarantined: a remediation page only.
* [Quorum](quorum.md) - A majority of voters; without it the model takes no changes.
* [RADIUS client](radius-client.md) - The switch, access point or controller that asks Testudo whether a device may join.
* [Re-authenticate](re-authenticate.md) - Asking the switch to run a device's authentication again, so a new role applies.
* [Reference](reference.md) - An object naming another by its ID; references are shown as Uses and Used by, and an object still used cannot be deleted.
* [Registration](registration.md) - The built-in role of unknown devices: the captive portal only.
* [Renderer](renderer.md) - The code that turns model objects into one daemon's configuration (nftables, FRR, Kea, …) without touching the system.
* [Replay](replay.md) - Stepping through a past period: flows, DNS, alerts and route changes on one timeline.
* [Retransmission](retransmission.md) - A TCP segment sent again because it was lost; many retransmissions point at a lossy path; the default threshold is 5 %.
* [Role](role.md) - What network access gives a device: a zone, and through it the VLAN Testudo picks per switch and site.
* [Routing table](routing-table.md) - The list that tells a router which next hop and interface to use for each destination prefix; the longest matching prefix wins.
* [RTT](rtt.md) - Round-trip time: how long a packet takes to reach the other side and its answer to come back; the default threshold is 150 ms.
* [Rule](rule.md) - A filter rule of the model: from where to where, which service, Allow, Block or Reject, ordered by its sequence number; its ID is the comment of its kernel rule.
* [Scope](scope.md) - Where an object applies: global, one site or one node; overrides replace fields at a site or node.
* [Secret store](secret-store.md) - The node's store of private keys, password hashes, TOTP secrets and credentials, outside the model, the logs and the database.
* [Service](service.md) - A named protocol and port set (HTTPS: TCP 443) used in rules; a service can also say which hosts run it.
* [Session](session.md) - One tracked connection of the firewall: its two ends, its state and its timeout.
* [Site](site.md) - A place with its nodes; scopes and overrides can name it.
* [SNMP](snmp.md) - Simple Network Management Protocol: the standard way to read the state of network equipment.
* [Stage](stage.md) - The code that checks a rendered configuration with the daemon's dry run and applies it through the helper; stages run in a fixed order.
* [Subnet](subnet.md) - A range of addresses that share one local network, written with a prefix: `192.168.1.0/24` is `192.168.1.0` to `192.168.1.255`.
* [Sync link](sync-link.md) - The dedicated link between the nodes of a pair for VRRP, session sync and DHCP failover.
* [TCP](tcp.md) - The reliable transport protocol: both sides confirm what arrived and resend what was lost; used by the web, SSH and file transfer.
* [Threat list](threat-list.md) - A list of addresses or names known to be hostile, imported from an intelligence source and used in rules, DNS filtering and early drop.
* [Throughput](throughput.md) - How much data moves per second, usually in Mb/s.
* [Tunnel](tunnel.md) - An encrypted link between two places over a network neither trusts; to the networks on both ends it looks like an interface.
* [UDP](udp.md) - The connectionless transport protocol: messages without confirmation; used by DNS, voice, video and WireGuard.
* [Virtual address](virtual-address.md) - An address an HA pair shares with VRRP; it moves to the standby when the active node fails.
* [VLAN](vlan.md) - A virtual LAN: several logical networks on one cable, told apart by a tag number from 1 to 4094.
* [Voter](voter.md) - A cluster member whose vote counts for the majority; plan one per site and an odd number in all.
* [Witness](witness.md) - A small voter at a third place that breaks the tie between two main sites.
* [Wizard](wizard.md) - A guided task that creates several objects as one change set, each labelled with the wizard and pointing at the first.
* [Zone](zone.md) - A named level of trust that collects interfaces; rules say what may pass from one zone to another.
