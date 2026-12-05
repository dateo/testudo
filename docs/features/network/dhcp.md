---
type: Feature
title: "DHCP"
description: "DHCP: scopes with pools, reservations (for hosts, following them), relays and IPv6 router advertisements, served by Kea and radvd."
status: draft
tags: [console, network]
resource: "testudo:console/live/dhcp"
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

# DHCP

DHCP: scopes with pools, reservations (for hosts, following them), relays and IPv6 router advertisements, served by Kea and radvd.[^page]

# Why

Addresses are handed out where the networks are defined, and reservations follow their hosts.

# How to use it

1. Create a scope for an interface's subnet with its pools.
2. Leases are listed; "Make static…" turns a lease into a host with its reservation and DNS records.

# Where

| | |
| --- | --- |
| Navigation | Network › DHCP (`#/live/ov-dhcp`) |
| Tabs | Overview, DHCP service, Scopes, Router advertisements, Relays, Leases |
| Kinds of the model | [dhcp_scope](../../model/dhcp_scope.md), [router_advert](../../model/router_advert.md), [dhcp_relay](../../model/dhcp_relay.md) |
| Permissions | [`services.dhcp_relay`](../../permissions/services.dhcp_relay.md), [`services.dhcp_scope`](../../permissions/services.dhcp_scope.md), [`services.router_advert`](../../permissions/services.router_advert.md) |

# Limits and details

In an HA pair Kea runs on both members.

# Citations

- `nav`: [The console's navigation](https://github.com/dateo/testudo/blob/main/internal/web/assets/index.html)
- `page`: [The page](https://github.com/dateo/testudo/blob/main/internal/web/assets/config.js)

[^page]: The page
