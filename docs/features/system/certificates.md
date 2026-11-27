---
type: Feature
title: "Certificates & credentials"
description: "Certificates and credentials: certificates (ACME, the local certificate authority, uploaded), credentials (secrets by name) and certificate authorities."
status: draft
tags: [console, system]
resource: "testudo:console/live/certs"
sources:
  - id: nav
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/web/assets/index.html"
    title: "The console's navigation"
  - id: page
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/web/assets/config.js"
    title: "The page"
generated: { by: docs-agent/1, at: 2026-11-27T00:00:00Z }
---

# Certificates & credentials

Certificates and credentials: certificates (ACME, internal CA, uploaded), credentials (secrets by name) and certificate authorities.[^page]

# Why

Secrets are referenced by name everywhere and stored only in the secret store.

# How to use it

1. Request or upload a certificate.
2. Create a credential once; pick it by name where a secret is needed.

# Where

| | |
| --- | --- |
| Navigation | System › Certificates & credentials (`#/live/certs`) |
| Tabs | Overview |
| Kinds of the model | [certificate](../../model/certificate.md), [credential](../../model/credential.md), [certificate_authority](../../model/certificate_authority.md) |
| Permissions | [`objects.credential`](../../permissions/objects.credential.md), [`pki.certificate`](../../permissions/pki.certificate.md), [`pki.certificate_authority`](../../permissions/pki.certificate_authority.md) |

[^page]: The page
