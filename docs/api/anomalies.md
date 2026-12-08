---
type: API Endpoint
title: "/api/v1/anomalies"
description: "GET Open and recent alerts and anomalies of the areas the caller may view, newest first."
tags: [api, rest]
status: stable
timestamp: "2026-12-08T14:32:09Z"
resource: "testudo:api/api/v1/anomalies"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-08T14:32:09Z }
---

# /api/v1/anomalies

## GET

Open and recent alerts and anomalies of the areas the caller may view, newest first

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `state` | query | false | open, seen, expected, closed or all; empty is all but closed |

| Status | Meaning |
| --- | --- |
| 200 | Alerts |
| 401 | No device token, or it ran out or its device was disabled or unpaired. |

# Citations

- `openapi`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
