# Technology

* [chrony](chrony.md) - Time: chronyd keeps the clock and serves NTP to the networks the model allows.
* [conntrack-tools](conntrack-tools.md) - conntrackd keeps the connection-tracking tables of an HA pair in sync, so established connections survive a failover.
* [dhcpcd and dhclient](dhcp-clients.md) - The DHCP clients of interfaces set to DHCP: dhclient for IPv4 (dhcpcd where dhclient is missing), dhcpcd for DHCPv6 and prefix delegation.
* [dnsmasq](dnsmasq.md) - Used only as a DHCP relay, for networks whose DHCP server is elsewhere.
* [fence-agents](fence-agents.md) - Fencing for HA pairs: the agents that power off a failed member through its management controller before the standby takes over.
* [FreeRADIUS](freeradius.md) - The RADIUS server of network access control (802.1X and MAB): built by Testudo as its own package, configured from the model, deciding through Testudo.
* [FRR](frr.md) - The routing suite behind dynamic routing: Testudo renders frr.conf for BGP, OSPF and static routes and reloads it.
* [Apache Guacamole](guacamole.md) - guacd opens the SSH and RDP sessions of access grants: Testudo's own build on the appliance (managed remote gateway, sessions in the console), or a Guacamole of your own (external).
* [hostapd, iw and wireless-regdb](hostapd.md) - The access-point daemon Testudo runs per Wi-Fi radio, the tool the box check reads the radio with, and the regulatory database the kernel needs for the country's channels.
* [iproute2 and netlink](iproute2-and-netlink.md) - Interfaces, addresses, routes and neighbours: the iproute2 tools on the host and the netlink libraries Testudo talks to the kernel with.
* [iptables](iptables.md) - The legacy packet filter: Testudo only reads it, to show rules other software still loads through it.
* [Kea DHCP](kea.md) - The DHCPv4 and DHCPv6 servers: scopes, reservations and HA rendered from the model, leases read back over the control socket.
* [keepalived](keepalived.md) - VRRP for HA pairs: the virtual addresses that move to the standby when the active member fails.
* [kmod (modprobe)](kmod.md) - The kernel's module loader: Testudo loads br_netfilter with it when a bridge's ports are filtered, and nothing else.
* [Linux-PAM](linux-pam.md) - Host authentication: console users of type host log in with their system account through PAM.
* [netplan](netplan.md) - Ubuntu's network configuration: Testudo reads it to show interfaces it does not manage and calls it where the host's own configuration has to apply.
* [nftables](nftables.md) - The Linux kernel packet filter that enforces Testudo's firewall rules: the whole policy in one table, loaded in one transaction and loaded again on drift.
* [nmap](nmap.md) - Active scans: scan jobs run nmap and turn its results into device evidence.
* [ppp (PPPoE)](ppp.md) - pppd and its PPPoE plug-in for interfaces in PPPoE mode, the usual DSL uplink.
* [radvd](radvd.md) - IPv6 router advertisements: prefixes, routes and DNS servers announced to the networks of an interface.
* [SNMP: Net-SNMP and gosnmp](snmp.md) - The SNMP agent other monitoring polls Testudo with, and the SNMP client Testudo polls switches and network devices with.
* [SPIRE](spire.md) - The SPIFFE runtime: a server that issues identities for the cluster's trust domain and an agent on every node that attests processes and hands them their SVIDs.
* [strongSwan](strongswan.md) - IPsec: charon and swanctl run the site-to-site and remote-access tunnels, configured over the VICI interface.
* [Suricata](suricata.md) - The intrusion prevention system: rules and threat lists rendered from the model, its EVE log read back as alerts and application protocols.
* [systemd-sysupdate and udev (udevadm)](systemd-sysupdate.md) - Write a checked release into the other root slot and its kernel into the ESP; udevadm waits for the slot's new name.
* [tcpdump](tcpdump.md) - Packet captures on demand: the helper runs tcpdump for selective captures, with the file limited and rotated.
* [Traefik](traefik.md) - The reverse proxy of load balancing and published services: its file provider configured from the model, its access log read back.
* [Unbound](unbound.md) - The DNS resolver: local zones from hosts and leases, DNS filtering through a response policy zone, and dnstap for the names flows are joined with.
* [WireGuard](wireguard.md) - The VPN of remote access and of the cluster mesh: tunnels and peers are model objects configured over generic netlink.
* [Wi-Fi: iw and mdlayher/wifi](wireless.md) - Wireless interfaces: station and survey data over nl80211, with iw for what the library does not cover.
