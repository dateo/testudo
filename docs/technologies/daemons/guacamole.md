---
type: Technology
title: "Apache Guacamole"
description: "The broker of browser sessions to SSH and RDP targets for privileged access; Testudo talks to its API, Guacamole holds the target passwords."
tech: other:guacamole
status: draft
tags: [pam, remote-access]
sources:
  - id: guac
    resource: "https://github.com/dateo/testudo/blob/main/internal/integrations/guacamole/"
    title: "The Guacamole integration"
  - id: pam
    resource: "https://github.com/dateo/testudo/blob/main/internal/pam/pam.go"
    title: "Privileged access"
timestamp: "2026-11-27T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T00:00:00Z }
---

# Apache Guacamole

Apache Guacamole is a clientless remote desktop gateway: SSH, RDP and VNC in the browser through `guacd`.

## Why Testudo uses it

A brokered session records who connected where, and the person never learns the target's password. Testudo never vaults or rotates target passwords itself; a broker does.

## How Testudo uses it

The integration creates and opens connections through Guacamole's REST API when a grant allows a session.[^guac][^pam] Guacamole runs outside Testudo; it is no package dependency. See [privileged access](../../architecture/privileged-access.md).

## Debugging

- Guacamole's own log (`guacd` and the web application) shows connection failures to targets.
- A session that does not open: the grant, then whether Guacamole's host can reach the target.

## Upstream

- [Apache Guacamole](https://guacamole.apache.org/)

## Facts

<!-- facts -->
<!-- /facts -->

# Citations

- `guac`: [The Guacamole integration](https://github.com/dateo/testudo/blob/main/internal/integrations/guacamole/)
- `pam`: [Privileged access](https://github.com/dateo/testudo/blob/main/internal/pam/pam.go)

[^guac]: The Guacamole integration
[^pam]: Privileged access
