---
type: API Endpoint
title: "/api/v1/me/status"
description: "GET The caller's status for the app's overview and widget: open and seen alerts of the areas they may view with the worst severity, their grants in force and the waiting ones, and requests for an approver."
tags: [api, rest]
status: stable
timestamp: "2026-12-08T18:49:57Z"
resource: "testudo:api/api/v1/me/status"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-08T18:49:57Z }
---

# /api/v1/me/status

## GET

The caller's status for the app's overview and widget: open and seen alerts of the areas they may view with the worst severity, their grants in force and the waiting ones, and requests for an approver

| Status | Meaning |
| --- | --- |
| 200 | Status |
| 401 | No device token, or it ran out or its device was disabled or unpaired. |

# Citations

- `openapi`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
