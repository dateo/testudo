---
type: API Endpoint
title: "/api/devices/{id}"
description: "A route of the console (outside /api/v1): GET: needs view on discovery."
resource: "testudo:console/api/devices/{id}"
sources:
  - id: routes
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/web/routeneeds.go"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/devices/{id}

A route of the console, behind its session check; not part of the versioned configuration API.

| Method | Needs |
| --- | --- |
| GET | view on discovery |
