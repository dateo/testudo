---
type: API Endpoint
title: "/api/v1/credentials/{id}"
description: "DELETE Delete a Credential; GET Read a Credential; PUT Replace a Credential."
resource: "testudo:api/api/v1/credentials/{id}"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/credentials/{id}

## DELETE

Delete a Credential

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

Read a Credential

| Status | Meaning |
| --- | --- |
| 200 | Credential |
| 404 |  |

## PUT

Replace a Credential

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `` |  | false |  |
| `` |  | false |  |

| Status | Meaning |
| --- | --- |
| 200 | Credential |
| 404 |  |
| 409 |  |
| 422 |  |
| 428 |  |
