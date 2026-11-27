---
type: Log Category
title: "Log category identity"
description: "Who is at which address: bindings made and ended."
resource: "testudo:logs/identity"
sources:
  - id: store
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/logstore/logstore.go"
  - id: writers
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/engine/logs.go"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# identity

Who is at which address: bindings made and ended.

| | |
| --- | --- |
| Written by | the identity map (source: RADIUS, portal, directory, WireGuard) |
| Kept | 90 days or 128 MiB |
| Read with | Logs & monitoring › Logs, `category:identity`; `GET /api/v1/logs?category=identity` |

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
