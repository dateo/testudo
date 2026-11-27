---
type: API Endpoint
title: "/api/v1/cluster/join"
description: "POST Make this node a member of the cluster a join token is for; the node has to be empty."
resource: "testudo:api/api/v1/cluster/join"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/cluster/join

## POST

Make this node a member of the cluster a join token is for; the node has to be empty

| Status | Meaning |
| --- | --- |
| 200 | Cluster status |
| 409 | Refused; the message says why. |
