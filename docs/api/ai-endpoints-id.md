---
type: API Endpoint
title: "/api/v1/ai-endpoints/{id}"
description: "DELETE Delete a AI model endpoint; GET Read a AI model endpoint; PUT Replace a AI model endpoint."
resource: "testudo:api/api/v1/ai-endpoints/{id}"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T12:10:35Z }
---

# /api/v1/ai-endpoints/{id}

## DELETE

Delete a AI model endpoint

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

Read a AI model endpoint

| Status | Meaning |
| --- | --- |
| 200 | AI model endpoint |
| 404 |  |

## PUT

Replace a AI model endpoint

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `` |  | false |  |
| `` |  | false |  |

| Status | Meaning |
| --- | --- |
| 200 | AI model endpoint |
| 404 |  |
| 409 |  |
| 422 |  |
| 428 |  |
