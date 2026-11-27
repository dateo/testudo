---
type: API Endpoint
title: "/api/v1/path-policies/{id}"
description: "DELETE Delete a Path policy; GET Read a Path policy; PUT Replace a Path policy."
resource: "testudo:api/api/v1/path-policies/{id}"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/path-policies/{id}

## DELETE

Delete a Path policy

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

Read a Path policy

| Status | Meaning |
| --- | --- |
| 200 | Path policy |
| 404 |  |

## PUT

Replace a Path policy

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `` |  | false |  |
| `` |  | false |  |

| Status | Meaning |
| --- | --- |
| 200 | Path policy |
| 404 |  |
| 409 |  |
| 422 |  |
| 428 |  |
