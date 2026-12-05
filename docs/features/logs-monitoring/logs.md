---
type: Feature
title: "Logs"
description: "Logs, alerts and anomalies: the log store's categories, the engine's alerts and the anomalies found against the usual range."
status: draft
tags: [console, logs-monitoring]
resource: "testudo:console/live/logs"
sources:
  - id: nav
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/assets/index.html"
    title: "The console's navigation"
  - id: page
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/assets/logs.js"
    title: "The page"
timestamp: "2026-12-05T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-12-05T00:00:00Z }
---

# Logs

Logs, alerts and anomalies: the log store's categories, the engine's alerts and the anomalies found against the usual range.[^page]

# Why

What happened is searched in one place, and what is unusual is pointed out.

# How to use it

1. Open Logs and filter with field:value terms; the Overview charts the categories.
2. Alerts lists what the engine raised; Anomalies groups them, with Acknowledge, Expected and Mute.
3. An anomaly about an address shows who it is: the device, its host, user and switch port, with Quarantine.

# Where

| | |
| --- | --- |
| Navigation | Logs & monitoring › Logs (`#/live/ov-logs`) |
| Tabs | Overview, Logs, Alerts, Anomalies |
| Permissions | view on logging |

# Limits and details

Each category has its own retention.

A line under the logged packets (category Traffic) names the sources of the countries and networks shown and links to their attribution (`#/data/about`).

# Citations

- `nav`: [The console's navigation](https://github.com/dateo/testudo/blob/main/internal/web/assets/index.html)
- `page`: [The page](https://github.com/dateo/testudo/blob/main/internal/web/assets/logs.js)

[^page]: The page
