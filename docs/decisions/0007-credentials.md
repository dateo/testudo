---
type: Architecture Decision
title: "ADR 0007: Credentials as a kind of the model"
description: "16 fields in 13 kinds keep a secret inline (token, bindpassword, secret, psk, password, …; inventory)."
status: stable
tags: [decisions, architecture-decision]
timestamp: "2026-11-22T17:19:15Z"
generated: { by: docs-agent/1, at: 2026-11-22T17:19:15Z }
---

# ADR 0007: Credentials as a kind of the model

Status: accepted, 2026-11-22.

## Context

16 fields in 13 kinds keep a secret inline (`token`, `bind_password`,
`secret`, `psk`, `password`, …; [inventory](../features/policy/threat-intel-import-export.md#secrets-today)).
They are masked in API answers, audit and diffs, but stored in clear in
the configuration log, in raft replication of the model and in
`GET /export`; one of them (SNMPv3) leaks into plan output. Four
references (`key_ref`, `preshared_ref`, `client_secret_ref`) already put
values into the secret store (`internal/secrets`, 0600 files, replicated
sealed with AES-256-GCM). No secret can be tested, reused, rotated as an
act of its own, or given an expiry; log export, webhooks and ACME DNS
providers have no place for one.

## Options

**A. Keep inline fields, store their values in the secret store
transparently.** Each `secret:"true"` field is swapped for a store entry
on write. Fixes storage, not reuse, testing or expiry.

**B. A `credential` kind referenced by `Ref[Credential]`.** The object
holds the type and metadata; the values live in the store under
`cred-<id>`; integrations reference it.

**C. An external vault (HashiCorp Vault, OpenBao).** A server to run; out
of scope for an appliance; can be added later as a credential *type*
that fetches from a vault.

## Decision

B.

* `credential` (global, site or node scope): `name`, `type` one of
  `bearer`, `header` (header name), `query` (parameter name), `basic`
  (user name in the object, password in the store), `oauth2_client`
  (token URL, client id, scopes; secret in the store), `mtls`
  (`Ref[Certificate]`), `password` (for LDAP, RADIUS, TACACS+, SNMP,
  PPPoE, fence devices, SMTP), `psk`; `expires`, `notes`; read-only
  status `value_set`, `set_at`, `set_by`, `last_used`, `last_ok`,
  `last_error`.
* Values are written by `PUT /api/v1/credentials/{id}/value` (one or two
  fields by type) and never returned by any endpoint, export, backup in
  clear, log or audit record. Replacing is that same call; the audit
  log records who replaced and, once per hour per user object, who used
  it. Deleting the object deletes the store entry in the same commit.
* `POST /api/v1/credentials/{id}/test[?user=<kind>/<id>]` runs each
  user's own test (an intel source fetches HEAD or its first bytes,
  LDAP binds, RADIUS sends Access-Request for a test user, SMTP
  authenticates, Redfish GETs `/redfish/v1/Systems`) and records the
  result.
* A user that needs a credential cannot be enabled without one that is
  set and not expired; the checks (`confstore/checks.go`) say why.
* Expiry raises WARN 14 days and ERROR 1 day before, in Alerts and the
  attention strip.

## Migration

One model migration at startup, logged as a change by `system`:

1. For every inline secret field with a value: create a `credential`
   named `<kind>-<object name>`, put the value into the store, set the
   new `credential` ref, clear the old field.
2. The old fields stay in the Go structs, read-only and deprecated, for
   one release so that an old configuration file still loads; the API
   refuses writes to them with a message naming the credential field.
3. `key_ref`, `preshared_ref`, `client_secret_ref` keep their store
   entries; WireGuard keys stay where they are (the project's secrets
   rule for WireGuard); OIDC moves to a credential of type `oauth2_client`.
4. `node_settings` secrets (Sentry DSN, Guacamole, MaxMind) and their
   copy in `settings.json` move to credentials; `settings.json` keeps
   only the switch for kernel writes.

This changes the on-disk configuration format; the migration keeps old
files loadable, and it needs the owner's approval before it is built.

## Consequences

* The configuration log, raft and `GET /export` hold no secret values;
  backups carry them in the encrypted `secrets/` directory.
* A credential is shared on purpose (one MaxMind key for the geo and ASN
  sources) and shows every user in its References tab.
* Each integration gains a test, which is code per integration.

## As built

* `model.MovedSecrets` lists the 16 moved fields with the reference that
  replaces each (`credential`, or `auth_credential` / `priv_credential`,
  `session_credential`, `smtp_credential`, `sentry_credential`,
  `guacamole_credential`, `maxmind_credential`). The API refuses a value
  in an old field (a masked round trip of an unmoved object still works).
* `confstore.MoveSecrets` runs at every start and after `settings.json`
  moves into the model. It names each credential `<kind>-<object>`, turns
  a site or node override of a secret into a credential of its own that
  the override names, makes a source key of the form `id:key` a `basic`
  credential, and disables an enabled source whose URL takes `{token}`
  that it never had. `settings.json` stops keeping the three integration
  secrets once the model holds them.
* Renderers and integrations never read the secret store themselves:
  `State.WithSecrets` fills the old fields from the credentials for the
  stages (interfaces, IPsec, routing, HA, services), directory logins, the
  portal's mail, fencing, RADIUS accounting and the node settings. That
  state is never stored, replicated or shown; `Redact` still masks
  rendered files.
* A credential is created with its value (`value` in the create body, write
  only; also into a change set, whose discard removes it) or gets it from
  `PUT /credentials/{id}/value`. `value_set`, `set_at` and `set_by` are the
  server's. The value of a deleted credential is removed when the
  deletion is seen; a value written ahead of its credential is left alone.
* `POST /credentials/{id}/test` tries the credential for each object that
  uses it: a source fetches its first bytes; LDAP binds as the service
  account; a RADIUS or TACACS+ server is asked for a user nobody has, and
  a readable refusal proves the shared secret (an answer signed with
  another secret is thrown away); a fence device reports the power state;
  the portal logs in to its mail server; the node settings log in to
  Guacamole. A secret only a peer checks (BGP, IPsec, PPPoE, the SNMP
  agent's users, RADIUS accounting, the Sentry DSN and MaxMind key) is not
  tried, and the answer says where its failure shows instead.
* Expiry: `expires` is the last day a credential works. A credential in
  use raises a WARN alert from 14 days ahead and an ERROR from the day
  before, once a day, naming what uses it; the Credentials list shows the
  same.
* `last_used` is the node's, not the model's: each node notes when it last
  handed the value to something that uses it (a renderer, a source fetch,
  a directory login) and reports it in `GET /api/v1/runtime` under
  `credentials`; a test does not count. It is not committed, because it
  changes on every render. `last_ok` is the list's last test; the audit
  record of each use is still to come.
* The checks refuse an enabled object that needs a secret (LDAP, RADIUS,
  TACACS+ without TLS, RADIUS accounting, IPsec, SNMPv3 users) without a
  credential, and any enabled object whose credential has no value.
