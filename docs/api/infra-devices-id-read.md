---
type: API Endpoint
title: "/api/v1/infra-devices/{id}/read"
description: "POST Read every section of a device this node reads now (state, addresses, configuration, inventory)."
resource: "testudo:api/api/v1/infra-devices/{id}/read"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/infra-devices/{id}/read

## POST

Read every section of a device this node reads now (state, addresses, configuration, inventory)

| Status | Meaning |
| --- | --- |
| 202 | Reading |
| 403 |  |
| 404 |  |
