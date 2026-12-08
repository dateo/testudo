---
type: API Endpoint
title: "/api/v1/anomalies/{id}"
description: "GET One alert or anomaly with its chart, if the caller may view its area."
tags: [api, rest]
status: stable
timestamp: "2026-12-08T14:32:09Z"
resource: "testudo:api/api/v1/anomalies/{id}"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-08T14:32:09Z }
---

# /api/v1/anomalies/{id}

## GET

One alert or anomaly with its chart, if the caller may view its area

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `id` | path | true |  |

| Status | Meaning |
| --- | --- |
| 200 | Alert |
| 401 | No device token, or it ran out or its device was disabled or unpaired. |
| 404 | No such alert, or not one the caller may see. |

# Citations

- `openapi`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
