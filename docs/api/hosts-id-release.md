---
type: API Endpoint
title: "/api/v1/hosts/{id}/release"
description: "GET What deleting a host concerns: the objects derived from it, each with detach or delete as writes, and the references that block the delete."
tags: [api, rest]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:api/api/v1/hosts/{id}/release"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# /api/v1/hosts/{id}/release

## GET

What deleting a host concerns: the objects derived from it, each with detach or delete as writes, and the references that block the delete

| Status | Meaning |
| --- | --- |
| 200 | Dependents |

# Citations

- `openapi`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
