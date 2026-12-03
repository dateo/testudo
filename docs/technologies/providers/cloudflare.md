---
type: Technology
title: "Cloudflare DNS"
description: "Cloudflare's DNS API: records set with an API token that may edit the zone."
tech: other:cloudflare
status: draft
tags: [dynamic-dns, dns]
sources:
  - id: client
    resource: "https://github.com/dateo/testudo/blob/main/internal/ddns/cloudflare.go"
    title: "The Cloudflare client"
timestamp: "2026-11-28T12:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-28T12:00:00Z }
---

# Cloudflare DNS

Cloudflare hosts DNS zones with an HTTP API.

## Why Testudo uses it

Many own domains are on Cloudflare; its API sets records directly, with
a TTL, and the same token answers ACME's DNS-01 challenge.

## How Testudo uses it

With `Authorization: Bearer <token>` (a token with *Zone.DNS: Edit* on
the zone):[^client]

1. `GET /zones?name=<zone>`: the zone's id.
2. For each name and family `GET /zones/<id>/dns_records?type=A&name=<name>`.
3. No record: `POST` one (`proxied: false`); a record with another
   address or TTL: `PATCH` it, keeping whether Cloudflare's proxy is on;
   the right one: nothing (no change).

HTTP 401 and 403, and Cloudflare's authentication error codes (9103,
9106, 9109, 10000, 10001), stop; a zone the token cannot see stops; the
rest is retried with back-off.

## Debugging

- `curl -H "Authorization: Bearer <token>" https://api.cloudflare.com/client/v4/user/tokens/verify`
  says whether the token is valid.
- A name that answers Cloudflare's own addresses has its proxy on: that
  is the operator's choice and kept.

## Upstream

- [Cloudflare API: DNS records](https://developers.cloudflare.com/api/resources/dns/subresources/records/)

# Citations

- `client`: [The Cloudflare client](https://github.com/dateo/testudo/blob/main/internal/ddns/cloudflare.go)

[^client]: The Cloudflare client
