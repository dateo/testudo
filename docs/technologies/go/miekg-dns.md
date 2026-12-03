---
type: Technology
title: "miekg/dns"
description: "A DNS library in pure Go: Testudo sends RFC 2136 dynamic updates signed with TSIG through it."
tech: go:github.com/miekg/dns
status: draft
tags: [dns, dynamic-dns]
sources:
  - id: rfc2136
    resource: "https://github.com/dateo/testudo/blob/main/internal/ddns/rfc2136.go"
    title: "The RFC 2136 client"
  - id: tests
    resource: "https://github.com/dateo/testudo/blob/main/internal/ddns/providers_test.go"
    title: "The provider tests (an in-process TSIG server)"
  - id: adr
    resource: "https://github.com/dateo/testudo/blob/main/docs/decisions/0035-dynamic-dns.md"
    title: "ADR 0035: dynamic DNS"
timestamp: "2026-11-28T12:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-28T12:00:00Z }
---

# miekg/dns

`github.com/miekg/dns` is the DNS library most Go DNS software is built on
(CoreDNS among them): messages, every record type, a client and a server,
TSIG and SIG(0). It is pure Go and BSD-3-Clause licensed.

## Why Testudo uses it

A [dynamic DNS](../../features/network/dynamic-dns.md) entry with the
provider `rfc2136` keeps names on one's own DNS server (BIND, Knot,
PowerDNS, Windows DNS with TSIG). That takes a DNS UPDATE message signed
with a TSIG key, which the standard library cannot build; shelling out to
`nsupdate` is ruled out (ADR 0035, DD2: pure Go, no shell-out).[^adr]

## How Testudo uses it

One message per update: the zone in the zone section, and for every name
and family the RRset deleted and the current address inserted with the
entry's TTL; signed with the credential's key (the credential's user name
is the key's name, its value the base64 secret) with HMAC-SHA256 unless
the entry names another algorithm; sent over TCP to the entry's server
(port 53 unless it names one).[^rfc2136] NOERROR is success;
NOTAUTH, REFUSED, NOTZONE and a bad key or signature stop the entry until
it or its credential changes; anything else is retried with back-off.

The tests run an in-process server of the same library that checks the
signature and records the update section.[^tests]

## Debugging

- The entry's sheet shows the server's answer (`NOTAUTH: …`).
- `nsupdate -k <keyfile>` and `dig @server name A` check the key and the
  record by hand; the server's log names the key it refused.
- `BADTIME` means the clocks differ by more than five minutes: check NTP.

## Upstream

- [miekg/dns](https://github.com/miekg/dns)
- [RFC 2136: Dynamic Updates in the DNS](https://www.rfc-editor.org/rfc/rfc2136)
- [RFC 8945: TSIG](https://www.rfc-editor.org/rfc/rfc8945)

## Facts

<!-- facts -->
| Dependency | Version | Licence | Declared in |
| --- | --- | --- | --- |
| `github.com/miekg/dns` | v1.1.72 | BSD-3-Clause | `go.mod` |

This table is written by `make docs` from the repository.
<!-- /facts -->

# Citations

- `rfc2136`: [The RFC 2136 client](https://github.com/dateo/testudo/blob/main/internal/ddns/rfc2136.go)
- `tests`: [The provider tests (an in-process TSIG server)](https://github.com/dateo/testudo/blob/main/internal/ddns/providers_test.go)
- `adr`: [ADR 0035: dynamic DNS](https://github.com/dateo/testudo/blob/main/docs/decisions/0035-dynamic-dns.md)

[^rfc2136]: The RFC 2136 client
[^tests]: The provider tests (an in-process TSIG server)
[^adr]: ADR 0035: dynamic DNS
