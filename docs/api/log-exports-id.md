---
type: API Endpoint
title: "/api/v1/log-exports/{id}"
description: "DELETE Delete a Log export; GET Read a Log export; PUT Replace a Log export."
tags: [api, rest]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:api/api/v1/log-exports/{id}"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# /api/v1/log-exports/{id}

## DELETE

Delete a Log export

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `` |  | false |  |
| `` |  | false |  |

| Status | Meaning |
| --- | --- |
| 204 | Deleted |
| 404 |  |
| 409 |  |
| 428 |  |

## GET

Read a Log export

| Status | Meaning |
| --- | --- |
| 200 | Log export |
| 404 |  |

## PUT

Replace a Log export

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `` |  | false |  |
| `` |  | false |  |

| Status | Meaning |
| --- | --- |
| 200 | Log export |
| 404 |  |
| 409 |  |
| 422 |  |
| 428 |  |

# Citations

- `openapi`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
