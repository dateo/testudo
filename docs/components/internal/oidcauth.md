---
type: Component
title: "internal/oidcauth"
description: "Package oidcauth is the OpenID Connect relying party: the authorization code flow with PKCE, strict validation of ID tokens, refresh, logout at the provider and logout by the provider (back-channel)."
resource: "testudo:go/internal/oidcauth"
sources:
  - id: package
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/oidcauth/"
generated: { by: process:docgen, at: 2026-11-27T06:29:13Z }
---

# internal/oidcauth

## Responsibility

Package oidcauth is the OpenID Connect relying party: the authorization code flow with PKCE, strict validation of ID tokens, refresh, logout at the provider and logout by the provider (back-channel).[^package]

| | |
| --- | --- |
| Package | `github.com/noahzmr/testudo/internal/oidcauth` |
| Files | 1 |

## Used by

- [internal/web](web.md)

## Technologies

- [oidc](../../technologies/go/oidc.md)

[^package]: The package in the repository
