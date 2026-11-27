---
type: Log Category
title: "Log category nac"
description: "Network access decisions and the guest portal."
resource: "testudo:logs/nac"
sources:
  - id: store
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/logstore/logstore.go"
  - id: writers
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/engine/logs.go"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# nac

Network access decisions and the guest portal.

| | |
| --- | --- |
| Written by | FreeRADIUS through the engine (`freeradius`) and the portal (`portal`) |
| Kept | the store's default |
| Read with | Logs & monitoring › Logs, `category:nac`; `GET /api/v1/logs?category=nac` |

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
