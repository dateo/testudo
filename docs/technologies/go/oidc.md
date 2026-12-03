---
type: Technology
title: "OpenID Connect and OAuth 2.0"
description: "Single sign-on with OIDC providers: discovery, token validation and the OAuth 2.0 code flow."
tech: go:github.com/coreos/go-oidc/v3, go:golang.org/x/oauth2, go:github.com/go-jose/go-jose/v4
status: draft
tags: [sso, oidc]
sources:
  - id: oidcauth
    resource: "https://github.com/dateo/testudo/blob/main/internal/oidcauth/"
    title: "OIDC sign-in"
timestamp: "2026-11-27T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T00:00:00Z }
---

# OpenID Connect and OAuth 2.0

OpenID Connect is an identity layer on OAuth 2.0: the provider signs an ID token that names the user. go-oidc verifies it, x/oauth2 runs the code flow, go-jose handles the JOSE signatures (the tests sign their own tokens with it).

## Why Testudo uses it

Most organisations already have an identity provider (Entra ID, Keycloak, Okta, Google). Users of type `oidc` sign in there, and groups map to roles.

## How Testudo uses it

The sign-in runs the authorisation code flow with PKCE and verifies the ID token against the provider's keys; the client secret is in the secret store.[^oidcauth] See [identity and permissions](../../architecture/identity-and-permissions.md).

## Debugging

- An invalid token: the issuer URL must match exactly, and the node's clock must be right (see [chrony](../daemons/chrony.md)).
- The redirect URL registered at the provider must match the console's external address.

## Upstream

- [go-oidc](https://github.com/coreos/go-oidc)
- [OpenID Connect](https://openid.net/developers/how-connect-works/)

## Facts

<!-- facts -->
| Dependency | Version | Licence | Declared in |
| --- | --- | --- | --- |
| `github.com/coreos/go-oidc/v3` | v3.11.0 | Apache-2.0 | `go.mod` |
| `golang.org/x/oauth2` | v0.27.0 | BSD-3-Clause | `go.mod` |
| `github.com/go-jose/go-jose/v4` | v4.1.6 | Apache-2.0 | `go.mod` |

This table is written by `make docs` from the repository.
<!-- /facts -->

# Citations

- `oidcauth`: [OIDC sign-in](https://github.com/dateo/testudo/blob/main/internal/oidcauth/)

[^oidcauth]: OIDC sign-in
