---
type: Log Category
title: "Log category system"
description: "The daemon's own log lines, by the package that wrote them."
tags: [logs, system]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:logs/system"
sources:
  - id: store
    resource: "https://github.com/dateo/testudo/blob/main/internal/logstore/logstore.go"
  - id: writers
    resource: "https://github.com/dateo/testudo/blob/main/internal/engine/logs.go"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# system

The daemon's own log lines, by the package that wrote them.

| | |
| --- | --- |
| Written by | the engine's log writer (source: the package) |
| Kept | 14 days or 512 MiB |
| Read with | Logs & monitoring › Logs, `category:system`; `GET /api/v1/logs?category=system` |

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
