---
type: API Endpoint
title: "/api/v1/nac/certificates"
description: "POST Signs a client certificate request (PEM; the key stays on the device) with Testudo's network access authority for a year: the name is the request's CN unless cn is given; with endpoint the endpoint is bound to the certificate. Audited."
resource: "testudo:api/api/v1/nac/certificates"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/nac/certificates

## POST

Signs a client certificate request (PEM; the key stays on the device) with Testudo's network access authority for a year: the name is the request's CN unless cn is given; with endpoint the endpoint is bound to the certificate. Audited

| Status | Meaning |
| --- | --- |
| 201 | Issued |
| 422 |  |
