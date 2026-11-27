---
type: API Endpoint
title: "/api/v1/history"
description: "GET Committed records, newest first, with before and after per object."
resource: "testudo:api/api/v1/history"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/history

## GET

Committed records, newest first, with before and after per object

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `before` | query | false |  |
| `limit` | query | false |  |

| Status | Meaning |
| --- | --- |
| 200 | Records |
