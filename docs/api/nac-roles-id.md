---
type: API Endpoint
title: "/api/v1/nac-roles/{id}"
description: "DELETE Delete a Access role; GET Read a Access role; PUT Replace a Access role."
resource: "testudo:api/api/v1/nac-roles/{id}"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/nac-roles/{id}

## DELETE

Delete a Access role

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

Read a Access role

| Status | Meaning |
| --- | --- |
| 200 | Access role |
| 404 |  |

## PUT

Replace a Access role

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `` |  | false |  |
| `` |  | false |  |

| Status | Meaning |
| --- | --- |
| 200 | Access role |
| 404 |  |
| 409 |  |
| 422 |  |
| 428 |  |
