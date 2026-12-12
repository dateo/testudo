---
type: Technology
title: "Apache Guacamole"
description: "guacd opens the SSH and RDP sessions of access grants: Testudo's own build on the appliance (managed remote gateway, sessions in the console), or a Guacamole of your own (external)."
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
  - id: stage
    resource: "https://github.com/dateo/testudo/blob/main/internal/guacstage/stage.go"
    title: "The guacd stage"
  - id: proto
    resource: "https://github.com/dateo/testudo/blob/main/internal/guacproto/proto.go"
    title: "The Guacamole protocol"
  - id: build
    resource: "https://github.com/dateo/testudo/blob/main/scripts/guacd/build.sh"
    title: "The testudo-guacd build"
timestamp: "2026-12-12T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T00:00:00Z }
---

# Apache Guacamole

Apache Guacamole is a clientless remote desktop gateway. Its daemon,
`guacd`, speaks SSH, RDP and VNC to a target and draws the session in the
Guacamole protocol for a browser.

## Why Testudo uses it

A person with an access grant gets a session in the browser, and the
session belongs to the grant. Testudo logs it, can record it, and closes
it when the grant ends. For SSH the person needs no key of their own. For
RDP they type the password into the session, and Testudo keeps none
([ADR 0046](../../decisions/0046-managed-guacd.md)).

## How Testudo uses it

A **remote gateway** object says which guacd serves a node's grants:

- **Managed**: the package `testudo-guacd`, guacamole-server 1.6.0 that
  Testudo builds from the signed release with SSH and RDP only.[^build]
  It runs as `testudo-guacd.service` (user `testudo-guacd`) and listens
  on loopback only (`127.0.0.1:4822` unless set). Testudo starts, restarts
  and stops it from the model.[^stage] The console's tunnel makes guacd's
  handshake itself[^proto] and copies the session between guacd and the
  browser. Its configuration (`guacd.conf`, and the unit's `guacd.env`)
  is in `/var/lib/testudo-guacd`, which guacd reads but cannot change.
  Recordings go to `/var/lib/testudo-guacd/recordings`, named
  `<grant>-<session>`.
- **External**: a Guacamole of your own. Testudo copies a connection there
  for each grant through Guacamole's REST API, and deletes it when the
  grant ends.[^guac][^pam]

See [privileged access](../../architecture/privileged-access.md).

## Debugging

- `systemctl status testudo-guacd` and `journalctl -u testudo-guacd`:
  guacd's log names each connection, the parameters it was given (no
  secrets) and why a login failed.
- `testudo-box-check` has a **remote sessions** section: whether guacd is
  installed, whether it runs while a managed gateway is enabled, and
  whether it listens on loopback only.
- **Overview › Health** has *remote-gateway* while a managed gateway
  applies: degraded when guacd does not run or does not answer.
- An SSH session that closes at once: the target does not trust
  Testudo's SSH CA (`TrustedUserCAKeys`), or the resource's login does
  not exist there. The target's `sshd` log names the certificate's ID
  (`<grant> <user> <resource> gateway`).
- An external Guacamole: its own log, and **Test** on the gateway's API
  credential.

## Upstream

- [Apache Guacamole](https://guacamole.apache.org/)

## Facts

<!-- facts -->
<!-- /facts -->

# Citations

- `guac`: [The Guacamole integration](https://github.com/dateo/testudo/blob/main/internal/integrations/guacamole/)
- `pam`: [Privileged access](https://github.com/dateo/testudo/blob/main/internal/pam/pam.go)
- `stage`: [The guacd stage](https://github.com/dateo/testudo/blob/main/internal/guacstage/stage.go)
- `proto`: [The Guacamole protocol](https://github.com/dateo/testudo/blob/main/internal/guacproto/proto.go)
- `build`: [The testudo-guacd build](https://github.com/dateo/testudo/blob/main/scripts/guacd/build.sh)

[^guac]: The Guacamole integration
[^pam]: Privileged access
[^stage]: The guacd stage
[^proto]: The Guacamole protocol
[^build]: The testudo-guacd build
