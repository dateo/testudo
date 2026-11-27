---
type: API Endpoint
title: "/api/v1/device-merges/{id}"
description: "DELETE Delete a Device merge; GET Read a Device merge; PUT Replace a Device merge."
resource: "testudo:api/api/v1/device-merges/{id}"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/device-merges/{id}

## DELETE

Delete a Device merge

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

Read a Device merge

| Status | Meaning |
| --- | --- |
| 200 | Device merge |
| 404 |  |

## PUT

Replace a Device merge

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `` |  | false |  |
| `` |  | false |  |

| Status | Meaning |
| --- | --- |
| 200 | Device merge |
| 404 |  |
| 409 |  |
| 422 |  |
| 428 |  |
