---
type: Feature
title: "Dynamic DNS"
description: "Keeps names at a DNS provider pointed at the address a site has now, for lines whose address changes (home, DSL, LTE): providers, custom templates, HA, state and alerts."
status: draft
tags: [dns, dynamic-dns, network]
resource: "testudo:console/dynamic-dns"
sources:
  - id: adr
    resource: "https://github.com/dateo/testudo/blob/main/docs/decisions/0035-dynamic-dns.md"
    title: "ADR 0035: dynamic DNS"
  - id: kind
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/dynamicdns.go"
    title: "The kind dynamic_dns"
  - id: runner
    resource: "https://github.com/dateo/testudo/blob/main/internal/ddns/runner.go"
    title: "The update loop's decisions"
  - id: engine
    resource: "https://github.com/dateo/testudo/blob/main/internal/engine/dynamicdns.go"
    title: "The loop on the node"
  - id: custom
    resource: "https://github.com/dateo/testudo/blob/main/internal/ddns/custom.go"
    title: "The custom provider"
  - id: presets
    resource: "https://github.com/dateo/testudo/blob/main/internal/ddns/presets.json"
    title: "The dyndns2 presets"
  - id: page
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/assets/config.js"
    title: "The page"
timestamp: "2026-11-28T12:00:00Z"
generated: { by: docs-agent/1, at: 2026-12-04T00:00:00Z }
---

# Dynamic DNS

A line whose address changes (a home line, a small office on DSL or LTE,
a temporary line at an event) can still publish services by name: a
dynamic DNS entry keeps names at a DNS provider pointed at the address the
site has now.[^adr]

# Why

A name that points at yesterday's address reaches someone else's line.
Testudo watches the WAN address itself and updates the provider within a
minute of a change, so a published service, a WireGuard endpoint or a
certificate's name keeps working.

# How to use it

1. Create a [credential](../system/certificates.md) with the provider's
   secret (see the table below for its type).
2. Network › DNS › **Dynamic DNS** › New: the provider, the names, the
   credential and where the address comes from (the WAN interface, such
   as the PPPoE device).
3. Save. The node publishes at once; the list's **Published** column shows
   the address, the sheet the provider's answer, and **Update now** sends
   again whenever wanted.

To publish a service from such a line in one go, use the wizard
[Publish from a home line](../wizards/publish-from-a-home-line.md); the
how-to [Publish services from a home line](../../how-to/publish-services-from-a-home-line.md)
walks through the NetBox example.

# Providers

| Provider | For | Credential | Fields |
| --- | --- | --- | --- |
| [`dyndns2`](../../technologies/providers/dyndns2.md) | No-IP, Dynu, Strato, OVH DynHost, FreeDNS, Hurricane Electric, Dyn, ChangeIP, Infomaniak, IPv64, spdyn, selfHOST and any other dyndns2 provider | `basic`: the account and its password or key | `server`: the update URL (a preset fills it) |
| [`duckdns`](../../technologies/providers/duckdns.md) | Names under duckdns.org | `password` (or `bearer`): the token | — |
| [`cloudflare`](../../technologies/providers/cloudflare.md) | Zones on Cloudflare | `bearer`: an API token with Zone.DNS Edit | `zone`, `ttl` |
| [`desec`](../../technologies/providers/desec.md) | Zones on deSEC, dedyn.io names | `bearer`: the token | `zone`, `ttl` (≥ 3600) |
| [`rfc2136`](../../technologies/go/miekg-dns.md) | One's own DNS server (BIND, Knot, PowerDNS) | `basic`: the TSIG key's name and its base64 secret | `server`, `zone`, `ttl`, `tsig_algorithm` |
| `custom` | Any HTTP update API | any: `{username}` and `{secret}` | the templates below |

dyndns2 and custom send each name exactly as it is written in the entry,
a trailing dot included: some services want the absolute name
(`home.example.org.`) and refuse it without. The providers that edit zones
take it without the dot.

The dyndns2 presets are data, not code: `<storage>/dynamic-dns-presets.json`
replaces the shipped list on a node, so a provider is added without a
release.[^presets]

## The custom provider

For a service none of the above speaks: a request described by templates.[^custom]

| Field | Meaning |
| --- | --- |
| `custom_method` | GET (default), POST, PUT or PATCH |
| `custom_url` | HTTPS; HTTP only to a private address, and then without `{secret}`, `{username}` or `{basic}` |
| `custom_headers` | Header names and value templates (`Authorization: Bearer {secret}`) |
| `custom_body` | The body template |
| `custom_success` | The HTTP codes that mean it worked (`200-299` when empty; `200,204`) |
| `custom_success_match` | A regular expression the answer must match as well |
| `custom_stop` | A regular expression whose match means "do not retry" |

Placeholders: `{hostname}`, `{ipv4}`, `{ipv6}`, `{ip}` (IPv4, else IPv6),
`{username}` and `{secret}` (from the credential), and `{basic}`: both as
HTTP basic authentication credentials (base64 of `username:secret`), for a
header `Authorization: Basic {basic}`, what `curl -u user:password` sends.
Values are escaped
for where they go (query, path); a template naming `{hostname}` sends one
request per name, otherwise one for all, comma-separated. Saving refuses
unknown placeholders, a host that is a placeholder, and invalid codes or
expressions. `{username}`, `{secret}` and `{basic}` are put into the request only:
never logged, audited, stored or shown; an answer that echoes them has
them removed.

# Certificates

An entry of Cloudflare, deSEC, RFC 2136 or DuckDNS can also answer ACME's
DNS-01 challenge: a certificate names it in **DNS from**
([Certificates](../system/certificates.md)), which makes wildcards and
lines with port 80 closed work. With RFC 2136 the proxy finds the zone and
waits for the TXT record on the entry's server (30 s after the update,
for secondaries), not through the node's resolver or the zone's NS
hosts: the zone may be a private one (a company's BIND) that public DNS
does not know.

# Where the address comes from

- **interface** (default): the WAN interface's own address, as the node
  lists its devices. A private or carrier-grade NAT address (100.64.0.0/10)
  is published but flagged: a router or the carrier is in front.
- **lookup**: an URL that answers the address the outside sees, for a
  firewall behind a router. There is no preset: nothing is asked of the
  internet unless the operator names a URL (HTTPS; HTTP only to a private
  address such as the router). It is asked at most every 5 minutes.

`family` publishes IPv4 (A), IPv6 (AAAA) or both.

# When it updates

Every 60 s the node looks at each enabled entry and updates only when the
address changed, when `refresh` is due (24 h by default: some providers
delete names that never update), or once after the entry or its
credential changed.[^runner] The last published address, the answer and
the time are kept in SQLite (`dynamic_dns_state`), so a restart does not
update again.

- **Errors** back off: 1, 2, 5, 10, then 30 minutes.
- **Do-not-retry answers** (`badauth`, `nohost`, `abuse`, `!donator`,
  HTTP 401 and 403, a custom `custom_stop` match) stop the entry until it
  or its credential changes.
- **HA**: on an HA pair only the node that holds the pair's addresses
  updates (as ACME, [ADR 0019](../../decisions/0019-acme-on-ha-pairs.md));
  the partner shows "the HA partner holds the address". After a failover
  the new holder updates at its next look.[^engine]
- Every update is audited (`dynamic_dns.update`: the entry, the names,
  the old and the new address, the provider's answer), never the
  credential.

# State and alerts

| | |
| --- | --- |
| List | **Published**: the address, the current one when it differs, the last update, a failure or a stop |
| Sheet | Published and current address, last update, the provider's answer, next refresh; **Update now** |
| System › Health | The subsystem `dynamic-dns`: degraded while an entry is stopped, has failed twice, has no address, or is stale |
| Assistant | the read tool `dynamic_dns_state`: "my name points at the old address" is answered from the entry's state |
| Alerts | WARN after two failed updates in a row; ERROR when the provider said not to retry, and while the published address differs from the current one for more than 15 minutes |

# Where

| | |
| --- | --- |
| Navigation | Network › DNS › Dynamic DNS (`#/dynamic-dns`) |
| Kind of the model | [dynamic_dns](../../model/dynamic_dns.md) |
| Permissions | [`services.dynamic_dns`](../../permissions/services.dynamic_dns.md); **Update now** is the action `dynamic_dns.update` (`services:write` brings it) |
| API | `POST /api/v1/dynamic-dns/{id}/update`, `GET /api/v1/dynamic-dns/presets` |

# Limits and details

- An entry has at most 16 names; for several providers, make several entries.
- Behind carrier-grade NAT no name helps: the line cannot be reached from
  outside. Ask the provider for a public IPv4 address, or publish over IPv6.
- DuckDNS names end in `.duckdns.org`; Cloudflare, deSEC and RFC 2136 names
  must be in the entry's zone.

# Citations

- `adr`: [ADR 0035: dynamic DNS](https://github.com/dateo/testudo/blob/main/docs/decisions/0035-dynamic-dns.md)
- `kind`: [The kind dynamic_dns](https://github.com/dateo/testudo/blob/main/internal/model/dynamicdns.go)
- `runner`: [The update loop's decisions](https://github.com/dateo/testudo/blob/main/internal/ddns/runner.go)
- `engine`: [The loop on the node](https://github.com/dateo/testudo/blob/main/internal/engine/dynamicdns.go)
- `custom`: [The custom provider](https://github.com/dateo/testudo/blob/main/internal/ddns/custom.go)
- `presets`: [The dyndns2 presets](https://github.com/dateo/testudo/blob/main/internal/ddns/presets.json)
- `page`: [The page](https://github.com/dateo/testudo/blob/main/internal/web/assets/config.js)

[^adr]: ADR 0035: dynamic DNS
[^runner]: The update loop's decisions
[^engine]: The loop on the node
[^custom]: The custom provider
[^presets]: The dyndns2 presets
