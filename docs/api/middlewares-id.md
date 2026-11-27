---
type: API Endpoint
title: "/api/v1/middlewares/{id}"
description: "DELETE Delete a Middleware; GET Read a Middleware; PUT Replace a Middleware."
resource: "testudo:api/api/v1/middlewares/{id}"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/middlewares/{id}

## DELETE

Delete a Middleware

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

Read a Middleware

| Status | Meaning |
| --- | --- |
| 200 | Middleware |
| 404 |  |

## PUT

Replace a Middleware

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `` |  | false |  |
| `` |  | false |  |

| Status | Meaning |
| --- | --- |
| 200 | Middleware |
| 404 |  |
| 409 |  |
| 422 |  |
| 428 |  |
