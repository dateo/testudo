---
type: Technology
title: "Go extended libraries (golang.org/x)"
description: "The Go team's libraries outside the standard library: system calls, network protocols and cryptography."
tech: go:golang.org/x/sys, go:golang.org/x/net, go:golang.org/x/crypto
status: draft
tags: [go]
sources:
  - id: privsep
    resource: "https://github.com/dateo/testudo/blob/main/internal/privsep/"
    title: "The privileged helper"
  - id: icmpecho
    resource: "https://github.com/dateo/testudo/blob/main/internal/icmpecho/"
    title: "ICMP probes"
  - id: sshca
    resource: "https://github.com/dateo/testudo/blob/main/internal/sshca/"
    title: "The SSH user CA"
timestamp: "2026-11-27T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T00:00:00Z }
---

# Go extended libraries (golang.org/x)

golang.org/x/sys wraps Linux system calls and constants; x/net has ICMP, IPv4/IPv6 socket options and more; x/crypto has SSH, Argon2, bcrypt and others.

## Why Testudo uses it

They are maintained by the Go team and cover what the standard library leaves out without cgo.

## How Testudo uses it

x/sys carries the system calls of the helper, the capture and netlink; x/net the ICMP and raw-socket probes; x/crypto the SSH user CA and password hashing.[^privsep][^icmpecho][^sshca]

## Debugging

- Security advisories for these modules appear in `govulncheck ./...`.

## Upstream

- [golang.org/x](https://pkg.go.dev/golang.org/x)

## Facts

<!-- facts -->
| Dependency | Version | Licence | Declared in |
| --- | --- | --- | --- |
| `golang.org/x/sys` | v0.47.0 | BSD-3-Clause | `go.mod` |
| `golang.org/x/net` | v0.57.0 | BSD-3-Clause | `go.mod` |
| `golang.org/x/crypto` | v0.55.0 | BSD-3-Clause | `go.mod` |

This table is written by `make docs` from the repository.
<!-- /facts -->

# Citations

- `privsep`: [The privileged helper](https://github.com/dateo/testudo/blob/main/internal/privsep/)
- `icmpecho`: [ICMP probes](https://github.com/dateo/testudo/blob/main/internal/icmpecho/)
- `sshca`: [The SSH user CA](https://github.com/dateo/testudo/blob/main/internal/sshca/)

[^privsep]: The privileged helper
[^icmpecho]: ICMP probes
[^sshca]: The SSH user CA
