---
type: API Endpoint
title: "/api/v1/nac-scopes/{id}"
description: "DELETE Delete a Network access scope; GET Read a Network access scope; PUT Replace a Network access scope."
resource: "testudo:api/api/v1/nac-scopes/{id}"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/nac-scopes/{id}

## DELETE

Delete a Network access scope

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

Read a Network access scope

| Status | Meaning |
| --- | --- |
| 200 | Network access scope |
| 404 |  |

## PUT

Replace a Network access scope

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `` |  | false |  |
| `` |  | false |  |

| Status | Meaning |
| --- | --- |
| 200 | Network access scope |
| 404 |  |
| 409 |  |
| 422 |  |
| 428 |  |
