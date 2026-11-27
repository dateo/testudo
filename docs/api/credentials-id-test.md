---
type: API Endpoint
title: "/api/v1/credentials/{id}/test"
description: "POST Try a credential for every object that uses it, the way that object does; needs the right to change credentials."
resource: "testudo:api/api/v1/credentials/{id}/test"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/credentials/{id}/test

## POST

Try a credential for every object that uses it, the way that object does; needs the right to change credentials

| Status | Meaning |
| --- | --- |
| 200 | Results |
| 404 |  |
