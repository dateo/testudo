---
type: Explanation
title: "DNS"
description: "How a name becomes an address, recursive resolution against forwarding, DNSSEC, local zones and response policy zones, and why flows need DNS."
status: draft
tags: [dns, learning]
sources:
  - id: svcrender
    resource: "https://github.com/dateo/testudo/blob/main/internal/svcrender/render.go"
    title: "The services renderer"
  - id: dnstap
    resource: "https://github.com/dateo/testudo/blob/main/internal/dnstap/"
    title: "The dnstap reader"
  - id: rfc1034
    resource: "https://www.rfc-editor.org/rfc/rfc1034"
    title: "RFC 1034: Domain names, concepts"
  - id: rfc8375
    resource: "https://www.rfc-editor.org/rfc/rfc8375"
    title: "RFC 8375: home.arpa"
timestamp: "2026-11-27T12:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T12:00:00Z }
---

# DNS

## The idea

People use names, packets use addresses. The **Domain Name System** is a
distributed database: the root knows who serves `org`, `org` knows who
serves `example.org`, and that server knows `www.example.org`.[^rfc1034]
Record types: `A` (IPv4 address), `AAAA` (IPv6), `PTR` (address to name,
in the reverse zones), `CNAME` (an alias), `MX`, `TXT` and others.

## Resolving

A **recursive resolver** does the walk from the root for its clients and
caches the answers for their TTL. A **forwarding** resolver hands every
query to another resolver (a provider, or a company's directory servers),
optionally over TLS so the path cannot read it.

## DNSSEC

DNSSEC signs records, and a validating resolver checks the chain of
signatures from the root's key down. A forged answer fails validation
and the client gets `SERVFAIL` instead of a wrong address.

## Local names

Names of the local network live in a **local zone**. `home.arpa` is
reserved for that purpose and never leaks onto the internet.[^rfc8375]
A **response policy zone** (RPZ) overrides answers: Testudo uses one to
block names of threat categories.

## In Testudo

Unbound resolves recursively with DNSSEC by default, or forwards. Its
local zone holds hosts, DNS records and the names DHCP clients register;
the blocklist is an RPZ.[^svcrender] Unbound writes every answer to a
**dnstap** socket; Testudo joins each flow with the name its client
asked for within the last 60 seconds, so a flow to a CDN address still
says which site it was.[^dnstap] The answers are also kept a day as
the names of each address (reverse answers and the names clients
resolved to it), which the address lookup shows without a live query.
See [DNS](../features/network/dns.md) and
[Unbound](../technologies/daemons/unbound.md).

# Citations

- `svcrender`: [The services renderer](https://github.com/dateo/testudo/blob/main/internal/svcrender/render.go)
- `dnstap`: [The dnstap reader](https://github.com/dateo/testudo/blob/main/internal/dnstap/)
- `rfc1034`: [RFC 1034: Domain names, concepts](https://www.rfc-editor.org/rfc/rfc1034)
- `rfc8375`: [RFC 8375: home.arpa](https://www.rfc-editor.org/rfc/rfc8375)

[^rfc1034]: RFC 1034: Domain names, concepts
[^rfc8375]: RFC 8375: home.arpa
[^svcrender]: The services renderer
[^dnstap]: The dnstap reader
