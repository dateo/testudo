---
type: API Endpoint
title: "/api/v1/fence-devices/{id}/status"
description: "GET Ask a fence device for its node's power state, which checks its address and credentials."
tags: [api, rest]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:api/api/v1/fence-devices/{id}/status"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# /api/v1/fence-devices/{id}/status

## GET

Ask a fence device for its node's power state, which checks its address and credentials

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `id` | path | true |  |

| Status | Meaning |
| --- | --- |
| 200 | Power state |
| 502 | The device did not answer; the message says why. |

# Citations

- `openapi`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
