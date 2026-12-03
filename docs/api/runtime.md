---
type: API Endpoint
title: "/api/v1/runtime"
description: "GET What the model's objects do in the running system: packet-filter path, per-object counters, state of run-time aliases."
tags: [api, rest]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:api/api/v1/runtime"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# /api/v1/runtime

## GET

What the model's objects do in the running system: packet-filter path, per-object counters, state of run-time aliases

| Status | Meaning |
| --- | --- |
| 200 | Runtime state |

# Citations

- `openapi`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
