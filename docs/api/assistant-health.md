---
type: API Endpoint
title: "/api/v1/assistant/health"
description: "GET The assistant's chain on this node (node settings, model, address, reachability, use, last failure) for whoever may read the model endpoints."
resource: "testudo:api/api/v1/assistant/health"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T17:41:10Z }
---

# /api/v1/assistant/health

## GET

The assistant's chain on this node (node settings, model, address, reachability, use, last failure) for whoever may read the model endpoints

| Status | Meaning |
| --- | --- |
| 200 | Health |
| 403 |  |
