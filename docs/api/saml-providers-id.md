---
type: API Endpoint
title: "/api/v1/saml-providers/{id}"
description: "DELETE Delete a SAML identity provider; GET Read a SAML identity provider; PUT Replace a SAML identity provider."
resource: "testudo:api/api/v1/saml-providers/{id}"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/saml-providers/{id}

## DELETE

Delete a SAML identity provider

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `` |  | false |  |
| `` |  | false |  |

| Status | Meaning |
| --- | --- |
| 204 | Deleted |
| 404 |  |
| 409 |  |
| 428 |  |

## GET

Read a SAML identity provider

| Status | Meaning |
| --- | --- |
| 200 | SAML identity provider |
| 404 |  |

## PUT

Replace a SAML identity provider

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `` |  | false |  |
| `` |  | false |  |

| Status | Meaning |
| --- | --- |
| 200 | SAML identity provider |
| 404 |  |
| 409 |  |
| 422 |  |
| 428 |  |
