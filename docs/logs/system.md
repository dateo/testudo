---
type: Log Category
title: "Log category system"
description: "The daemon's own log lines, by the package that wrote them."
resource: "testudo:logs/system"
sources:
  - id: store
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/logstore/logstore.go"
  - id: writers
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/engine/logs.go"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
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
