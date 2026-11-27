---
type: API Endpoint
title: "/api/v1/ldap-directories/{id}"
description: "DELETE Delete a LDAP directory; GET Read a LDAP directory; PUT Replace a LDAP directory."
resource: "testudo:api/api/v1/ldap-directories/{id}"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/ldap-directories/{id}

## DELETE

Delete a LDAP directory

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

Read a LDAP directory

| Status | Meaning |
| --- | --- |
| 200 | LDAP directory |
| 404 |  |

## PUT

Replace a LDAP directory

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `` |  | false |  |
| `` |  | false |  |

| Status | Meaning |
| --- | --- |
| 200 | LDAP directory |
| 404 |  |
| 409 |  |
| 422 |  |
| 428 |  |
