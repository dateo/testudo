---
type: API Endpoint
title: "/api/v1/apply/confirm"
description: "POST Keep the pending change."
resource: "testudo:api/api/v1/apply/confirm"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/apply/confirm

## POST

Keep the pending change

| Status | Meaning |
| --- | --- |
| 204 | Done |
| 409 | Nothing is waiting for confirmation. |
