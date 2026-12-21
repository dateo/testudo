---
type: API Endpoint
title: "/api/v1/cluster/sign-ins/move"
description: "POST Move the cluster's sign-ins to the leader without waiting for every member to run a build that keeps them so; audited."
tags: [api, rest]
status: stable
timestamp: "2026-12-19T10:31:38Z"
resource: "testudo:api/api/v1/cluster/sign-ins/move"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-19T10:31:38Z }
---

# /api/v1/cluster/sign-ins/move

## POST

Move the cluster's sign-ins to the leader without waiting for every member to run a build that keeps them so; audited

| Status | Meaning |
| --- | --- |
| 200 | Cluster status |
| 409 | Refused; the message says why. |

# Citations

- `openapi`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
