---
type: API Endpoint
title: "/api/v1/spiffe-settings/{id}"
description: "DELETE Delete a SPIFFE settings; GET Read a SPIFFE settings; PUT Replace a SPIFFE settings."
tags: [api, rest]
status: stable
timestamp: "2026-12-19T10:53:08Z"
resource: "testudo:api/api/v1/spiffe-settings/{id}"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-19T10:53:08Z }
---

# /api/v1/spiffe-settings/{id}

## DELETE

Delete a SPIFFE settings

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

Read a SPIFFE settings

| Status | Meaning |
| --- | --- |
| 200 | SPIFFE settings |
| 404 |  |

## PUT

Replace a SPIFFE settings

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `` |  | false |  |
| `` |  | false |  |

| Status | Meaning |
| --- | --- |
| 200 | SPIFFE settings |
| 404 |  |
| 409 |  |
| 422 |  |
| 428 |  |

# Citations

- `openapi`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
