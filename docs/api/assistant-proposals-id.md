---
type: API Endpoint
title: "/api/v1/assistant-proposals/{id}"
description: "GET One of the caller's proposals with its ops, for Edit first."
resource: "testudo:api/api/v1/assistant-proposals/{id}"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T14:25:14Z }
---

# /api/v1/assistant-proposals/{id}

## GET

One of the caller's proposals with its ops, for Edit first

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `id` | path | true |  |

| Status | Meaning |
| --- | --- |
| 200 | Proposal |
| 404 |  |
