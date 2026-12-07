---
type: API Endpoint
title: "/api/v1/mdm-connections/{id}"
description: "DELETE Delete a MDM connection; GET Read a MDM connection; PUT Replace a MDM connection."
tags: [api, rest]
status: stable
timestamp: "2026-12-07T14:36:25Z"
resource: "testudo:api/api/v1/mdm-connections/{id}"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-07T14:36:25Z }
---

# /api/v1/mdm-connections/{id}

## DELETE

Delete a MDM connection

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

Read a MDM connection

| Status | Meaning |
| --- | --- |
| 200 | MDM connection |
| 404 |  |

## PUT

Replace a MDM connection

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `` |  | false |  |
| `` |  | false |  |

| Status | Meaning |
| --- | --- |
| 200 | MDM connection |
| 404 |  |
| 409 |  |
| 422 |  |
| 428 |  |

# Citations

- `openapi`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
