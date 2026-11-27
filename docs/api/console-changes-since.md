---
type: API Endpoint
title: "/api/v1/changes/since"
description: "A route of the console (outside /api/v1): GET: needs a signed-in session."
resource: "testudo:console/api/v1/changes/since"
sources:
  - id: routes
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/web/routeneeds.go"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/changes/since

A route of the console, behind its session check; not part of the versioned configuration API.

| Method | Needs |
| --- | --- |
| GET | a signed-in session |
