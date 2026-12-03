---
type: Technology
title: "TACACS+"
description: "Console sign-in against TACACS+ servers, as network equipment does."
tech: go:github.com/nwaples/tacplus
status: draft
tags: [directory, tacacs]
sources:
  - id: tacacs
    resource: "https://github.com/dateo/testudo/blob/main/internal/dirauth/tacacs.go"
    title: "TACACS+ authentication"
timestamp: "2026-11-27T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T00:00:00Z }
---

# TACACS+

TACACS+ (RFC 8907) is the authentication, authorisation and accounting protocol of network devices. nwaples/tacplus is a Go client and server.

## Why Testudo uses it

Network teams often already authenticate their administrators against TACACS+.

## How Testudo uses it

Users authenticate with PAP; groups come from an authorisation request for the console's service, each argument named by the group attribute being one group. TACACS+ only obfuscates its packets, so it belongs on a management network unless it runs over TLS.[^tacacs]

## Debugging

- The TACACS+ server's accounting and authentication logs show what Testudo sent.
- A wrong shared key looks like garbage on the server side.

## Upstream

- [nwaples/tacplus](https://github.com/nwaples/tacplus)
- [RFC 8907](https://www.rfc-editor.org/rfc/rfc8907)

## Facts

<!-- facts -->
| Dependency | Version | Licence | Declared in |
| --- | --- | --- | --- |
| `github.com/nwaples/tacplus` | v0.0.3 | BSD-2-Clause | `go.mod` |

This table is written by `make docs` from the repository.
<!-- /facts -->

# Citations

- `tacacs`: [TACACS+ authentication](https://github.com/dateo/testudo/blob/main/internal/dirauth/tacacs.go)

[^tacacs]: TACACS+ authentication
