---
type: API Endpoint
title: "/api/v1/pki/ca"
description: "GET The internal authority's certificate in PEM, for clients to trust."
resource: "testudo:api/api/v1/pki/ca"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/pki/ca

## GET

The internal authority's certificate in PEM, for clients to trust

| Status | Meaning |
| --- | --- |
| 200 | PEM certificate |
