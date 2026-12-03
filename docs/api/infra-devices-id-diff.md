---
type: API Endpoint
title: "/api/v1/infra-devices/{id}/diff"
description: "GET What changed between two snapshots: ?from= and ?to= (Unix seconds of snapshots; to empty is the newest), rows of setting, before and after."
tags: [api, rest]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:api/api/v1/infra-devices/{id}/diff"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# /api/v1/infra-devices/{id}/diff

## GET

What changed between two snapshots: ?from= and ?to= (Unix seconds of snapshots; to empty is the newest), rows of setting, before and after

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `from` | query | false | Unix seconds of a snapshot |
| `to` | query | false | Unix seconds of a snapshot |

| Status | Meaning |
| --- | --- |
| 200 | Data |
| 400 |  |
| 404 |  |

# Citations

- `openapi`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
