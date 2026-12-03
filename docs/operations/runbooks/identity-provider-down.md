---
type: Runbook
title: "Identity provider down"
description: "The OIDC, SAML or directory sign-in fails: log in with a local user or a host account, or reset a password from the host."
status: draft
tags: [runbook, authentication]
sources:
  - id: usercmd
    resource: "https://github.com/dateo/testudo/blob/main/cmd/testudo/user_cmd.go"
    title: "testudo user"
timestamp: "2026-11-27T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T00:00:00Z }
---

# Identity provider down

## Symptom

Single sign-on or directory logins fail for everyone.

## Steps

1. Log in as a local user such as `testudo`, or with a host account in the
   group `testudo-admin` (host PAM).
2. No password at hand: as root on the host, `testudo user passwd testudo`
   resets it through the control socket; the new one is good on every
   member.[^usercmd]
3. Check the provider from the node: the issuer URL, the node's clock and
   the CA of LDAPS. See [OIDC](../../technologies/go/oidc.md), [SAML](../../technologies/go/saml.md),
   [LDAP](../../technologies/go/ldap.md).

# Citations

- `usercmd`: [testudo user](https://github.com/dateo/testudo/blob/main/cmd/testudo/user_cmd.go)

[^usercmd]: testudo user
