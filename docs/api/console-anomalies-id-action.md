---
type: API Endpoint
title: "/api/v1/anomalies/{id}/{action}"
description: "A route of the console (outside /api/v1): POST: needs diagnose on interfaces or firewall or routing."
resource: "testudo:console/api/v1/anomalies/{id}/{action}"
sources:
  - id: routes
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/web/routeneeds.go"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/anomalies/{id}/{action}

A route of the console, behind its session check; not part of the versioned configuration API.

| Method | Needs |
| --- | --- |
| POST | diagnose on interfaces or firewall or routing |
