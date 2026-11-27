---
type: API Endpoint
title: "/api/v1/access-policies/{id}"
description: "DELETE Delete a Access policy; GET Read a Access policy; PUT Replace a Access policy."
resource: "testudo:api/api/v1/access-policies/{id}"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/access-policies/{id}

## DELETE

Delete a Access policy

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

Read a Access policy

| Status | Meaning |
| --- | --- |
| 200 | Access policy |
| 404 |  |

## PUT

Replace a Access policy

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `` |  | false |  |
| `` |  | false |  |

| Status | Meaning |
| --- | --- |
| 200 | Access policy |
| 404 |  |
| 409 |  |
| 422 |  |
| 428 |  |
