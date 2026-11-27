---
type: API Endpoint
title: "/api/v1/nac/enrolment-codes"
description: "POST Makes a one-time code with which a device enrols a client certificate for an endpoint over EST (POST /.well-known/est/simpleenroll, the code as the HTTP Basic password); shown once, valid valid_days (default 7, at most 30); with authority, an external authority's EST service signs. Audited."
resource: "testudo:api/api/v1/nac/enrolment-codes"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/nac/enrolment-codes

## POST

Makes a one-time code with which a device enrols a client certificate for an endpoint over EST (POST /.well-known/est/simpleenroll, the code as the HTTP Basic password); shown once, valid valid_days (default 7, at most 30); with authority, an external authority's EST service signs. Audited

| Status | Meaning |
| --- | --- |
| 201 | Code |
| 400 |  |
| 422 |  |
