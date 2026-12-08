---
type: API Endpoint
title: "/api/v1/me/access/requests"
description: "POST Request access to a resource; without approval the grant is active at once, otherwise it waits for an approver."
tags: [api, rest]
status: stable
timestamp: "2026-12-08T14:32:09Z"
resource: "testudo:api/api/v1/me/access/requests"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-08T14:32:09Z }
---

# /api/v1/me/access/requests

## POST

Request access to a resource; without approval the grant is active at once, otherwise it waits for an approver

| Status | Meaning |
| --- | --- |
| 200 | The grant |
| 400 | The body is not the JSON object expected. |
| 401 | No device token, or it ran out or its device was disabled or unpaired. |
| 403 | The caller may not request access, or a second factor is needed. |
| 404 | No such resource. |
| 422 | No policy allows it, no justification, the caller has no WireGuard peer, or another refusal of the access manager. |
| 503 | Privileged access is not running on this node. |

# Citations

- `openapi`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
