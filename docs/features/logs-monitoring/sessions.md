---
type: Feature
title: "Sessions"
description: "Sessions: the connection table (conntrack) with both sides of address translation."
status: draft
tags: [console, logs-monitoring]
resource: "testudo:console/live/sessions"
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

# Sessions

Sessions: the connection table (conntrack) with both sides of address translation.[^page]

# Why

Who is connected to what right now, including through NAT, and ending a connection.

# How to use it

1. Open Sessions; filter as in Traffic.
2. Kill a session from its row.

# Where

| | |
| --- | --- |
| Navigation | Logs & monitoring › Sessions (`#/live/sessions-overview`) |
| Tabs | Overview, Sessions |
| Permissions | view on firewall |

# Citations

- `nav`: [The console's navigation](https://github.com/dateo/testudo/blob/main/internal/web/assets/index.html)
- `page`: [The page](https://github.com/dateo/testudo/blob/main/internal/web/assets/app.js)

[^page]: The page
