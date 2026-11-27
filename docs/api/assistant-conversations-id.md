---
type: API Endpoint
title: "/api/v1/assistant-conversations/{id}"
description: "DELETE Delete one of the caller's conversations; GET One of the caller's conversations with its turns."
resource: "testudo:api/api/v1/assistant-conversations/{id}"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T12:25:21Z }
---

# /api/v1/assistant-conversations/{id}

## DELETE

Delete one of the caller's conversations

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `id` | path | true |  |

| Status | Meaning |
| --- | --- |
| 204 | Deleted |
| 404 |  |

## GET

One of the caller's conversations with its turns

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `id` | path | true |  |

| Status | Meaning |
| --- | --- |
| 200 | Conversation |
| 404 |  |
