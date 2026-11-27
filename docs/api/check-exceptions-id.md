---
type: API Endpoint
title: "/api/v1/check-exceptions/{id}"
description: "DELETE Delete a Intended finding; GET Read a Intended finding; PUT Replace a Intended finding."
resource: "testudo:api/api/v1/check-exceptions/{id}"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/check-exceptions/{id}

## DELETE

Delete a Intended finding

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

Read a Intended finding

| Status | Meaning |
| --- | --- |
| 200 | Intended finding |
| 404 |  |

## PUT

Replace a Intended finding

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `` |  | false |  |
| `` |  | false |  |

| Status | Meaning |
| --- | --- |
| 200 | Intended finding |
| 404 |  |
| 409 |  |
| 422 |  |
| 428 |  |
