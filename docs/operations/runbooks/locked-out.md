---
type: Runbook
title: "Locked out by a change"
description: "A change cut you off from the console: wait for the rollback, or revert a confirmed change over SSH."
status: draft
tags: [runbook, commit-confirm]
sources:
  - id: web
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/config.go"
    title: "Apply, confirm and rollback"
timestamp: "2026-12-04T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-12-04T00:00:00Z }
---

# Locked out by a change

## Symptom

The console or SSH stops answering right after a change.

## Steps

1. **An unconfirmed change: wait 60 seconds.** Every change rolls back by
   itself unless it is confirmed within 60 seconds.[^web]
2. **A confirmed change that locks you out:** SSH and the console port
   stay open under any policy, as do loopback, ICMP and established
   connections; where the policy names management zones (an appliance:
   the LAN), from those zones only. Log in over SSH or on the console port and revert the
   record in System › [Changes](../../features/system/changes.md) (History).
3. **No console login works:** see [Identity provider down](identity-provider-down.md).
   On an appliance, a break-glass account (a host user in `testudo-admin`,
   made on the box's screen with key h of `testudo console`) signs in to
   the console and over SSH from the LAN; the screen's key p gives the
   administrator `testudo` a new password. Break-glass never needs a
   second factor.
4. **Only a QR code after signing in:** a role or the Sign-in settings
   require a second factor and the user has none yet. Until the first
   code from the app confirms it, the console shows only that page and
   the API answers 403.[^web] An administrator can reset a user's second
   factor in System › [Users & authentication](../../features/system/users-and-authentication.md).

## Why

Default-deny and every other model change are commit-confirm. See the
[firewall](../../architecture/firewall.md).

# Citations

- `web`: [Apply, confirm and rollback](https://github.com/dateo/testudo/blob/main/internal/web/config.go)

[^web]: Apply, confirm and rollback
