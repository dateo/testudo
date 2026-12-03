---
type: Feature
title: "Diagnostics"
description: "Diagnostics: diagnose connectivity layer by layer, the engine's rule set, probes and packet captures."
status: draft
tags: [console, system]
resource: "testudo:console/live/diagnostics"
sources:
  - id: nav
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/assets/index.html"
    title: "The console's navigation"
  - id: page
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/assets/app.js"
    title: "The page"
timestamp: "2026-11-27T12:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T12:00:00Z }
---

# Diagnostics

Diagnostics: diagnose connectivity layer by layer, the engine's rule set, probes and packet captures.[^page]

# Why

When something does not connect, the first failing layer is the answer.

# How to use it

1. Diagnose connectivity between two addresses.
2. Run probes (ICMP, TCP, UDP, DNS, throughput, traceroute).
3. Start a capture on an interface.

# Where

| | |
| --- | --- |
| Navigation | System › Diagnostics (`#/live/diagnostics`) |
| Tabs | Diagnose connectivity, Engine rule set, Probes, Captures |
| Permissions | view on firewall, interfaces or routing (diagnose) |

# Limits and details

Captures need the capture permission.

# Citations

- `nav`: [The console's navigation](https://github.com/dateo/testudo/blob/main/internal/web/assets/index.html)
- `page`: [The page](https://github.com/dateo/testudo/blob/main/internal/web/assets/app.js)

[^page]: The page
