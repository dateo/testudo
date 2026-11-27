---
type: API Endpoint
title: "/api/v1/users/{id}"
description: "DELETE Delete a User; GET Read a User; PUT Replace a User."
resource: "testudo:api/api/v1/users/{id}"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/users/{id}

## DELETE

Delete a User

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

Read a User

| Status | Meaning |
| --- | --- |
| 200 | User |
| 404 |  |

## PUT

Replace a User

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `` |  | false |  |
| `` |  | false |  |

| Status | Meaning |
| --- | --- |
| 200 | User |
| 404 |  |
| 409 |  |
| 422 |  |
| 428 |  |
