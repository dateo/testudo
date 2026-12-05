---
type: API Endpoint
title: "/api/v1/radius-accounting/{id}"
description: "DELETE Delete a RADIUS accounting; GET Read a RADIUS accounting; PUT Replace a RADIUS accounting (deprecated: every new or changed object is refused; use radius_client (accounting_only))."
tags: [api, rest]
status: stable
timestamp: "2026-12-05T19:35:29Z"
resource: "testudo:api/api/v1/radius-accounting/{id}"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-05T19:35:29Z }
---

# /api/v1/radius-accounting/{id}

## DELETE

Delete a RADIUS accounting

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

Read a RADIUS accounting

| Status | Meaning |
| --- | --- |
| 200 | RADIUS accounting |
| 404 |  |

## PUT

Replace a RADIUS accounting (deprecated: every new or changed object is refused; use radius_client (accounting_only))

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `` |  | false |  |
| `` |  | false |  |

| Status | Meaning |
| --- | --- |
| 200 | RADIUS accounting |
| 404 |  |
| 409 |  |
| 422 |  |
| 428 |  |

# Citations

- `openapi`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
