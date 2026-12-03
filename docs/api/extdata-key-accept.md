---
type: API Endpoint
title: "/api/v1/extdata/{key}/accept"
description: "POST Make the version held back the source's records; needs update on the source and is audited."
tags: [api, rest]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:api/api/v1/extdata/{key}/accept"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# /api/v1/extdata/{key}/accept

## POST

Make the version held back the source's records; needs update on the source and is audited

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `key` | path | true |  |

| Status | Meaning |
| --- | --- |
| 204 | Accepted |
| 403 |  |
| 404 |  |
| 409 | Nothing is held back |

# Citations

- `openapi`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
