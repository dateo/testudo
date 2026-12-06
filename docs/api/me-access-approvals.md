---
type: API Endpoint
title: "/api/v1/me/access/approvals"
description: "GET The pending requests the caller may decide, oldest first; never the caller's own, and none for a role that cannot approve."
tags: [api, rest]
status: stable
timestamp: "2026-12-06T10:39:55Z"
resource: "testudo:api/api/v1/me/access/approvals"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-06T10:39:55Z }
---

# /api/v1/me/access/approvals

## GET

The pending requests the caller may decide, oldest first; never the caller's own, and none for a role that cannot approve

| Status | Meaning |
| --- | --- |
| 200 | Pending requests |
| 503 | Privileged access is not running on this node. |

# Citations

- `openapi`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
