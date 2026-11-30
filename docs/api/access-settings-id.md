---
type: API Endpoint
title: "/api/v1/access-settings/{id}"
description: "DELETE Delete a Access settings; GET Read a Access settings; PUT Replace a Access settings."
resource: "testudo:api/api/v1/access-settings/{id}"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-30T06:30:21Z }
---

# /api/v1/access-settings/{id}

## DELETE

Delete a Access settings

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

Read a Access settings

| Status | Meaning |
| --- | --- |
| 200 | Access settings |
| 404 |  |

## PUT

Replace a Access settings

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `` |  | false |  |
| `` |  | false |  |

| Status | Meaning |
| --- | --- |
| 200 | Access settings |
| 404 |  |
| 409 |  |
| 422 |  |
| 428 |  |
