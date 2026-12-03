---
type: Feature
title: "Replay"
description: "Replay: recorded sessions of probes and alerts, opened on a timeline."
status: draft
tags: [console, logs-monitoring]
resource: "testudo:console/live/history"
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

# Replay

Replay: recorded sessions of probes and alerts, opened on a timeline.[^page]

# Why

What the network was doing at 03:14 should be answerable afterwards.

# How to use it

1. Open Replay and pick a session.
2. Scroll the timeline; incidents and alerts are marked.

# Where

| | |
| --- | --- |
| Navigation | Logs & monitoring › Replay (`#/live/history`) |
| Permissions | view on firewall |

# Limits and details

See also the replay engine.

# Citations

- `nav`: [The console's navigation](https://github.com/dateo/testudo/blob/main/internal/web/assets/index.html)
- `page`: [The page](https://github.com/dateo/testudo/blob/main/internal/web/assets/app.js)

[^page]: The page
