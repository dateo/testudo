---
type: API Endpoint
title: "/api/v1/pki/import"
description: "POST Store the private key of a certificate issued elsewhere, after checking that it belongs to the certificate; the key is never returned."
resource: "testudo:api/api/v1/pki/import"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/pki/import

## POST

Store the private key of a certificate issued elsewhere, after checking that it belongs to the certificate; the key is never returned

| Status | Meaning |
| --- | --- |
| 201 | Certificate fields |
| 422 |  |
