---
type: Feature
title: "Traffic"
description: "Traffic: current and live flows by host, service and user, both ends resolved to their device, top talkers and the Sankey of zones."
status: draft
tags: [console, logs-monitoring]
resource: "testudo:console/live/flows"
sources:
  - id: nav
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/assets/index.html"
    title: "The console's navigation"
  - id: page
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/assets/app.js"
    title: "The page"
timestamp: "2026-12-05T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-12-05T00:00:00Z }
---

# Traffic

Traffic: live flows with both ends resolved to their device, host and user, top talkers and the Sankey of zones.[^page]

# Why

Traffic should name the machines and people behind addresses, as they were at the time.

# How to use it

1. Open Traffic; filter by address, port, zone, country, the name the client asked for, or who saw the flow.
2. An end's pill opens the host or device; an unknown internal address offers Identify.

# Where

| | |
| --- | --- |
| Navigation | Logs & monitoring › Traffic (`#/live/traffic`) |
| Tabs | Overview, Flows, Top talkers |
| Permissions | view on firewall or interfaces |

# Limits and details

Flows exported by switches (IPFIX, NetFlow v9) are resolved the same way and say who saw them.

A line under the flows table names the sources of the countries and networks shown and links to their attribution (`#/data/about`).

# Citations

- `nav`: [The console's navigation](https://github.com/dateo/testudo/blob/main/internal/web/assets/index.html)
- `page`: [The page](https://github.com/dateo/testudo/blob/main/internal/web/assets/app.js)

[^page]: The page
