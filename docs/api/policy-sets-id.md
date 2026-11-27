---
type: API Endpoint
title: "/api/v1/policy-sets/{id}"
description: "DELETE Delete a Policy set; GET Read a Policy set; PUT Replace a Policy set."
resource: "testudo:api/api/v1/policy-sets/{id}"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/policy-sets/{id}

## DELETE

Delete a Policy set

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

Read a Policy set

| Status | Meaning |
| --- | --- |
| 200 | Policy set |
| 404 |  |

## PUT

Replace a Policy set

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `` |  | false |  |
| `` |  | false |  |

| Status | Meaning |
| --- | --- |
| 200 | Policy set |
| 404 |  |
| 409 |  |
| 422 |  |
| 428 |  |
