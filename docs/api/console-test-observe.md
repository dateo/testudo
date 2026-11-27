---
type: API Endpoint
title: "/api/test/observe"
description: "A route of the console (outside /api/v1): POST: needs a permission for everything (an administrator)."
resource: "testudo:console/api/test/observe"
sources:
  - id: routes
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/web/routeneeds.go"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/test/observe

A route of the console, behind its session check; not part of the versioned configuration API.

| Method | Needs |
| --- | --- |
| POST | a permission for everything (an administrator) |
