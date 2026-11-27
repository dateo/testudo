---
type: API Endpoint
title: "/api/v1/cluster/token"
description: "POST Issue a join token: good once, for a limited time."
resource: "testudo:api/api/v1/cluster/token"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/cluster/token

## POST

Issue a join token: good once, for a limited time

| Status | Meaning |
| --- | --- |
| 201 | Token |
| 409 | Refused. |
