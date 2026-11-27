---
type: API Endpoint
title: "/api/v1/access-resources/{id}"
description: "DELETE Delete a Access resource; GET Read a Access resource; PUT Replace a Access resource."
resource: "testudo:api/api/v1/access-resources/{id}"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/access-resources/{id}

## DELETE

Delete a Access resource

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

Read a Access resource

| Status | Meaning |
| --- | --- |
| 200 | Access resource |
| 404 |  |

## PUT

Replace a Access resource

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `` |  | false |  |
| `` |  | false |  |

| Status | Meaning |
| --- | --- |
| 200 | Access resource |
| 404 |  |
| 409 |  |
| 422 |  |
| 428 |  |
