---
type: API Endpoint
title: "/api/v1/nac-policies/{id}"
description: "DELETE Delete a Network access policy; GET Read a Network access policy; PUT Replace a Network access policy."
resource: "testudo:api/api/v1/nac-policies/{id}"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/nac-policies/{id}

## DELETE

Delete a Network access policy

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

Read a Network access policy

| Status | Meaning |
| --- | --- |
| 200 | Network access policy |
| 404 |  |

## PUT

Replace a Network access policy

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `` |  | false |  |
| `` |  | false |  |

| Status | Meaning |
| --- | --- |
| 200 | Network access policy |
| 404 |  |
| 409 |  |
| 422 |  |
| 428 |  |
