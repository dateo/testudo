---
type: Log Category
title: "Log category traffic"
description: "Packets the firewall rules logged: accepted, dropped and rejected, per rule."
tags: [logs, traffic]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:logs/traffic"
sources:
  - id: store
    resource: "https://github.com/dateo/testudo/blob/main/internal/logstore/logstore.go"
  - id: writers
    resource: "https://github.com/dateo/testudo/blob/main/internal/engine/logs.go"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# traffic

Packets the firewall rules logged: accepted, dropped and rejected, per rule.

| | |
| --- | --- |
| Written by | the engine from NFLOG (source `nflog`) |
| Kept | 14 days or 4 GiB |
| Read with | Logs & monitoring › Logs, `category:traffic`; `GET /api/v1/logs?category=traffic` |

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
