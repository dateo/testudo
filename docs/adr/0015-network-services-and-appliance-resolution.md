# ADR 0015: One page per network service, and the box's own DNS and time

Status: accepted, 2026-11-22.

## Context

DHCP scopes, relays, router advertisements, the DNS resolver, DNS records
and NTP are six tabs of one "Network services" page; an interface cannot
offer "serve DHCP here". And nothing says which DNS servers and time
sources the appliance itself uses for feeds, ACME, LDAP, log export,
host names and updates: Go's resolver reads `/etc/resolv.conf`
(`engine/hostnames.go`), which the DHCP client or systemd-resolved
writes, and time is whatever the OS does.

## Decision

**Pages, not kinds.** The kinds stay (`dhcp_scope`, `dhcp_relay`,
`router_advert`, `dns_resolver`, `dns_record`, `ntp_service`); the
console shows them on three pages, DHCP, DNS and NTP, each with an
Overview, its objects, its live data and a per-interface table built from
the reference index ([concept §5](../webui-concept-4.md#5-network-services-one-place-per-service)).
The interface side sheet gets a Services section that creates and edits
the same objects; "Enable DHCP here" prefills a scope from the interface.

**The appliance's own resolution and time**, new `node_settings` fields
(global, site or node, the narrowest wins, like every setting):

| Field | Values | Default |
| --- | --- | --- |
| `dns_mode` | `system`, `custom` | `system` |
| `dns_servers` | addresses, optional `tls://host@addr` for DNS over TLS | — |
| `search_domains` | names | — |
| `ntp_mode` | `system`, `custom` | `system` |
| `ntp_servers` | names or addresses, `nts:` prefix for NTS | — |
| `time_zone` | IANA zone, for display and logs | the OS zone |
| `dhcp_default_dns` | `this_firewall`, `global`, `custom` + list | `this_firewall` |
| `dhcp_default_ntp` | `this_firewall`, `global` | `this_firewall` |
| `dhcp_default_domain`, `dhcp_default_lease` | name, duration | — , `12h` |

**What "system" means**, resolved on each node and reported with its
origin:

1. DNS: the built-in resolver when a `dns_resolver` runs on this node
   (127.0.0.1), with its upstreams listed; else the servers learned on
   the uplink — from the lease of the DHCP client the interface stage
   started, PPPoE's peer DNS, or RA's RDNSS; else `/etc/resolv.conf`.
2. Time: the built-in NTP service's upstreams when `ntp_service` runs;
   else the OS (`chronyc sources` or `timedatectl` through the audited
   runner, read-only).

**One resolver for the console's own lookups.** The engine builds a
`net.Resolver` from the effective setting (its `Dial` goes to the chosen
servers, over TLS for `tls://`), and every outbound client of the
process uses it: intelligence and signature fetches, ACME, LDAP,
log export, host-name objects, update checks. Custom NTP writes the
upstreams of the managed chrony even when it serves nobody.

`GET /api/v1/settings/effective` answers the effective DNS and time
sources with origins; `POST .../test` resolves a name or reads the
offset.

## Consequences

* Additive fields; an older model loads with `system`, which is today's
  behaviour.
* A change goes through the normal change path; its impact preview lists
  host objects by name, feeds and ACME orders that resolve through it.
* Netns test: system mode with a DHCP server on the uplink reports
  "learned by DHCP on wan0"; custom mode answers through the custom
  server only.
