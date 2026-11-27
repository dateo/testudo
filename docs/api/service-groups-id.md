---
type: API Endpoint
title: "/api/v1/service-groups/{id}"
description: "DELETE Delete a Service group; GET Read a Service group; PUT Replace a Service group."
resource: "testudo:api/api/v1/service-groups/{id}"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/service-groups/{id}

## DELETE

Delete a Service group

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

Read a Service group

| Status | Meaning |
| --- | --- |
| 200 | Service group |
| 404 |  |

## PUT

Replace a Service group

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `` |  | false |  |
| `` |  | false |  |

| Status | Meaning |
| --- | --- |
| 200 | Service group |
| 404 |  |
| 409 |  |
| 422 |  |
| 428 |  |
