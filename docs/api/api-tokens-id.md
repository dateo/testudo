---
type: API Endpoint
title: "/api/v1/api-tokens/{id}"
description: "DELETE Delete a API token; GET Read a API token; PUT Replace a API token."
resource: "testudo:api/api/v1/api-tokens/{id}"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/api-tokens/{id}

## DELETE

Delete a API token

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

Read a API token

| Status | Meaning |
| --- | --- |
| 200 | API token |
| 404 |  |

## PUT

Replace a API token

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `` |  | false |  |
| `` |  | false |  |

| Status | Meaning |
| --- | --- |
| 200 | API token |
| 404 |  |
| 409 |  |
| 422 |  |
| 428 |  |
