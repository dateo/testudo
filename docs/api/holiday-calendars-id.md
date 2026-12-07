---
type: API Endpoint
title: "/api/v1/holiday-calendars/{id}"
description: "DELETE Delete a Holiday calendar; GET Read a Holiday calendar; PUT Replace a Holiday calendar."
tags: [api, rest]
status: stable
timestamp: "2026-12-07T14:14:45Z"
resource: "testudo:api/api/v1/holiday-calendars/{id}"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-07T14:14:45Z }
---

# /api/v1/holiday-calendars/{id}

## DELETE

Delete a Holiday calendar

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

Read a Holiday calendar

| Status | Meaning |
| --- | --- |
| 200 | Holiday calendar |
| 404 |  |

## PUT

Replace a Holiday calendar

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `` |  | false |  |
| `` |  | false |  |

| Status | Meaning |
| --- | --- |
| 200 | Holiday calendar |
| 404 |  |
| 409 |  |
| 422 |  |
| 428 |  |

# Citations

- `openapi`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
