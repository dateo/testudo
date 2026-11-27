---
type: API Endpoint
title: "/api/firewall/rendered"
description: "A route of the console (outside /api/v1): any method: needs view on firewall."
resource: "testudo:console/api/firewall/rendered"
sources:
  - id: routes
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/web/routeneeds.go"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/firewall/rendered

A route of the console, behind its session check; not part of the versioned configuration API.

| Method | Needs |
| --- | --- |
| any | view on firewall |
