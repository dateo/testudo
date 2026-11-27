---
type: API Endpoint
title: "/api/v1/host-groups/{id}"
description: "DELETE Delete a Host group; GET Read a Host group; PUT Replace a Host group."
resource: "testudo:api/api/v1/host-groups/{id}"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/host-groups/{id}

## DELETE

Delete a Host group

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

Read a Host group

| Status | Meaning |
| --- | --- |
| 200 | Host group |
| 404 |  |

## PUT

Replace a Host group

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `` |  | false |  |
| `` |  | false |  |

| Status | Meaning |
| --- | --- |
| 200 | Host group |
| 404 |  |
| 409 |  |
| 422 |  |
| 428 |  |
