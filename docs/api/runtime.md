---
type: API Endpoint
title: "/api/v1/runtime"
description: "GET What the model's objects do in the running system: packet-filter path, per-object counters, state of run-time aliases."
resource: "testudo:api/api/v1/runtime"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/runtime

## GET

What the model's objects do in the running system: packet-filter path, per-object counters, state of run-time aliases

| Status | Meaning |
| --- | --- |
| 200 | Runtime state |
