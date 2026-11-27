---
type: API Endpoint
title: "/api/v1/tacacs-servers/{id}"
description: "DELETE Delete a TACACS+ server; GET Read a TACACS+ server; PUT Replace a TACACS+ server."
resource: "testudo:api/api/v1/tacacs-servers/{id}"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/tacacs-servers/{id}

## DELETE

Delete a TACACS+ server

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

Read a TACACS+ server

| Status | Meaning |
| --- | --- |
| 200 | TACACS+ server |
| 404 |  |

## PUT

Replace a TACACS+ server

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `` |  | false |  |
| `` |  | false |  |

| Status | Meaning |
| --- | --- |
| 200 | TACACS+ server |
| 404 |  |
| 409 |  |
| 422 |  |
| 428 |  |
