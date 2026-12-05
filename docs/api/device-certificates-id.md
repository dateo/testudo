---
type: API Endpoint
title: "/api/v1/device-certificates/{id}"
description: "DELETE Delete a Device certificate; GET Read a Device certificate; PUT Replace a Device certificate."
tags: [api, rest]
status: stable
timestamp: "2026-12-05T17:13:37Z"
resource: "testudo:api/api/v1/device-certificates/{id}"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-05T17:13:37Z }
---

# /api/v1/device-certificates/{id}

## DELETE

Delete a Device certificate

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

Read a Device certificate

| Status | Meaning |
| --- | --- |
| 200 | Device certificate |
| 404 |  |

## PUT

Replace a Device certificate

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `` |  | false |  |
| `` |  | false |  |

| Status | Meaning |
| --- | --- |
| 200 | Device certificate |
| 404 |  |
| 409 |  |
| 422 |  |
| 428 |  |

# Citations

- `openapi`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
