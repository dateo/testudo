---
type: API Endpoint
title: "/api/v1/services/catalog"
description: "GET The built-in service names by protocol and port, read-only."
resource: "testudo:api/api/v1/services/catalog"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/services/catalog

## GET

The built-in service names by protocol and port, read-only

| Status | Meaning |
| --- | --- |
| 200 | Services |
