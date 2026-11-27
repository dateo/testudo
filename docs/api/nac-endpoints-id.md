---
type: API Endpoint
title: "/api/v1/nac-endpoints/{id}"
description: "DELETE Delete a Endpoint; GET Read a Endpoint; PUT Replace a Endpoint."
resource: "testudo:api/api/v1/nac-endpoints/{id}"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/nac-endpoints/{id}

## DELETE

Delete a Endpoint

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

Read a Endpoint

| Status | Meaning |
| --- | --- |
| 200 | Endpoint |
| 404 |  |

## PUT

Replace a Endpoint

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `` |  | false |  |
| `` |  | false |  |

| Status | Meaning |
| --- | --- |
| 200 | Endpoint |
| 404 |  |
| 409 |  |
| 422 |  |
| 428 |  |
