---
type: API Endpoint
title: "/api/v1/lb/firewall-hints"
description: "GET Per load-balancer service: whether a filter rule lets clients in, and the rule that would; nothing is created."
resource: "testudo:api/api/v1/lb/firewall-hints"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/lb/firewall-hints

## GET

Per load-balancer service: whether a filter rule lets clients in, and the rule that would; nothing is created

| Status | Meaning |
| --- | --- |
| 200 | Hints |
