---
type: Architecture Decision
title: "ADR: remote gateways; guacd on the appliance, sessions in the console"
description: "Guacamole becomes a remote_gateway object, managed (Testudo's own guacd on loopback, sessions in the console through a WebSocket tunnel with the grant's SSH certificate, recorded under the grant) or external (a Guacamole of your own, as before); the node settings' Guacamole fields move into it without a compatibility layer."
status: draft
tags: [pam, access, ztna, remote-access]
timestamp: "2026-12-12T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-12-12T00:00:00Z }
---

# ADR: remote gateways; guacd on the appliance, sessions in the console

Status: **accepted 2026-12-12** (issues #178 and #179).

## Why

Brokered SSH and RDP sessions needed a Guacamole that someone else ran:
its address, an API user and its password lived in the node settings, and
Testudo copied a connection there for each grant. The appliance could not
open a session by itself. The target passwords sat in that Guacamole, and
the session, its recording and its end were outside the access log.

## Decisions

1. **A `remote_gateway` object, managed or external.** Its permissions are
   `access:read|write`. *Managed* runs guacd on every node it applies to.
   It listens on loopback only, has recording on or off with a retention
   (days, then a size cap), and an SSH typescript as an option. It also
   sets an idle timeout and caps per node and per user. *External* is a
   Guacamole of your own: its URL (https unless on loopback), an API user,
   the password as a credential and, as an option, the authority its
   certificate is checked against. The two modes' fields are exclusive.
   The narrowest enabled gateway that applies to a node is the node's
   gateway. A resource may name another one (`gateway`). `template` is the
   connection that an external Guacamole copies (formerly `broker_ref`).

2. **The node settings' Guacamole fields are gone.** Migration 8→9 turns
   each node settings object that named a Guacamole into an external
   gateway of the same scope. The gateway is enabled only when it has a
   user and a credential. A settings.json from before the model becomes a
   gateway and a credential the same way. Nothing reads the old fields
   any more. The TUI's Guacamole deep link and the connect template are
   gone too: a session belongs to a grant, not to a device row.

3. **Testudo builds guacd.** Debian has had no guacd since bullseye.
   `testudo-guacd` is guacamole-server 1.6.0, built from the signed
   release (the SHA-256 and the release key are pinned), with SSH
   (libssh2) and RDP (FreeRDP 3) only, under `/usr/lib/testudo/guacd`.
   Testudo starts and stops it from the model (`internal/guacstage`) as
   `testudo-guacd.service`, with a listen option that the privileged side
   takes only for loopback. The unit is off by preset, and
   testudo-box-check checks it.

4. **guacd's files live in `/var/lib/testudo-guacd`, not under
   `<storage>`.** guacd runs as `testudo-guacd` and cannot enter
   Testudo's root-only state directory; a configuration it cannot open
   stops it. The directory is root's, in guacd's group, mode 0750.
   Testudo writes `guacd.conf` there (an address and a log level, no
   secret), which guacd reads, and the unit's `guacd.env`, which only
   systemd reads. guacd can change neither, so it cannot pick its own
   listen address. The recordings directory under it is guacd's, in
   root's group, setgid, mode 2770, so Testudo reads and prunes it
   without capabilities. A recording is named `<grant>-<session>`, and a
   typescript `<grant>-<session>.typescript`. The gateway's retention
   prunes them every hour, by age and then the oldest over the cap.

5. **Sessions open in the console, through Testudo.** The browser
   (Apache's guacamole-common-js, vendored from the source release) opens
   `GET /api/pam/sessions/{grant}/tunnel`, a WebSocket with the
   subprotocol `guacamole`, same origin only. Testudo checks that the
   grant is the caller's, in force and under the caps. It then makes
   guacd's handshake itself, so the browser names no host and no
   parameter, and copies instructions both ways. Testudo answers the
   tunnel's pings itself. The session ends when the grant ends: at its
   end, by a revoke (also on another member, checked every 5 s) or by the
   registry. It also ends after the idle timeout. guacd is never
   reachable from a zone.

6. **SSH logs in with a certificate made for the session.** Each session
   gets a new Ed25519 key, certified by the SSH CA for the resource's
   login until the grant ends. The certificate has no source-address,
   because guacd connects from the node and not from the person's peers.
   The private key goes to guacd over loopback and is kept nowhere.
   **RDP** asks the person for the password through guacd's `required`
   instruction. Testudo stores none (it never vaults target passwords),
   and it accepts the target's certificate (`ignore-cert`): the grant is
   what lets the connection through.

7. **Limits and the log.** One session per grant, unless the access
   policy allows more (`sessions`). The gateway sets the caps per user
   and per node. Every open, close and refusal goes to the hash-chained
   access log (`session_open`, `session_close`, `session_refused`), with
   the person as actor and the target in the detail. Who may view access
   may play the recordings, and each view is audited.

## Consequences

- The appliance opens SSH and RDP sessions with no other server. Nobody
  needs a standing key or a vaulted password for SSH.
- A session to a resource reached by a virtual address goes to its real
  address. The virtual one is translated only for the peers' packets.
- An enabled managed gateway on a node without guacd is refused by the
  stage check, as with every other daemon.
- The Terraform provider (`dateo/terraform-provider-testudo`) is
  generated from this OpenAPI and its `kinds.yaml`: it loses the node
  settings' Guacamole fields when it next takes the OpenAPI, and gets
  `testudo_remote_gateway` once the kind is listed there.

## Not done

- VNC and telnet (not built into the package).
- Sharing a session with an approver, and joining a session as a viewer.
- Checking an RDP target's certificate against an authority.
