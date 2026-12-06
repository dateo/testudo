---
type: API Endpoint
title: "/api/v1/me/access/grants/{id}/revoke"
description: "POST End a grant now: the caller's own, or any as an approver; its flows are cut."
tags: [api, rest]
status: stable
timestamp: "2026-12-06T10:19:25Z"
resource: "testudo:api/api/v1/me/access/grants/{id}/revoke"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-06T10:19:25Z }
---

# /api/v1/me/access/grants/{id}/revoke

## POST

End a grant now: the caller's own, or any as an approver; its flows are cut

| Status | Meaning |
| --- | --- |
| 200 | The grant |
| 403 | Not the caller's grant. |
| 404 |  |

# Citations

- `openapi`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
