---
type: API Endpoint
title: "/api/v1/intel/preview"
description: "POST Read an unsaved intelligence source once, from the content sent or from where it says: records by type, samples, rejects with the reason, overlap with the sources here; nothing is kept."
resource: "testudo:api/api/v1/intel/preview"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/intel/preview

## POST

Read an unsaved intelligence source once, from the content sent or from where it says: records by type, samples, rejects with the reason, overlap with the sources here; nothing is kept

| Status | Meaning |
| --- | --- |
| 200 | Preview |
| 400 |  |
| 403 |  |
