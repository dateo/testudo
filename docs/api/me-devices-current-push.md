---
type: API Endpoint
title: "/api/v1/me/devices/current/push"
description: "DELETE End the calling phone's push registration; works with push off too; PUT Register the calling phone for push notices with its APNs device token (hex); the token is kept in the node's secret store, never in the model, logs or SQLite."
tags: [api, rest]
status: stable
timestamp: "2026-12-08T14:32:09Z"
resource: "testudo:api/api/v1/me/devices/current/push"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-08T14:32:09Z }
---

# /api/v1/me/devices/current/push

## DELETE

End the calling phone's push registration; works with push off too

| Status | Meaning |
| --- | --- |
| 204 | Not registered |
| 401 | No device token, or it ran out or its device was disabled or unpaired. |
| 403 | Not a device token. |

## PUT

Register the calling phone for push notices with its APNs device token (hex); the token is kept in the node's secret store, never in the model, logs or SQLite. A notice says only that something is new

| Status | Meaning |
| --- | --- |
| 204 | Registered |
| 400 | Not a hex token, or environment is not sandbox or production. |
| 401 | No device token, or it ran out or its device was disabled or unpaired. |
| 403 | Not a device token. |
| 409 | Push is off on this node; the app polls instead. |

# Citations

- `openapi`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
