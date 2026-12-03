---
type: Technology
title: "DuckDNS"
description: "A free dynamic DNS service under duckdns.org, updated with a token; it also keeps one TXT record for DNS-01."
tech: other:duckdns
status: draft
tags: [dynamic-dns, dns]
sources:
  - id: client
    resource: "https://github.com/dateo/testudo/blob/main/internal/ddns/duckdns.go"
    title: "The DuckDNS client"
timestamp: "2026-11-28T12:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-28T12:00:00Z }
---

# DuckDNS

DuckDNS gives names under `duckdns.org` for free, updated with the
account's token.

## Why Testudo uses it

It is the most used free service for home lines, and its TXT record makes
DNS-01 (wildcards, port 80 closed) possible without another DNS
provider.[^client]

## How Testudo uses it

`GET https://www.duckdns.org/update?domains=<names>&token=<token>&ip=<IPv4>&ipv6=<IPv6>&verbose=true`;
the names go without `.duckdns.org`. The entry's server replaces the API
base (a test, a proxy). The token is in the URL, so a failed request's
error never names the URL.[^client]

| Answer | What Testudo does |
| --- | --- |
| `OK … UPDATED` | Published |
| `OK … NOCHANGE` | Published (no change) |
| `KO` | **Stop**: the token or a name is wrong |
| HTTP 401, 403 | Stop |
| Other | Back-off |

## Debugging

- `KO` with a right token: the name is not on the account (only its
  first label goes to DuckDNS).
- The account page at duckdns.org shows the address it holds.

## Upstream

- [DuckDNS spec](https://www.duckdns.org/spec.jsp)

# Citations

- `client`: [The DuckDNS client](https://github.com/dateo/testudo/blob/main/internal/ddns/duckdns.go)

[^client]: The DuckDNS client
