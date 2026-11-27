---
type: API Endpoint
title: "/api/v1/infra-changes"
description: "GET What changed between polls (ports, VLANs, neighbours, MACs), newest first; ?days= (7, at most 30) and ?device=."
resource: "testudo:api/api/v1/infra-changes"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/infra-changes

## GET

What changed between polls (ports, VLANs, neighbours, MACs), newest first; ?days= (7, at most 30) and ?device=

| Status | Meaning |
| --- | --- |
| 200 | Changes |
