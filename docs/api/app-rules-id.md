---
type: API Endpoint
title: "/api/v1/app-rules/{id}"
description: "DELETE Delete a Application rule; GET Read a Application rule; PUT Replace a Application rule."
resource: "testudo:api/api/v1/app-rules/{id}"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/app-rules/{id}

## DELETE

Delete a Application rule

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

Read a Application rule

| Status | Meaning |
| --- | --- |
| 200 | Application rule |
| 404 |  |

## PUT

Replace a Application rule

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `` |  | false |  |
| `` |  | false |  |

| Status | Meaning |
| --- | --- |
| 200 | Application rule |
| 404 |  |
| 409 |  |
| 422 |  |
| 428 |  |
