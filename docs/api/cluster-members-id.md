---
type: API Endpoint
title: "/api/v1/cluster/members/{id}"
description: "DELETE Remove a member and revoke its certificate."
resource: "testudo:api/api/v1/cluster/members/{id}"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/cluster/members/{id}

## DELETE

Remove a member and revoke its certificate

| Status | Meaning |
| --- | --- |
| 200 | Cluster status |
| 409 | Refused; the message says why. |
