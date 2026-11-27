---
type: API Endpoint
title: "/api/v1/zones/{id}"
description: "DELETE Delete a Zone; GET Read a Zone; PUT Replace a Zone."
resource: "testudo:api/api/v1/zones/{id}"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/zones/{id}

## DELETE

Delete a Zone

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

Read a Zone

| Status | Meaning |
| --- | --- |
| 200 | Zone |
| 404 |  |

## PUT

Replace a Zone

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `` |  | false |  |
| `` |  | false |  |

| Status | Meaning |
| --- | --- |
| 200 | Zone |
| 404 |  |
| 409 |  |
| 422 |  |
| 428 |  |
