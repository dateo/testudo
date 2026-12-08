---
type: API Endpoint
title: "/api/v1/me/access/grants"
description: "GET The caller's own grants, newest first."
tags: [api, rest]
status: stable
timestamp: "2026-12-08T14:32:09Z"
resource: "testudo:api/api/v1/me/access/grants"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-08T14:32:09Z }
---

# /api/v1/me/access/grants

## GET

The caller's own grants, newest first

| Status | Meaning |
| --- | --- |
| 200 | Grants |
| 401 | No device token, or it ran out or its device was disabled or unpaired. |
| 503 | Privileged access is not running on this node. |

# Citations

- `openapi`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
