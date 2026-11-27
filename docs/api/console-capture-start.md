---
type: API Endpoint
title: "/api/capture/start"
description: "A route of the console (outside /api/v1): any method: needs capture.start on firewall or interfaces."
resource: "testudo:console/api/capture/start"
sources:
  - id: routes
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/web/routeneeds.go"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/capture/start

A route of the console, behind its session check; not part of the versioned configuration API.

| Method | Needs |
| --- | --- |
| any | capture.start on firewall or interfaces |
