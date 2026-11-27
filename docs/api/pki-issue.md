---
type: API Endpoint
title: "/api/v1/pki/issue"
description: "POST Issue a certificate from the internal authority; the key stays in the node's secret store and the answer holds the fields of a certificate object."
resource: "testudo:api/api/v1/pki/issue"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/pki/issue

## POST

Issue a certificate from the internal authority; the key stays in the node's secret store and the answer holds the fields of a certificate object

| Status | Meaning |
| --- | --- |
| 201 | Certificate fields |
| 422 |  |
