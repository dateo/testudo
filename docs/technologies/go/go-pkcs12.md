---
type: Technology
title: "go-pkcs12"
description: "PKCS#12 in pure Go: Testudo packs a device's key and certificate for Enterprise Wi-Fi with it."
tech: go:software.sslmate.com/src/go-pkcs12
status: draft
tags: [wifi, nac, certificates]
sources:
  - id: profile
    resource: "https://github.com/dateo/testudo/blob/main/internal/wifiprofile/apple.go"
    title: "The Apple profile and the PKCS#12 file"
  - id: tests
    resource: "https://github.com/dateo/testudo/blob/main/internal/wifiprofile/apple_tls_test.go"
    title: "The tests that open the file again"
  - id: adr
    resource: "https://github.com/dateo/testudo/blob/main/docs/decisions/0037-wifi-access-point.md"
    title: "ADR 0037: Wi-Fi access point, W14"
timestamp: "2026-12-05T12:00:00Z"
generated: { by: docs-agent/1, at: 2026-12-05T12:00:00Z }
---

# go-pkcs12

`software.sslmate.com/src/go-pkcs12` reads and writes PKCS#12 files
(`.p12`, `.pfx`): a private key with its certificate and chain under a
password. It is pure Go and BSD-3-Clause licensed; the standard library
has no PKCS#12 encoder.

## Why Testudo uses it

A device set up at the guest portal for an Enterprise Wi-Fi network gets
a certificate and key of its own (EAP-TLS). Phones and laptops take a
key only inside a PKCS#12 file: an Apple configuration profile carries
one as its identity payload, and Android imports one from a file.[^adr]

## How Testudo uses it

The key is made on the node, packed with the certificate and the
authority's chain under a random password, handed out once and kept
nowhere.[^profile] Testudo uses the older encryption (`LegacyDES`, 3DES
with SHA-1), the one every phone opens; the file lives minutes and its
password goes beside it. The tests open the file again with the library's
decoder and check it holds the device's key, certificate and chain.[^tests]

## Debugging

- `openssl pkcs12 -in device.p12 -info -legacy` shows what a file holds.
- An iPhone that says the profile's password is wrong usually got a
  profile from an older build: download it again.

## Upstream

- [go-pkcs12](https://github.com/SSLMate/go-pkcs12)
- [RFC 7292: PKCS #12](https://www.rfc-editor.org/rfc/rfc7292)

## Facts

<!-- facts -->
| Dependency | Version | Licence | Declared in |
| --- | --- | --- | --- |
| `software.sslmate.com/src/go-pkcs12` | v0.7.2 | BSD-3-Clause | `go.mod` |

This table is written by `make docs` from the repository.
<!-- /facts -->

# Citations

- `profile`: [The Apple profile and the PKCS#12 file](https://github.com/dateo/testudo/blob/main/internal/wifiprofile/apple.go)
- `tests`: [The tests that open the file again](https://github.com/dateo/testudo/blob/main/internal/wifiprofile/apple_tls_test.go)
- `adr`: [ADR 0037: Wi-Fi access point, W14](https://github.com/dateo/testudo/blob/main/docs/decisions/0037-wifi-access-point.md)

[^profile]: The Apple profile and the PKCS#12 file
[^tests]: The tests that open the file again
[^adr]: ADR 0037: Wi-Fi access point, W14
