---
type: API Endpoint
title: "/api/probe"
description: "A route of the console (outside /api/v1): any method: needs diagnose on interfaces or firewall or routing."
resource: "testudo:console/api/probe"
sources:
  - id: routes
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/web/routeneeds.go"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/probe

A route of the console, behind its session check; not part of the versioned configuration API.

| Method | Needs |
| --- | --- |
| any | diagnose on interfaces or firewall or routing |
