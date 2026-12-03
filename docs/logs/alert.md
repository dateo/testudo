---
type: Log Category
title: "Log category alert"
description: "Alerts of the engine: anomalies, thresholds, health and the IPS."
tags: [logs, alert]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:logs/alert"
sources:
  - id: store
    resource: "https://github.com/dateo/testudo/blob/main/internal/logstore/logstore.go"
  - id: writers
    resource: "https://github.com/dateo/testudo/blob/main/internal/engine/logs.go"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# alert

Alerts of the engine: anomalies, thresholds, health and the IPS.

| | |
| --- | --- |
| Written by | the engine's alert events (source as the alert says) |
| Kept | 90 days or 512 MiB |
| Read with | Logs & monitoring › Logs, `category:alert`; `GET /api/v1/logs?category=alert` |

# Schema

Every record has these fields; empty ones are left out.

| Field | Type |
| --- | --- |
| `id` | string |
| `time` | time.Time |
| `category` | string |
| `source` | string |
| `severity` | string |
| `action` | string |
| `src` | string |
| `dst` | string |
| `sport` | int |
| `dport` | int |
| `proto` | string |
| `rule_id` | string |
| `rule` | string |
| `in_iface` | string |
| `out_iface` | string |
| `message` | string |
| `extra` | map[string]interface {} |

# Citations

- `store`: [internal/logstore/logstore.go](https://github.com/dateo/testudo/blob/main/internal/logstore/logstore.go)
- `writers`: [internal/engine/logs.go](https://github.com/dateo/testudo/blob/main/internal/engine/logs.go)
