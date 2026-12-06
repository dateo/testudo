---
type: API Endpoint
title: "/api/v1/me/stream"
description: "GET Server-sent events while the app is open: \"status\" (a my_status object) first and whenever it changes, \"alert\" (an alerts item) for each new alert the caller may see, and \"end\" when the session or device token ends; the app reconnects with a new token."
tags: [api, rest]
status: stable
timestamp: "2026-12-06T19:44:03Z"
resource: "testudo:api/api/v1/me/stream"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-06T19:44:03Z }
---

# /api/v1/me/stream

## GET

Server-sent events while the app is open: "status" (a my_status object) first and whenever it changes, "alert" (an alerts item) for each new alert the caller may see, and "end" when the session or device token ends; the app reconnects with a new token

| Status | Meaning |
| --- | --- |
| 200 | An event stream |

# Citations

- `openapi`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
