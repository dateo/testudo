# Feature

* [DHCP](dhcp.md) - DHCP: scopes with pools, reservations (for hosts, following them), relays and IPv6 router advertisements, served by Kea and radvd.
* [DNS](dns.md) - DNS: the resolver (Unbound) with its local domain, forwards and filtering, and the records it answers itself.
* [Dynamic DNS](dynamic-dns.md) - Keeps names at a DNS provider pointed at the address a site has now, for lines whose address changes (home, DSL, LTE): providers, custom templates, HA, state and alerts.
* [Interfaces](interfaces.md) - Interfaces: physical, VLAN, bond, bridge, PPPoE, DHCPv6 client and Wi-Fi interfaces as model objects, with their zones.
* [Load balancing](load-balancing.md) - Load balancing: services, routers and backend pools with health checks, through Traefik (HTTP, TLS by name) or the kernel (layer 4).
* [NTP](ntp.md) - NTP: the time service (chrony) on the interfaces.
* [Routing](routing.md) - Routing: static routes, gateways with health checks, policy routes, VRFs, BGP neighbours and OSPF areas through FRR.
* [VPN](vpn.md) - VPN: WireGuard tunnels and peers, IPsec tunnels, and the fabric between the sites.
