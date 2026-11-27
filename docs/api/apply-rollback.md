---
type: API Endpoint
title: "/api/v1/apply/rollback"
description: "POST Take the pending change back now."
resource: "testudo:api/api/v1/apply/rollback"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/apply/rollback

## POST

Take the pending change back now

| Status | Meaning |
| --- | --- |
| 204 | Done |
| 409 | Nothing is waiting for confirmation. |
