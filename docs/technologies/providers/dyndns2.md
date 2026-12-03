---
type: Technology
title: "dyndns2 (the common update protocol)"
description: "The update protocol most dynamic DNS providers speak: No-IP, Dynu, Strato, OVH DynHost, FreeDNS, Hurricane Electric and many more."
tech: other:dyndns2
status: draft
tags: [dynamic-dns, dns]
sources:
  - id: client
    resource: "https://github.com/dateo/testudo/blob/main/internal/ddns/dyndns2.go"
    title: "The dyndns2 client"
  - id: tests
    resource: "https://github.com/dateo/testudo/blob/main/internal/ddns/providers_test.go"
    title: "The provider tests (a recorded fake)"
timestamp: "2026-11-28T12:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-28T12:00:00Z }
---

# dyndns2 (the common update protocol)

The dyndns2 protocol began at DynDNS and became the common language of
dynamic DNS: one HTTPS GET to the provider's update URL with basic
authentication, the names in `hostname` and the address in `myip`, and
an answer of one line per name.

## Why Testudo uses it

One client covers most providers. Their update URLs are data, not code
(`internal/ddns/presets.json`; a node reads
`<storage>/dynamic-dns-presets.json` in its place when it exists), so a
provider is added without a release.[^client]

## How Testudo uses it

`GET <server>?hostname=a.example.org,b.example.org&myip=<IPv4>[,<IPv6>]`
with `Authorization: Basic` (the credential's user name and value) and a
`User-Agent` of `Testudo/<version>`. A query the preset URL already has
(OVH's `system=dyndns`) is kept. Each name goes as the entry has it: some
services want the absolute name with its trailing dot
(`home.example.org.`) and answer `403 Unauthorized to update this DNS
entry` without it, others the other way round.[^client]

| Answer | Meaning | What Testudo does |
| --- | --- | --- |
| `good <ip>` | Updated | Published |
| `nochg <ip>` | Already so | Published (no change) |
| `badauth`, `nohost`, `notfqdn`, `abuse`, `!donator`, `badagent`, `numhost`, `!yours` | The account, the name or the client is refused | **Stop** until the entry or its credential changes |
| `911`, `dnserr` | The provider's own trouble | Back-off: 1, 2, 5, 10, 30 min |
| HTTP 401, 403 | Refused | Stop |
| Other HTTP errors | | Back-off |

The tests hold the exact request (URL, query, authorization, user agent)
and every answer class against a recorded fake.[^tests]

## Debugging

- The entry's sheet shows the provider's answer; `badauth` is almost
  always the password (many providers want a separate DDNS key).
- HTTP 403 "Unauthorized to update this DNS entry" with a right password:
  the service may want the name with (or without) its trailing dot, or the
  account may not cover that name. The provider's own `curl` example shows
  which.
- `curl -u user:pass 'https://<update URL>?hostname=<name>&myip=<ip>'`
  answers the same as Testudo gets.

## Upstream

- [The dyndns2 protocol (Dyn's documentation)](https://help.dyn.com/remote-access-api/)

# Citations

- `client`: [The dyndns2 client](https://github.com/dateo/testudo/blob/main/internal/ddns/dyndns2.go)
- `tests`: [The provider tests (a recorded fake)](https://github.com/dateo/testudo/blob/main/internal/ddns/providers_test.go)

[^client]: The dyndns2 client
[^tests]: The provider tests (a recorded fake)
