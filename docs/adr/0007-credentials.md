# ADR 0007: Credentials as a kind of the model

Status: accepted, 2026-11-22.

## Context

16 fields in 13 kinds keep a secret inline (`token`, `bind_password`,
`secret`, `psk`, `password`, …; [inventory](../intel-import-export.md#secrets-today)).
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
* `POST /credentials/{id}/test` tries intelligence and signature sources
  so far; the other users answer that they cannot be tested yet. Expiry
  shows in the Credentials list (two weeks ahead); an alert for it is
  still to come, as are `last_used` / `last_ok`, which the list's last
  test stands in for.
* The checks refuse an enabled object that needs a secret (LDAP, RADIUS,
  TACACS+ without TLS, RADIUS accounting, IPsec, SNMPv3 users) without a
  credential, and any enabled object whose credential has no value.
