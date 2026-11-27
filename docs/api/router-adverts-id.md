---
type: API Endpoint
title: "/api/v1/router-adverts/{id}"
description: "DELETE Delete a Router advertisement; GET Read a Router advertisement; PUT Replace a Router advertisement."
resource: "testudo:api/api/v1/router-adverts/{id}"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/router-adverts/{id}

## DELETE

Delete a Router advertisement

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

Read a Router advertisement

| Status | Meaning |
| --- | --- |
| 200 | Router advertisement |
| 404 |  |

## PUT

Replace a Router advertisement

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `` |  | false |  |
| `` |  | false |  |

| Status | Meaning |
| --- | --- |
| 200 | Router advertisement |
| 404 |  |
| 409 |  |
| 422 |  |
| 428 |  |
