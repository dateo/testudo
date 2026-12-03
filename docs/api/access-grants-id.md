---
type: API Endpoint
title: "/api/v1/access-grants/{id}"
description: "DELETE Delete a Access grant; GET Read a Access grant; PUT Replace a Access grant."
tags: [api, rest]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:api/api/v1/access-grants/{id}"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# /api/v1/access-grants/{id}

## DELETE

Delete a Access grant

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

Read a Access grant

| Status | Meaning |
| --- | --- |
| 200 | Access grant |
| 404 |  |

## PUT

Replace a Access grant

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `` |  | false |  |
| `` |  | false |  |

| Status | Meaning |
| --- | --- |
| 200 | Access grant |
| 404 |  |
| 409 |  |
| 422 |  |
| 428 |  |

# Citations

- `openapi`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
