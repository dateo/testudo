---
type: Design Rule
title: "List fields (prompt 10, audit)"
description: "List fields (prompt 10, audit)."
status: stable
tags: [development, design-system, design-rule]
timestamp: "2026-11-24T15:06:07Z"
generated: { by: docs-agent/1, at: 2026-11-24T15:06:07Z }
---

# List fields (prompt 10, audit)

Status: **built 2026-11-24** ([policy/adr-policy.md](../../decisions/0024-policy.md), P1).
The type is in each field's tag (`ui:"widget=list,list=<type>"`, plus
`ordered=yes`); schema generation refuses `widget=list` without a type and
`internal/web` refuses "one per line" in the console.
Every field the schema declares with `widget=list` (77), with its type
after the migration. "Validator" is the per-value rule the server already
applies (`dive,<rule>` in `internal/model`); it stays the server's rule and
the schema exports it so the console checks the same thing. "Max" is the
field's limit; a field whose limit is above 20 can collapse into the
large-list summary (the component does that above 20 values, whatever the
field). "ordered" marks a list whose order the service uses (tried in
order, preferred first).

| # | Kind (Go type) | Field | Label | Max | Validator | New type |
| --- | --- | --- | --- | --- | --- | --- |
| 1 | Credential | `scopes` | Scopes | 16 | `max=128` | text (scope) |
| 2 | Interface | `addresses` | Addresses | 64 | `cidr` | address (networks) · summary above 20 |
| 3 | Alias | `entries` | Entries | 65536 | `required,max=64` | `list=alias`: by the alias's type, redrawn when the type changes: address (host, network), port-range (port), country code (geoip), text (identity, intel, url_table); the server checks each entry by type (`Alias.Rules`) · summary above 20 |
| 4 | FilterRule | `tags` | Purpose tags | 16 | `objname` | text (tag) |
| 5 | NATRule | `source_nets` | Source networks | 64 | `cidr_or_ip` | address (addresses, networks) · summary above 20 |
| 6 | BGPNeighbor | `prefix_list_in` | Accepted prefixes | 256 | `cidr` | address (networks) · summary above 20 |
| 7 | BGPNeighbor | `prefix_list_out` | Announced prefixes | 256 | `cidr` | address (networks) · summary above 20 |
| 8 | BGPNeighbor | `announce` | Networks to originate | 256 | `cidr` | address (networks) · summary above 20 |
| 9 | BGPNeighbor | `communities` | Communities | 32 | `community` | text (BGP community) · summary above 20 |
| 10 | VRF | `networks` | Networks announced into the fabric | 64 | `cidr` | address (networks) · summary above 20 |
| 11 | WGTunnel | `addresses` | Tunnel addresses | 8 | `cidr` | address (networks) |
| 12 | WGTunnel | `dns` | DNS servers pushed to clients | 4 | `ip` | address (addresses), ordered |
| 13 | WGTunnel | `client_routes` | Networks reachable through the tunnel | 64 | `cidr` | address (networks) · summary above 20 |
| 14 | WGPeer | `allowed_ips` | Allowed IPs | 64 | `cidr` | address (networks) · summary above 20 |
| 15 | Certificate | `domains` | Domains | 100 | `fqdn_or_wildcard` | domain (wildcards allowed) · summary above 20 |
| 16 | LBRouter | `hosts` | Host names | 100 | `fqdn_or_wildcard` | domain (wildcards allowed) · summary above 20 |
| 17 | LBRouter | `sni` | SNI names | 100 | `fqdn_or_wildcard` | domain (wildcards allowed) · summary above 20 |
| 18 | Site | `networks` | Networks announced into the fabric | 64 | `cidr` | address (networks) · summary above 20 |
| 19 | FirewallPolicy | `allow_tcp_ports` | Always-open TCP ports | 64 | `portrange` | port-range · summary above 20 |
| 20 | FirewallPolicy | `allow_udp_ports` | Always-open UDP ports | 64 | `portrange` | port-range · summary above 20 |
| 21 | OIDCProvider | `scopes` | Extra scopes | 16 | `min=1,max=64` | text (scope) |
| 22 | Fabric | `colors` | Colors | 4 | `objname` | text (tag) |
| 23 | HAPair | `witnesses` | Witnesses | 8 | `ip` | address (addresses) |
| 24 | VRRPInstance | `virtual_ips` | Virtual addresses | 16 | `cidr` | address (networks) |
| 25 | DHCPScope | `pools` | Pools | 16 | `iprange` | address (ranges, networks) |
| 26 | DHCPScope | `dns_servers` | DNS servers | 8 | `ip` | address (addresses), ordered |
| 27 | DHCPScope | `ntp_servers` | NTP servers | 8 | `ip` | address (addresses), ordered |
| 28 | RouterAdvert | `prefixes` | Prefixes | 8 | `cidr` | address (networks) |
| 29 | RouterAdvert | `dns` | DNS servers (RDNSS) | 4 | `ip` | address (addresses), ordered |
| 30 | RouterAdvert | `domains` | Search domains (DNSSL) | 4 | `hostname_rfc1123` | fqdn, ordered |
| 31 | DNSResolver | `upstreams` | Upstream servers | 8 | `dnsupstream` | server (DNS: address, @port, #TLS name), ordered |
| 32 | DNSResolver | `allow_from` | Also answer | 32 | `cidr` | address (networks) · summary above 20 |
| 33 | DNSResolver | `allow_domains` | Never block | 512 | `hostname_rfc1123` | fqdn · summary above 20 |
| 34 | DomainForward | `servers` | Servers | 8 | `dnsupstream` | server (DNS: address, @port, #TLS name), ordered |
| 35 | NTPService | `servers` | Servers | 8 | `hostorip` | server (host or address), ordered |
| 36 | NTPService | `pools` | Pools | 4 | `hostname_rfc1123` | fqdn |
| 37 | NTPService | `allow_from` | Also serve | 32 | `cidr` | address (networks) · summary above 20 |
| 38 | NodeSettings | `dns_servers` | Custom DNS servers | 8 | `dnsupstream` | server (DNS: address, @port, #TLS name), ordered |
| 39 | NodeSettings | `search_domains` | Search domains | 6 | `fqdn_or_wildcard` | domain (wildcards allowed), ordered |
| 40 | NodeSettings | `ntp_servers` | Custom time servers | 8 | `ntpserver` | server (NTP: host or address, nts:), ordered |
| 41 | NodeSettings | `dhcp_default_dns_servers` | DHCP custom DNS servers | 8 | `ip` | address (addresses), ordered |
| 42 | NodeSettings | `summary_mail_to` | Mail to | 16 | `email` | email |
| 43 | DHCPRelay | `servers` | DHCP servers | 8 | `ip` | address (addresses) |
| 44 | SNMPAgent | `allow_from` | Allowed networks | 32 | `cidr` | address (networks) · summary above 20 |
| 45 | IPsecTunnel | `local_networks` | Local networks | 32 | `cidr` | address (networks) · summary above 20 |
| 46 | IPsecTunnel | `remote_networks` | Remote networks | 32 | `cidr` | address (networks) · summary above 20 |
| 47 | IPsecTunnel | `ike_proposals` | IKE proposals | 8 | `max=128` | text (IKE proposal), ordered |
| 48 | IPsecTunnel | `esp_proposals` | ESP proposals | 8 | `max=128` | text (ESP proposal), ordered |
| 49 | RADIUSServer | `servers` | Servers | 4 | `hostport` | server (host:port), ordered |
| 50 | TACACSServer | `servers` | Servers | 4 | `hostport` | server (host:port), ordered |
| 51 | IntelSource | `entries` | Entries | 4096 | `min=1,max=2048` | indicator (address, network, domain or URL per value) · summary above 20 |
| 52 | IPSPolicy | `drop` | Drop | 256 | `min=3,max=256` | text (rule selector: all, sid:, classtype:, msg:) · summary above 20 |
| 53 | IPSPolicy | `disable` | Disable | 1024 | `min=3,max=256` | text (rule selector: sid:, classtype:, msg:) · summary above 20 |
| 54 | IPSPolicy | `enable` | Enable | 1024 | `min=3,max=256` | text (rule selector: sid:, classtype:, msg:) · summary above 20 |
| 55 | IPSPolicy | `home_nets` | Home networks | 64 | `cidr` | address (networks) · summary above 20 |
| 56 | AppRule | `server_names` | Server names | 256 | `fqdn_or_wildcard` | domain (wildcards allowed) · summary above 20 |
| 57 | AppRule | `source_nets` | Source networks | 64 | `cidr_or_ip` | address (addresses, networks) · summary above 20 |
| 58 | AppRule | `destination_nets` | Destination networks | 64 | `cidr_or_ip` | address (addresses, networks) · summary above 20 |
| 59 | XDPFilter | `tcp_ports` | TCP ports | 64 | `portrange` | port-range · summary above 20 |
| 60 | XDPFilter | `udp_ports` | UDP ports | 64 | `portrange` | port-range · summary above 20 |
| 61 | XDPFilter | `udp_source_ports` | UDP source ports | 64 | `portrange` | port-range · summary above 20 |
| 62 | FenceDevice | `options` | Agent options | 32 | `max=256` | **key-value** (`list=kv`: the KeyValue editor; stored as `key=value` strings as before, so no data moved) · summary above 20 |
| 63 | CaptivePortal | `register_domains` | Email domains | 32 | `fqdn_or_wildcard` | domain (wildcards allowed) · summary above 20 |
| 64 | RADIUSAccounting | `clients` | Clients | 64 | `cidr` | address (networks) · summary above 20 |
| 65 | InfraDiscovery | `seeds` | Start at | 64 | `cidr_or_ip` | address (addresses, networks) · summary above 20 |
| 66 | InfraDiscovery | `networks` | Only within | 64 | `cidr` | address (networks) · summary above 20 |
| 67 | Host | `addresses` | Addresses | 256 | `hostaddr` | address (addresses, networks, ranges) · summary above 20 |
| 68 | Host | `fqdns` | DNS names | 16 | `hostname_rfc1123` | fqdn |
| 69 | Host | `tags` | Tags | 32 | `objname` | text (tag) · summary above 20 |
| 70 | HostGroup | `tags` | Tags | 32 | `objname` | text (tag) · summary above 20 |
| 71 | Service | `ports` | Ports | 64 | `portrange` | port-range · summary above 20 |
| 72 | Service | `source_ports` | Source ports | 16 | `portrange` | port-range |
| 73 | Service | `tags` | Tags | 32 | `objname` | text (tag) · summary above 20 |
| 74 | ServiceGroup | `catalog` | Built-in services | 128 | `max=64` | **ObjectPicker** over the service catalogue (`widget=catalog-picker`; references, not text) · summary above 20 |
| 75 | ServiceGroup | `tags` | Tags | 32 | `objname` | text (tag) · summary above 20 |
| 76 | PolicySetRule | `ports` | Ports | 64 | `portrange` | port-range · summary above 20 |
| 77 | PolicySet | `tags` | Tags | 16 | `objname` | text (tag) |

## The other text boxes of the same kind

| Field | Today | New |
| --- | --- | --- |
| `labels` (Meta, every kind) | `widget=key-value`: "key=value, one per line" | key-value editor |
| `settings` (Middleware) | `widget=key-value`: "key=value, one per line" | key-value editor |
| `overrides` (Meta, every kind) | `widget=override-list`: a JSON text box | not a list; out of scope here, listed in the ADR's open points |

## Count by new type

| Type | Fields |
| --- | --- |
| address | 32 |
| text | 15 |
| port-range | 8 |
| server | 7 |
| domain | 6 |
| fqdn | 4 |
| by the alias type | 1 |
| email | 1 |
| indicator | 1 |
| key-value | 1 |
| ObjectPicker | 1 |
