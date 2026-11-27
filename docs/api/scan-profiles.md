---
type: API Endpoint
title: "/api/v1/scan-profiles"
description: "GET The scan profiles (fixed nmap arguments) and whether nmap is installed on this node."
resource: "testudo:api/api/v1/scan-profiles"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/scan-profiles

## GET

The scan profiles (fixed nmap arguments) and whether nmap is installed on this node

| Status | Meaning |
| --- | --- |
| 200 | Profiles |
