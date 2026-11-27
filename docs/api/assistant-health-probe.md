---
type: API Endpoint
title: "/api/v1/assistant/health/probe"
description: "POST As GET /api/v1/assistant/health, and ask the model one test question with one tool."
resource: "testudo:api/api/v1/assistant/health/probe"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T17:41:10Z }
---

# /api/v1/assistant/health/probe

## POST

As GET /api/v1/assistant/health, and ask the model one test question with one tool

| Status | Meaning |
| --- | --- |
| 200 | Health |
| 403 |  |
