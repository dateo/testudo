---
type: API Endpoint
title: "/api/v1/oidc-providers/{id}"
description: "DELETE Delete a OIDC provider; GET Read a OIDC provider; PUT Replace a OIDC provider."
resource: "testudo:api/api/v1/oidc-providers/{id}"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/oidc-providers/{id}

## DELETE

Delete a OIDC provider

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

Read a OIDC provider

| Status | Meaning |
| --- | --- |
| 200 | OIDC provider |
| 404 |  |

## PUT

Replace a OIDC provider

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `` |  | false |  |
| `` |  | false |  |

| Status | Meaning |
| --- | --- |
| 200 | OIDC provider |
| 404 |  |
| 409 |  |
| 422 |  |
| 428 |  |
