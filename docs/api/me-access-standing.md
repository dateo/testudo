---
type: API Endpoint
title: "/api/v1/me/access/standing"
description: "GET The caller's standing access (ADR 0043): the resources policies let them reach without asking, with target, ports, policy and device or time conditions, and the grant in force that pauses it, if any (ADR 0045)."
tags: [api, rest]
status: stable
timestamp: "2026-12-08T18:49:57Z"
resource: "testudo:api/api/v1/me/access/standing"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-08T18:49:57Z }
---

# /api/v1/me/access/standing

## GET

The caller's standing access (ADR 0043): the resources policies let them reach without asking, with target, ports, policy and device or time conditions, and the grant in force that pauses it, if any (ADR 0045)

| Status | Meaning |
| --- | --- |
| 200 | Standing access |
| 401 | No device token, or it ran out or its device was disabled or unpaired. |

# Citations

- `openapi`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
