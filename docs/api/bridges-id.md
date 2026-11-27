---
type: API Endpoint
title: "/api/v1/bridges/{id}"
description: "DELETE Delete a Bridge; GET Read a Bridge; PUT Replace a Bridge."
resource: "testudo:api/api/v1/bridges/{id}"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/bridges/{id}

## DELETE

Delete a Bridge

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

Read a Bridge

| Status | Meaning |
| --- | --- |
| 200 | Bridge |
| 404 |  |

## PUT

Replace a Bridge

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `` |  | false |  |
| `` |  | false |  |

| Status | Meaning |
| --- | --- |
| 200 | Bridge |
| 404 |  |
| 409 |  |
| 422 |  |
| 428 |  |
