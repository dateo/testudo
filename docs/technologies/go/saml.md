---
type: Technology
title: "SAML"
description: "Logging in to the console with a SAML 2.0 identity provider (single sign-on)."
tech: go:github.com/crewjam/saml, go:github.com/russellhaering/goxmldsig, go:github.com/beevik/etree
status: draft
tags: [sso, saml]
sources:
  - id: samlauth
    resource: "https://github.com/dateo/testudo/blob/main/internal/samlauth/"
    title: "SAML sign-in"
timestamp: "2026-11-27T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T00:00:00Z }
---

# SAML

SAML 2.0 is the XML-based single sign-on standard of enterprise identity providers. crewjam/saml implements the service provider; goxmldsig verifies XML signatures; etree handles the XML.

## Why Testudo uses it

Some identity providers, or their administrators, offer SAML only.

## How Testudo uses it

Testudo is a SAML service provider: it publishes its metadata, verifies the signed assertion and maps attributes to groups.[^samlauth]

## Debugging

- A rejected assertion: the clock, the audience (entity ID) and the certificate in the provider's metadata.
- A browser extension such as SAML-tracer shows the assertion that arrived.

## Upstream

- [crewjam/saml](https://github.com/crewjam/saml)
- [goxmldsig](https://github.com/russellhaering/goxmldsig)

## Facts

<!-- facts -->
| Dependency | Version | Licence | Declared in |
| --- | --- | --- | --- |
| `github.com/crewjam/saml` | v0.6.3 | BSD-2-Clause | `go.mod` |
| `github.com/russellhaering/goxmldsig` | v1.6.1 | Apache-2.0 | `go.mod` |
| `github.com/beevik/etree` | v1.8.1 | BSD-2-Clause | `go.mod` |

This table is written by `make docs` from the repository.
<!-- /facts -->

# Citations

- `samlauth`: [SAML sign-in](https://github.com/dateo/testudo/blob/main/internal/samlauth/)

[^samlauth]: SAML sign-in
