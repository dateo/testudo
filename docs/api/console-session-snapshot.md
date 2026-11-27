---
type: API Endpoint
title: "/api/session/snapshot"
description: "A route of the console (outside /api/v1): any method: needs view on access."
resource: "testudo:console/api/session/snapshot"
sources:
  - id: routes
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/web/routeneeds.go"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/session/snapshot

A route of the console, behind its session check; not part of the versioned configuration API.

| Method | Needs |
| --- | --- |
| any | view on access |
