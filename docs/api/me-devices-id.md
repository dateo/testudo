---
type: API Endpoint
title: "/api/v1/me/devices/{id}"
description: "DELETE Unpair one of the caller's phones: the device object goes and its tokens end."
tags: [api, rest]
status: stable
timestamp: "2026-12-06T10:19:25Z"
resource: "testudo:api/api/v1/me/devices/{id}"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-06T10:19:25Z }
---

# /api/v1/me/devices/{id}

## DELETE

Unpair one of the caller's phones: the device object goes and its tokens end

| Status | Meaning |
| --- | --- |
| 204 | Unpaired |
| 404 |  |

# Citations

- `openapi`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
