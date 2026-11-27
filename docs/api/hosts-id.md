---
type: API Endpoint
title: "/api/v1/hosts/{id}"
description: "DELETE Delete a Host; GET Read a Host; PUT Replace a Host."
resource: "testudo:api/api/v1/hosts/{id}"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/hosts/{id}

## DELETE

Delete a Host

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

Read a Host

| Status | Meaning |
| --- | --- |
| 200 | Host |
| 404 |  |

## PUT

Replace a Host

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `` |  | false |  |
| `` |  | false |  |

| Status | Meaning |
| --- | --- |
| 200 | Host |
| 404 |  |
| 409 |  |
| 422 |  |
| 428 |  |
