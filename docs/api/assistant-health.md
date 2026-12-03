---
type: API Endpoint
title: "/api/v1/assistant/health"
description: "GET The assistant's chain on this node (node settings, model, address, reachability, use, last failure) for whoever may read the model endpoints."
tags: [api, rest]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:api/api/v1/assistant/health"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# /api/v1/assistant/health

## GET

The assistant's chain on this node (node settings, model, address, reachability, use, last failure) for whoever may read the model endpoints

| Status | Meaning |
| --- | --- |
| 200 | Health |
| 403 |  |

# Citations

- `openapi`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
