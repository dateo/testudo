---
type: API Endpoint
title: "/api/v1/export"
description: "GET The whole model including secrets (backup); needs system:write."
resource: "testudo:api/api/v1/export"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/export

## GET

The whole model including secrets (backup); needs system:write

| Status | Meaning |
| --- | --- |
| 200 | Snapshot |
