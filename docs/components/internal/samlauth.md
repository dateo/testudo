---
type: Component
title: "internal/samlauth"
description: "Package samlauth is the console's side of SAML 2.0 single sign-on: a service provider that sends the browser to an identity provider (Entra ID, AD FS, Keycloak, Okta, Shibboleth...) with a signed or unsigned request and accepts the signed answer it posts back."
resource: "testudo:go/internal/samlauth"
sources:
  - id: package
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/samlauth/"
generated: { by: process:docgen, at: 2026-11-27T06:29:13Z }
---

# internal/samlauth

## Responsibility

Package samlauth is the console's side of SAML 2.0 single sign-on: a service provider that sends the browser to an identity provider (Entra ID, AD FS, Keycloak, Okta, Shibboleth...) with a signed or unsigned request and accepts the signed answer it posts back.[^package]

| | |
| --- | --- |
| Package | `github.com/noahzmr/testudo/internal/samlauth` |
| Files | 2 |

## Used by

- [internal/web](web.md)

## Technologies

- [saml](../../technologies/go/saml.md)

[^package]: The package in the repository
