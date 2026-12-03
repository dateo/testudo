---
type: Log Category
title: "Log category netdev"
description: "What the network devices did: links, VLANs, MAC moves, PoE, firmware, configuration."
tags: [logs, netdev]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:logs/netdev"
sources:
  - id: store
    resource: "https://github.com/dateo/testudo/blob/main/internal/logstore/logstore.go"
  - id: writers
    resource: "https://github.com/dateo/testudo/blob/main/internal/engine/logs.go"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# netdev

What the network devices did: links, VLANs, MAC moves, PoE, firmware, configuration.

| | |
| --- | --- |
| Written by | infrastructure discovery (source: the device) |
| Kept | 90 days or 256 MiB |
| Read with | Logs & monitoring › Logs, `category:netdev`; `GET /api/v1/logs?category=netdev` |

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
