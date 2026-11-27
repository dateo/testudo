---
type: API Endpoint
title: "/api/v1/assistant/turns"
description: "POST Ask a question: the answer streams as server-sent events (step, a2ui, done, turn; error). The A2UI messages are built and checked by the server."
resource: "testudo:api/api/v1/assistant/turns"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T12:25:21Z }
---

# /api/v1/assistant/turns

## POST

Ask a question: the answer streams as server-sent events (step, a2ui, done, turn; error). The A2UI messages are built and checked by the server

| Status | Meaning |
| --- | --- |
| 200 | An event stream |
| 400 |  |
| 403 |  |
| 404 |  |
| 429 |  |
| 503 |  |
