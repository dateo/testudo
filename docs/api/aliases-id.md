---
type: API Endpoint
title: "/api/v1/aliases/{id}"
description: "DELETE Delete a Alias; GET Read a Alias; PUT Replace a Alias."
resource: "testudo:api/api/v1/aliases/{id}"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/aliases/{id}

## DELETE

Delete a Alias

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

Read a Alias

| Status | Meaning |
| --- | --- |
| 200 | Alias |
| 404 |  |

## PUT

Replace a Alias

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `` |  | false |  |
| `` |  | false |  |

| Status | Meaning |
| --- | --- |
| 200 | Alias |
| 404 |  |
| 409 |  |
| 422 |  |
| 428 |  |
