---
type: API Endpoint
title: "/api/v1/groups/{id}"
description: "DELETE Delete a Group; GET Read a Group; PUT Replace a Group."
resource: "testudo:api/api/v1/groups/{id}"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/groups/{id}

## DELETE

Delete a Group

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

Read a Group

| Status | Meaning |
| --- | --- |
| 200 | Group |
| 404 |  |

## PUT

Replace a Group

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `` |  | false |  |
| `` |  | false |  |

| Status | Meaning |
| --- | --- |
| 200 | Group |
| 404 |  |
| 409 |  |
| 422 |  |
| 428 |  |
