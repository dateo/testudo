---
type: API Endpoint
title: "/api/v1/wireless-controllers/{id}"
description: "DELETE Delete a Wireless controller; GET Read a Wireless controller; PUT Replace a Wireless controller."
tags: [api, rest]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:api/api/v1/wireless-controllers/{id}"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# /api/v1/wireless-controllers/{id}

## DELETE

Delete a Wireless controller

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

Read a Wireless controller

| Status | Meaning |
| --- | --- |
| 200 | Wireless controller |
| 404 |  |

## PUT

Replace a Wireless controller

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `` |  | false |  |
| `` |  | false |  |

| Status | Meaning |
| --- | --- |
| 200 | Wireless controller |
| 404 |  |
| 409 |  |
| 422 |  |
| 428 |  |

# Citations

- `openapi`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
