---
type: API Endpoint
title: "/api/v1/policy-routes/{id}"
description: "DELETE Delete a Policy route; GET Read a Policy route; PUT Replace a Policy route."
resource: "testudo:api/api/v1/policy-routes/{id}"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/policy-routes/{id}

## DELETE

Delete a Policy route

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

Read a Policy route

| Status | Meaning |
| --- | --- |
| 200 | Policy route |
| 404 |  |

## PUT

Replace a Policy route

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `` |  | false |  |
| `` |  | false |  |

| Status | Meaning |
| --- | --- |
| 200 | Policy route |
| 404 |  |
| 409 |  |
| 422 |  |
| 428 |  |
