---
type: API Endpoint
title: "/api/v1/assistant-conversations/{id}/export"
description: "GET One of the caller's conversations as Markdown."
resource: "testudo:api/api/v1/assistant-conversations/{id}/export"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T12:25:21Z }
---

# /api/v1/assistant-conversations/{id}/export

## GET

One of the caller's conversations as Markdown

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `id` | path | true |  |

| Status | Meaning |
| --- | --- |
| 200 | Markdown |
| 404 |  |
