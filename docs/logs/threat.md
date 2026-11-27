---
type: Log Category
title: "Log category threat"
description: "Reserved for threat detections. Nothing writes it yet: the IPS's alerts are in `alert`."
resource: "testudo:logs/threat"
sources:
  - id: store
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/logstore/logstore.go"
  - id: writers
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/engine/logs.go"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# threat

Reserved for threat detections. Nothing writes it yet: the IPS's alerts are in `alert`.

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
