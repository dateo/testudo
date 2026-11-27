---
type: API Endpoint
title: "/api/v1/cluster/members/{id}/{action}"
description: "POST promote a member to voter or demote it."
resource: "testudo:api/api/v1/cluster/members/{id}/{action}"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/cluster/members/{id}/{action}

## POST

promote a member to voter or demote it

| Status | Meaning |
| --- | --- |
| 200 | Cluster status |
| 409 | Refused; the message says why. |
