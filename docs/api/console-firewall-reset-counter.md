---
type: API Endpoint
title: "/api/firewall/reset-counter"
description: "A route of the console (outside /api/v1): any method: needs update on firewall."
resource: "testudo:console/api/firewall/reset-counter"
sources:
  - id: routes
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/web/routeneeds.go"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/firewall/reset-counter

A route of the console, behind its session check; not part of the versioned configuration API.

| Method | Needs |
| --- | --- |
| any | update on firewall |
