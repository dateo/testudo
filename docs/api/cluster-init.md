---
type: API Endpoint
title: "/api/v1/cluster/init"
description: "POST Make this node the first member of a new cluster; its model becomes the cluster's."
resource: "testudo:api/api/v1/cluster/init"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/cluster/init

## POST

Make this node the first member of a new cluster; its model becomes the cluster's

| Status | Meaning |
| --- | --- |
| 200 | Cluster status |
| 409 | Refused; the message says why. |
