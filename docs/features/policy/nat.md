---
type: Feature
title: "NAT & port forwarding"
description: "Address translation: masquerade and source NAT for traffic out, destination NAT and port forwards for traffic in."
status: draft
tags: [console, policy]
resource: "testudo:console/live/nat"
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

# NAT & port forwarding

Address translation: masquerade and source NAT for traffic out, destination NAT and port forwards for traffic in.[^page]

# Why

Servers inside are published and zones reach the internet through the uplink's address.

# How to use it

1. Open NAT & port forwarding.
2. For a port forward, name the original port and the inside host (it follows the host when it moves) or address.
3. Or use the wizard Port forward, which makes the filter rule too.

# Where

| | |
| --- | --- |
| Navigation | Policy › NAT & port forwarding (`#/live/ov-nat`) |
| Tabs | Overview, NAT rules |
| Kinds of the model | [nat_rule](../../model/nat_rule.md) |
| Permissions | [`firewall.nat_rule`](../../permissions/firewall.nat_rule.md) |
| Wizards | [Port forward](../wizards/port-forward.md) |

# Limits and details

A forward to a host follows the host's address; a flow through it shows the host behind.

# Citations

- `nav`: [The console's navigation](https://github.com/dateo/testudo/blob/main/internal/web/assets/index.html)
- `page`: [The page](https://github.com/dateo/testudo/blob/main/internal/web/assets/config.js)

[^page]: The page
