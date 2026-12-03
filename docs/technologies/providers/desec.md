---
type: Technology
title: "deSEC"
description: "A free, DNSSEC-signed DNS hosting by a non-profit; records set through its REST API with a token."
tech: other:desec
status: draft
tags: [dynamic-dns, dns]
sources:
  - id: client
    resource: "https://github.com/dateo/testudo/blob/main/internal/ddns/desec.go"
    title: "The deSEC client"
timestamp: "2026-11-28T12:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-28T12:00:00Z }
---

# deSEC

deSEC is a free DNS hosting service run by a Berlin non-profit; zones are
signed with DNSSEC, and `dedyn.io` names are free.

## Why Testudo uses it

It is a privacy-minded, free alternative with a clean API, and it serves
ACME's DNS-01 challenge.

## How Testudo uses it

One bulk `PATCH /api/v1/domains/<zone>/rrsets/` with
`Authorization: Token <token>`: for every name and family an RRset
(`subname`, `type`, `ttl`, `records`); deSEC creates or replaces each.
The TTL is at least 3600 s, deSEC's minimum.[^client]

| Answer | What Testudo does |
| --- | --- |
| 200 | Published |
| 401, 403 | **Stop** |
| 404 | **Stop**: the zone is not on the account |
| 429 and others | Back-off |

## Debugging

- deSEC throttles writes; a 429 is retried with back-off.
- `dig @ns1.desec.io <name> A` shows what deSEC answers.

## Upstream

- [deSEC API: rrsets](https://desec.readthedocs.io/en/latest/dns/rrsets.html)

# Citations

- `client`: [The deSEC client](https://github.com/dateo/testudo/blob/main/internal/ddns/desec.go)

[^client]: The deSEC client
