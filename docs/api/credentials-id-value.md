---
type: API Endpoint
title: "/api/v1/credentials/{id}/value"
description: "PUT Write a credential's value to the node's secret store; the credential records that it is set, when and by whom. The value is never sent back by any interface."
resource: "testudo:api/api/v1/credentials/{id}/value"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/credentials/{id}/value

## PUT

Write a credential's value to the node's secret store; the credential records that it is set, when and by whom. The value is never sent back by any interface

| Status | Meaning |
| --- | --- |
| 200 | The credential |
| 404 |  |
| 422 |  |
