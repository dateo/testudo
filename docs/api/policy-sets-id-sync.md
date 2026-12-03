---
type: API Endpoint
title: "/api/v1/policy-sets/{id}/sync"
description: "POST The changes that make the rules of every placement of a policy set what the set says, as a change set to review and apply; nothing is applied."
tags: [api, rest]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:api/api/v1/policy-sets/{id}/sync"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# /api/v1/policy-sets/{id}/sync

## POST

The changes that make the rules of every placement of a policy set what the set says, as a change set to review and apply; nothing is applied

| Status | Meaning |
| --- | --- |
| 200 | Change set to review |

# Citations

- `openapi`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
