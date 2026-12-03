---
type: Technology
title: "Unbound"
description: "The DNS resolver: local zones from hosts and leases, DNS filtering through a response policy zone, and dnstap for the names flows are joined with."
tech: deb:unbound, deb:dns-root-data
status: draft
tags: [dns, resolver]
sources:
  - id: svcrender
    resource: "https://github.com/dateo/testudo/blob/main/internal/svcrender/render.go"
    title: "The services renderer"
  - id: dnstap
    resource: "https://github.com/dateo/testudo/blob/main/internal/dnstap/"
    title: "The dnstap reader"
  - id: confcore
    resource: "https://github.com/dateo/testudo/blob/main/internal/engine/confcore.go"
    title: "Run directories and sockets"
timestamp: "2026-11-27T12:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T12:00:00Z }
---

# Unbound

Unbound is a validating, recursive and caching DNS resolver from NLnet Labs. `dns-root-data` ships the root hints and the DNSSEC trust anchor that Debian keeps current.

## Why Testudo uses it

Every flow is more useful with the name the client asked for. Unbound validates DNSSEC, serves local data, applies a response policy zone for blocking and writes every answer to a dnstap socket.

## How Testudo uses it

The services renderer writes `unbound.conf` with the local domain (default `home.arpa`), the names of DHCP clients (`dns-leases.conf`) and the blocklist zone; the trust anchor is `/usr/share/dns/root.key`.[^svcrender] Unbound writes its answers to `/run/testudo-svc/dnstap.sock`, which Testudo decodes itself.[^confcore][^dnstap]

The answers also name addresses: the answer to a reverse query a client made and the names clients resolved to an address are kept a day, for up to 100,000 addresses, and the lookup of External data shows them. Testudo never asks Unbound itself for them. The names the response policy refused (`rpz: applied [testudo-block]` in Unbound's log) count as DNS-blocked matches of the data objects they come from.

## Debugging

- `unbound-checkconf /run/testudo-svc/unbound.conf` repeats the stage's check; Unbound's log is `/var/lib/testudo/services/unbound.log`.
- `unbound-control -c /run/testudo-svc/unbound.conf list_local_data` shows the local names; `lookup <name>` shows where a query goes.
- A name blocked unexpectedly: search it in the blocklist (`blocklist.rpz`) and in the DNS filtering's sources.
- `dig @<address> <name> +dnssec` checks validation; `SERVFAIL` with a correct time and trust anchor usually means a broken zone upstream.

## Upstream

- [Unbound](https://nlnetlabs.nl/projects/unbound/)
- [Unbound documentation](https://unbound.docs.nlnetlabs.nl/)
- [dnstap](https://dnstap.info/)

## Facts

<!-- facts -->
| Dependency | Version | Licence | Declared in |
| --- | --- | --- | --- |
| `unbound` | the distribution's | the package's (Debian copyright file) | `packaging/debian/control.in (Recommends)` |
| `dns-root-data` | the distribution's | the package's (Debian copyright file) | `packaging/debian/control.in (Recommends)` |

This table is written by `make docs` from the repository.
<!-- /facts -->

# Citations

- `svcrender`: [The services renderer](https://github.com/dateo/testudo/blob/main/internal/svcrender/render.go)
- `dnstap`: [The dnstap reader](https://github.com/dateo/testudo/blob/main/internal/dnstap/)
- `confcore`: [Run directories and sockets](https://github.com/dateo/testudo/blob/main/internal/engine/confcore.go)

[^svcrender]: The services renderer
[^dnstap]: The dnstap reader
[^confcore]: Run directories and sockets
