---
type: API Endpoint
title: "/api/v1/dhcp/leases"
description: "GET The addresses this node's DHCP servers handed out, newest expiry first."
resource: "testudo:api/api/v1/dhcp/leases"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/dhcp/leases

## GET

The addresses this node's DHCP servers handed out, newest expiry first

| Status | Meaning |
| --- | --- |
| 200 | Leases |
