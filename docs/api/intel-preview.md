---
type: API Endpoint
title: "/api/v1/intel/preview"
description: "POST Read an unsaved intelligence source once, from the content sent or from where it says: records by type, samples, rejects with the reason, overlap with the sources here; nothing is kept."
tags: [api, rest]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:api/api/v1/intel/preview"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# /api/v1/intel/preview

## POST

Read an unsaved intelligence source once, from the content sent or from where it says: records by type, samples, rejects with the reason, overlap with the sources here; nothing is kept

| Status | Meaning |
| --- | --- |
| 200 | Preview |
| 400 |  |
| 403 |  |

# Citations

- `openapi`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
