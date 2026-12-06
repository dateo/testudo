---
type: API Endpoint
title: "/api/v1/mobile-devices/{id}"
description: "DELETE Delete a Mobile device; GET Read a Mobile device; PUT Replace a Mobile device."
tags: [api, rest]
status: stable
timestamp: "2026-12-06T10:19:25Z"
resource: "testudo:api/api/v1/mobile-devices/{id}"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-06T10:19:25Z }
---

# /api/v1/mobile-devices/{id}

## DELETE

Delete a Mobile device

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

Read a Mobile device

| Status | Meaning |
| --- | --- |
| 200 | Mobile device |
| 404 |  |

## PUT

Replace a Mobile device

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `` |  | false |  |
| `` |  | false |  |

| Status | Meaning |
| --- | --- |
| 200 | Mobile device |
| 404 |  |
| 409 |  |
| 422 |  |
| 428 |  |

# Citations

- `openapi`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
