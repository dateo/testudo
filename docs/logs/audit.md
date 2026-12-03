---
type: Log Category
title: "Log category audit"
description: "Who changed what in the model, and every operational action and permission decision."
tags: [logs, audit]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:logs/audit"
sources:
  - id: store
    resource: "https://github.com/dateo/testudo/blob/main/internal/logstore/logstore.go"
  - id: writers
    resource: "https://github.com/dateo/testudo/blob/main/internal/engine/logs.go"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# audit

Who changed what in the model, and every operational action and permission decision.

| | |
| --- | --- |
| Written by | the configuration store (source `config`) and the engine (source `engine`) |
| Kept | 365 days or 1 GiB |
| Read with | Logs & monitoring › Logs, `category:audit`; `GET /api/v1/logs?category=audit` |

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
