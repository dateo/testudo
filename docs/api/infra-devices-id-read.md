---
type: API Endpoint
title: "/api/v1/infra-devices/{id}/read"
description: "POST Read every section of a device this node reads now (state, addresses, configuration, inventory)."
tags: [api, rest]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:api/api/v1/infra-devices/{id}/read"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# /api/v1/infra-devices/{id}/read

## POST

Read every section of a device this node reads now (state, addresses, configuration, inventory)

| Status | Meaning |
| --- | --- |
| 202 | Reading |
| 403 |  |
| 404 |  |

# Citations

- `openapi`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
