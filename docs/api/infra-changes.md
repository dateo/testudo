---
type: API Endpoint
title: "/api/v1/infra-changes"
description: "GET What changed between polls (ports, VLANs, neighbours, MACs), newest first; ?days= (7, at most 30) and ?device=."
tags: [api, rest]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:api/api/v1/infra-changes"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# /api/v1/infra-changes

## GET

What changed between polls (ports, VLANs, neighbours, MACs), newest first; ?days= (7, at most 30) and ?device=

| Status | Meaning |
| --- | --- |
| 200 | Changes |

# Citations

- `openapi`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
