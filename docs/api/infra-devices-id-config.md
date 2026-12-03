---
type: API Endpoint
title: "/api/v1/infra-devices/{id}/config"
description: "GET A configuration snapshot as the device reported it: ?at= (Unix seconds) or the newest."
tags: [api, rest]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:api/api/v1/infra-devices/{id}/config"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# /api/v1/infra-devices/{id}/config

## GET

A configuration snapshot as the device reported it: ?at= (Unix seconds) or the newest

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `at` | query | false | Unix seconds of a snapshot |

| Status | Meaning |
| --- | --- |
| 200 | Data |
| 400 |  |
| 404 |  |

# Citations

- `openapi`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
