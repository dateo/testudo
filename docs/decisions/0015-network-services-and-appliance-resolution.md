---
type: Architecture Decision
title: "ADR 0015: One page per network service, and the box's own DNS and time"
description: "DHCP scopes, relays, router advertisements, the DNS resolver, DNS records and NTP are six tabs of one \"Network services\" page; an interface cannot offer \"serve DHCP here\"."
status: stable
tags: [decisions, architecture-decision]
timestamp: "2026-11-23T09:01:29Z"
generated: { by: docs-agent/1, at: 2026-11-23T09:01:29Z }
---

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
the reference index ([concept §5](../references/history/webui-concept-4.md#5-network-services-one-place-per-service)).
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
| `dhcp_default_domain`, `dhcp_default_lease` | name, duration | — , `12h` (as built: `1h`, see below) |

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

## As built (2026-11-23)

* Pages: DHCP, DNS and NTP are sidebar entries of their own, each opening
  on an Overview (daemon state and one row per interface with what serves
  it). The interface's overview has a Services section; Enable DHCP here
  opens a new scope prefilled from the interface's network and the DHCP
  defaults, checked before it is saved.
* Fields as decided, with two changes of form: custom DNS servers use the
  model's existing upstream format (`9.9.9.9#dns.quad9.net` for DNS over
  TLS, `@port` for a port) instead of `tls://host@addr`; the DHCP custom
  servers are `dhcp_default_dns_servers` beside `dhcp_default_dns`.
* System DNS without a built-in resolver is what `/etc/resolv.conf`
  names: the uplink's DHCP or PPPoE client writes there, so the origin
  says so rather than naming the interface. System time reads chrony's,
  ntpd's or timesyncd's files, timesyncd's built-in fallback included.
  The time zone is the link of `/etc/localtime`.
* Host-name objects, intelligence downloads and the directories (LDAP,
  RADIUS, TACACS+: sign-in, the accounting listener's group lookups and
  the credential checks) resolve through the node's resolver (DNS over
  TLS goes over TCP 853 with the named certificate). ACME does not: it
  runs inside the proxy daemon, which asks the operating system. Not yet
  through it: log export and update checks. Custom time servers are what a time service asks when it
  names no server or pool of its own (a service without interfaces
  keeps the clock only); a node without a time service does not start
  chrony for them, because the stage refuses to run it beside another
  daemon that sets the clock, and that would stop DHCP and DNS from
  applying too. Name resolution & time says when custom servers are not
  in use and why. The DHCP defaults fill the prefill of new
  scopes, and a scope that leaves a value empty is rendered with them:
  `global` DNS is the settings' custom servers, else this node's
  resolver on the interface, else the operating system's (behind
  systemd-resolved's stub, the stub's upstreams); `global` NTP the
  settings' custom servers, else the time service's, else the operating
  system's. DHCP names servers by address, so names, loopback and
  link-local addresses are left out, and `#name` and `@port` dropped.
  An empty lease stays an hour, what scopes got before, so an upgrade
  changes no running lease.
* The test (`POST /api/v1/settings/effective/test`) resolves a name and
  reads the offset by one SNTP exchange with the first time source (NTS
  sources are asked in plain SNTP).
* Not yet: the netns test of system mode with a DHCP server on the
  uplink.
