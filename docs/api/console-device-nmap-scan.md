---
type: API Endpoint
title: "/api/device/nmap-scan"
description: "A route of the console (outside /api/v1): any method: needs scan.start on discovery."
resource: "testudo:console/api/device/nmap-scan"
sources:
  - id: routes
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/web/routeneeds.go"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/device/nmap-scan

A route of the console, behind its session check; not part of the versioned configuration API.

| Method | Needs |
| --- | --- |
| any | scan.start on discovery |
