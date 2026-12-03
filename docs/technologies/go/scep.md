---
type: Technology
title: "SCEP and PKCS #7"
description: "Certificate enrolment of devices for network access, over SCEP."
tech: go:github.com/smallstep/scep, go:github.com/smallstep/pkcs7
status: draft
tags: [nac, pki, scep]
sources:
  - id: scep
    resource: "https://github.com/dateo/testudo/blob/main/internal/engine/nac_scep.go"
    title: "SCEP for network access"
timestamp: "2026-11-27T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T00:00:00Z }
---

# SCEP and PKCS #7

SCEP (RFC 8894) is the certificate enrolment protocol of MDMs (Intune and others) and network equipment. Its messages are PKCS #7.

## Why Testudo uses it

EAP-TLS needs a certificate on every device; devices managed by an MDM enrol them over SCEP.

## How Testudo uses it

Devices enrol with a one-time code as the challenge password; Testudo's authority signs, and its registration authority decrypts the requests and signs the answers.[^scep] See [NAC](../../architecture/nac.md).

## Debugging

- A refused enrolment: the one-time code's state and the NAC log.
- `sscep` from a test host sends a SCEP request by hand.

## Upstream

- [smallstep/scep](https://github.com/smallstep/scep)
- [RFC 8894](https://www.rfc-editor.org/rfc/rfc8894)

## Facts

<!-- facts -->
| Dependency | Version | Licence | Declared in |
| --- | --- | --- | --- |
| `github.com/smallstep/scep` | v0.1.0 | MIT | `go.mod` |
| `github.com/smallstep/pkcs7` | v0.2.3 | MIT | `go.mod` |

This table is written by `make docs` from the repository.
<!-- /facts -->

# Citations

- `scep`: [SCEP for network access](https://github.com/dateo/testudo/blob/main/internal/engine/nac_scep.go)

[^scep]: SCEP for network access
