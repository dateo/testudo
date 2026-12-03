---
type: Technology
title: "Linux-PAM"
description: "Host authentication: console users of type host log in with their system account through PAM."
tech: deb:libpam0g, deb:libpam-modules
status: draft
tags: [authentication, pam]
sources:
  - id: pamauth
    resource: "https://github.com/dateo/testudo/blob/main/internal/pamauth/"
    title: "Host authentication through PAM (cgo build)"
  - id: pamd
    resource: "https://github.com/dateo/testudo/blob/main/packaging/pam.d/testudo"
    title: "The PAM service file Testudo installs"
timestamp: "2026-11-27T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T00:00:00Z }
---

# Linux-PAM

Linux-PAM (Pluggable Authentication Modules) is how Linux programs authenticate users against the host's accounts, LDAP, Kerberos or anything else a module supports.

## Why Testudo uses it

A host account in the group `testudo-admin` is the break-glass access to the console. Users of type `host` authenticate the way the host's administrators already configured.

## How Testudo uses it

Host authentication is an opt-in cgo build (`internal/pamauth`) and uses the PAM service `testudo` the package installs.[^pamauth][^pamd] Testudo never reads `/etc/shadow` itself. See [identity and permissions](../../architecture/identity-and-permissions.md).

## Debugging

- `journalctl -t testudo` and the host's auth log (`/var/log/auth.log` or `journalctl _COMM=testudo`) show PAM's own messages.
- `pamtester testudo <user> authenticate` checks the service outside Testudo.

## Upstream

- [Linux-PAM](https://github.com/linux-pam/linux-pam)

## Facts

<!-- facts -->
| Dependency | Version | Licence | Declared in |
| --- | --- | --- | --- |
| `libpam0g` | the distribution's | the package's (Debian copyright file) | `packaging/debian/control.in (Depends)` |
| `libpam-modules` | the distribution's | the package's (Debian copyright file) | `packaging/debian/control.in (Depends)` |

This table is written by `make docs` from the repository.
<!-- /facts -->

# Citations

- `pamauth`: [Host authentication through PAM (cgo build)](https://github.com/dateo/testudo/blob/main/internal/pamauth/)
- `pamd`: [The PAM service file Testudo installs](https://github.com/dateo/testudo/blob/main/packaging/pam.d/testudo)

[^pamauth]: Host authentication through PAM (cgo build)
[^pamd]: The PAM service file Testudo installs
