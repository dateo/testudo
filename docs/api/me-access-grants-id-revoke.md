---
type: API Endpoint
title: "/api/v1/me/access/grants/{id}/revoke"
description: "POST End a grant now: the caller's own, or any as an approver; its flows are cut."
tags: [api, rest]
status: stable
timestamp: "2026-12-08T14:32:09Z"
resource: "testudo:api/api/v1/me/access/grants/{id}/revoke"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-08T14:32:09Z }
---

# /api/v1/me/access/grants/{id}/revoke

## POST

End a grant now: the caller's own, or any as an approver; its flows are cut

| Status | Meaning |
| --- | --- |
| 200 | The grant |
| 400 | The body is not the JSON object expected. |
| 401 | No device token, or it ran out or its device was disabled or unpaired. |
| 403 | Not the caller's grant. |
| 404 |  |
| 409 | The grant is not active or pending any more (it ended already). |
| 422 | The access manager refused it for another reason. |
| 503 | Privileged access is not running on this node. |

# Citations

- `openapi`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
