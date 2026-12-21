---
type: API Endpoint
title: "/api/v1/me/devices/current/activity"
description: "DELETE End the calling phone's Live Activity registration; works with push off too; PUT Register the calling phone's Live Activity for one of its user's grants, with the activity's own APNs push token (hex)."
tags: [api, rest]
status: stable
timestamp: "2026-12-21T08:28:50Z"
resource: "testudo:api/api/v1/me/devices/current/activity"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-21T08:28:50Z }
---

# /api/v1/me/devices/current/activity

## DELETE

End the calling phone's Live Activity registration; works with push off too

| Status | Meaning |
| --- | --- |
| 204 | Not registered |
| 401 | No device token, or it ran out or its device was disabled or unpaired. |
| 403 | Not a device token. |

## PUT

Register the calling phone's Live Activity for one of its user's grants, with the activity's own APNs push token (hex). The node pushes when the grant comes into force, waits or ends; a push carries the state and the end time only. The token is kept in the node's secret store

| Status | Meaning |
| --- | --- |
| 204 | Registered |
| 400 | Not a hex token, or environment is not sandbox or production. |
| 401 | No device token, or it ran out or its device was disabled or unpaired. |
| 403 | Not a device token. |
| 404 | No such grant of the caller's. |
| 409 | Push is off on this node; the activity counts down on its own. |

# Citations

- `openapi`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
