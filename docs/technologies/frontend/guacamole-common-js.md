---
type: Technology
title: "guacamole-common-js"
description: "Apache Guacamole's browser client: the remote screen, keyboard, mouse, clipboard and recording player of the console's session page."
tech: vendor:guacamole-common-js
status: draft
tags: [console, pam, remote-access]
sources:
  - id: vendor
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/assets/vendor/README.md"
    title: "The vendored front-end libraries"
  - id: page
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/assets/session.js"
    title: "The session page"
timestamp: "2026-12-12T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-12-12T00:00:00Z }
---

# guacamole-common-js

guacamole-common-js is Apache Guacamole's JavaScript client. It parses
the Guacamole protocol, draws the remote display, and sends keyboard,
mouse, clipboard and size changes back.

## Why Testudo uses it

The console opens the SSH and RDP sessions of access grants in the
browser through the managed remote gateway's guacd
([ADR 0046](../../decisions/0046-managed-guacd.md)). The client is the
one guacd is made for, and it also plays back recordings.

## How Testudo uses it

The session page (`/console/session`)[^page] loads it as a classic
script. Its WebSocket tunnel connects to
`/api/pam/sessions/{grant}/tunnel` with the subprotocol `guacamole`.
The file is the modules of Apache's signed `guacamole-client` source
release, concatenated unmodified by `scripts/vendor/guacamole-common-js.sh`
(SHA-256 pinned). It is embedded into the binary and served from
`/static/vendor/`.[^vendor] The npm package of the same name is a third
party's repackaging and is not used.

## Debugging

- The browser's console shows the tunnel's state changes. A session that
  ends shows its reason on the page (the Guacamole status code and
  message).
- The network panel shows the WebSocket and its frames.

## Upstream

- [Apache Guacamole](https://guacamole.apache.org/)

## Facts

<!-- facts -->
| Dependency | Version | Licence | Declared in |
| --- | --- | --- | --- |
| `guacamole-common-js` | 1.6.0 | Apache-2.0 | `internal/web/assets/vendor/README.md` |

This table is written by `make docs` from the repository.
<!-- /facts -->

# Citations

- `vendor`: [The vendored front-end libraries](https://github.com/dateo/testudo/blob/main/internal/web/assets/vendor/README.md)
- `page`: [The session page](https://github.com/dateo/testudo/blob/main/internal/web/assets/session.js)

[^vendor]: The vendored front-end libraries
[^page]: The session page
