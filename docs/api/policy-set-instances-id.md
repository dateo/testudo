---
type: API Endpoint
title: "/api/v1/policy-set-instances/{id}"
description: "DELETE Delete a Policy set instance; GET Read a Policy set instance; PUT Replace a Policy set instance."
resource: "testudo:api/api/v1/policy-set-instances/{id}"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/policy-set-instances/{id}

## DELETE

Delete a Policy set instance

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

Read a Policy set instance

| Status | Meaning |
| --- | --- |
| 200 | Policy set instance |
| 404 |  |

## PUT

Replace a Policy set instance

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `` |  | false |  |
| `` |  | false |  |

| Status | Meaning |
| --- | --- |
| 200 | Policy set instance |
| 404 |  |
| 409 |  |
| 422 |  |
| 428 |  |
