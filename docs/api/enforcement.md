---
type: API Endpoint
title: "/api/v1/enforcement"
description: "GET Whether each kind, and the objects of ?kind= or with ?ids= (comma-separated), is applied, pending, failed, n/a here or stored only on this node."
tags: [api, rest]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:api/api/v1/enforcement"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# /api/v1/enforcement

## GET

Whether each kind, and the objects of ?kind= or with ?ids= (comma-separated), is applied, pending, failed, n/a here or stored only on this node

| Status | Meaning |
| --- | --- |
| 200 | Enforcement |

# Citations

- `openapi`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
