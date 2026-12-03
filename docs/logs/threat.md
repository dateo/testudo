---
type: Log Category
title: "Log category threat"
description: "Reserved for threat detections; nothing writes it yet, since the IPS's alerts are in `alert`."
tags: [logs, threat]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:logs/threat"
sources:
  - id: store
    resource: "https://github.com/dateo/testudo/blob/main/internal/logstore/logstore.go"
  - id: writers
    resource: "https://github.com/dateo/testudo/blob/main/internal/engine/logs.go"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# threat

Reserved for threat detections; nothing writes it yet, since the IPS's alerts are in `alert`.

| | |
| --- | --- |
| Written by | none yet |
| Kept | 30 days or 1 GiB |
| Read with | Logs & monitoring › Logs, `category:threat`; `GET /api/v1/logs?category=threat` |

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
