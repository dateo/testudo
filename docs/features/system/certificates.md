---
type: Feature
title: "Certificates & credentials"
description: "Certificates and credentials: certificates (ACME, the local certificate authority, uploaded), credentials (secrets by name) and certificate authorities."
status: draft
tags: [console, system]
resource: "testudo:console/live/certs"
sources:
  - id: nav
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/assets/index.html"
    title: "The console's navigation"
  - id: page
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/assets/config.js"
    title: "The page"
  - id: lbrender
    resource: "https://github.com/dateo/testudo/blob/main/internal/lbrender/render.go"
    title: "The ACME resolvers"
timestamp: "2026-12-05T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-12-05T00:00:00Z }
---

# Certificates & credentials

Certificates and credentials: certificates (ACME, internal CA, uploaded), credentials (secrets by name) and certificate authorities.[^page]

# Why

Secrets are referenced by name everywhere and stored only in the secret store.

# How to use it

1. Request or upload a certificate.
2. Create a credential once; pick it by name where a secret is needed.

# DNS-01 from the model

A certificate with the challenge DNS-01 names a
[dynamic DNS](../network/dynamic-dns.md) entry in **DNS from**: the entry's
provider (Cloudflare, deSEC, RFC 2136 or DuckDNS) and its credential set
the challenge's TXT record. That makes wildcards (`*.example.org`) and
lines with port 80 closed work. The credential reaches the proxy as an
environment file the privileged side writes (`traefik.env`, 0600); it is
never in the rendered configuration, the logs or the audit (which names
the variables only). A new value restarts the proxy.[^lbrender] dyndns2 and
custom entries cannot set TXT records. The proxy holds one set of
credentials per provider, so two entries of the same provider with
different credentials cannot both answer DNS-01. The older way, a
provider code with its credentials in the proxy's environment set by
hand, still works.

# Where

| | |
| --- | --- |
| Navigation | System › Certificates & credentials (`#/live/ov-certs`) |
| Tabs | Overview, Certificates, Credentials, Authorities |
| Kinds of the model | [certificate](../../model/certificate.md), [credential](../../model/credential.md), [certificate_authority](../../model/certificate_authority.md) |
| Permissions | [`objects.credential`](../../permissions/objects.credential.md), [`pki.certificate`](../../permissions/pki.certificate.md), [`pki.certificate_authority`](../../permissions/pki.certificate_authority.md) |

# Citations

- `nav`: [The console's navigation](https://github.com/dateo/testudo/blob/main/internal/web/assets/index.html)
- `page`: [The page](https://github.com/dateo/testudo/blob/main/internal/web/assets/config.js)
- `lbrender`: [The ACME resolvers](https://github.com/dateo/testudo/blob/main/internal/lbrender/render.go)

[^page]: The page
[^lbrender]: The ACME resolvers
