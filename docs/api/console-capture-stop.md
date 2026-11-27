---
type: API Endpoint
title: "/api/capture/stop"
description: "A route of the console (outside /api/v1): any method: needs capture.start on firewall or interfaces."
resource: "testudo:console/api/capture/stop"
sources:
  - id: routes
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/web/routeneeds.go"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/capture/stop

A route of the console, behind its session check; not part of the versioned configuration API.

| Method | Needs |
| --- | --- |
| any | capture.start on firewall or interfaces |
