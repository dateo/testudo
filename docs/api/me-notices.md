---
type: API Endpoint
title: "/api/v1/me/notices"
description: "GET What is new for the caller, newest first, from the last seven days: pending requests of others for an approver; granted, denied, waiting, resumed, ending in ten minutes and ended for the caller's own grants; WARN and worse alerts of the node whose area the caller may view."
tags: [api, rest]
status: stable
timestamp: "2026-12-06T18:36:44Z"
resource: "testudo:api/api/v1/me/notices"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-06T18:36:44Z }
---

# /api/v1/me/notices

## GET

What is new for the caller, newest first, from the last seven days: pending requests of others for an approver; granted, denied, waiting, resumed, ending in ten minutes and ended for the caller's own grants; WARN and worse alerts of the node whose area the caller may view. A push says only that something is new; the app fetches this

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `since` | query | false | Only notices newer than this notice id |

| Status | Meaning |
| --- | --- |
| 200 | Notices |
| 400 | since is not a notice id. |

# Citations

- `openapi`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
