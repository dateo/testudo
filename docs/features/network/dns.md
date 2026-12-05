---
type: Feature
title: "DNS"
description: "DNS: the resolver (Unbound) with its local domain, forwards and filtering, and the records it answers itself."
status: draft
tags: [console, network]
resource: "testudo:console/live/dns"
sources:
  - id: nav
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/assets/index.html"
    title: "The console's navigation"
  - id: page
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/assets/config.js"
    title: "The page"
timestamp: "2026-12-05T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-12-05T00:00:00Z }
---

# DNS

DNS: the resolver (Unbound) with its local domain, forwards and filtering, and the records it answers itself.[^page]

# Why

Clients resolve through the firewall, names of hosts are published, and blocked categories never resolve.

# How to use it

1. Enable the resolver on the interfaces.
2. Add records, or let the host form make them (they follow the host).

# Where

| | |
| --- | --- |
| Navigation | Network › DNS (`#/live/ov-dns`) |
| Tabs | Overview, DNS service, Resolver, Records, Dynamic DNS |
| Kinds of the model | [dns_resolver](../../model/dns_resolver.md), [dns_record](../../model/dns_record.md) |
| Permissions | [`services.dns_record`](../../permissions/services.dns_record.md), [`services.dns_resolver`](../../permissions/services.dns_resolver.md) |

# Limits and details

The resolver's answers feed the names flows are joined with. They are kept a day as the names of addresses, which the lookup of [external data](../objects/dynamic-lists.md) shows.

# Citations

- `nav`: [The console's navigation](https://github.com/dateo/testudo/blob/main/internal/web/assets/index.html)
- `page`: [The page](https://github.com/dateo/testudo/blob/main/internal/web/assets/config.js)

[^page]: The page
