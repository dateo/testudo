---
type: API Endpoint
title: "/api/v1/wg/tunnel-key"
description: "POST Create a tunnel's private key in the node's secret store; returns the entry name and the public key."
resource: "testudo:api/api/v1/wg/tunnel-key"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/wg/tunnel-key

## POST

Create a tunnel's private key in the node's secret store; returns the entry name and the public key

| Status | Meaning |
| --- | --- |
| 201 | Created |
