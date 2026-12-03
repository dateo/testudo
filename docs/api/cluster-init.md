---
type: API Endpoint
title: "/api/v1/cluster/init"
description: "POST Make this node the first member of a new cluster; its model becomes the cluster's."
tags: [api, rest]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:api/api/v1/cluster/init"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# /api/v1/cluster/init

## POST

Make this node the first member of a new cluster; its model becomes the cluster's

| Status | Meaning |
| --- | --- |
| 200 | Cluster status |
| 409 | Refused; the message says why. |

# Citations

- `openapi`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
