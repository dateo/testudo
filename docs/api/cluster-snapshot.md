---
type: API Endpoint
title: "/api/v1/cluster/snapshot"
description: "POST Write the consensus state to a snapshot now, so that a backup made next holds it."
resource: "testudo:api/api/v1/cluster/snapshot"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/cluster/snapshot

## POST

Write the consensus state to a snapshot now, so that a backup made next holds it

| Status | Meaning |
| --- | --- |
| 200 | Cluster status |
| 409 | Refused; the message says why. |
