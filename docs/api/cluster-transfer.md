---
type: API Endpoint
title: "/api/v1/cluster/transfer"
description: "POST Hand leadership to another voter."
resource: "testudo:api/api/v1/cluster/transfer"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/cluster/transfer

## POST

Hand leadership to another voter

| Status | Meaning |
| --- | --- |
| 200 | Cluster status |
| 409 | Refused; the message says why. |
