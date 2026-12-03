---
type: How-to
title: "Upgrade from a build before the model"
description: "What the first start of a model-based build does with the files of an older installation, and what to check before upgrading."
status: draft
tags: [upgrade, migration]
sources:
  - id: fwmig
    resource: "https://github.com/dateo/testudo/blob/main/internal/firewall/"
    title: "The one-time migration of firewall.json"
  - id: confcore
    resource: "https://github.com/dateo/testudo/blob/main/internal/engine/confcore.go"
    title: "The engine's configuration core"
timestamp: "2026-11-27T12:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T12:00:00Z }
---

# Upgrade from a build before the model

The first start of a build with the configuration model moves the older
files into the model, once, and keeps each original next to it:[^confcore]

| File | Becomes | Kept as |
| --- | --- | --- |
| `users.json` | local users; their hashes and second factors in the secret store | `users.json.migrated` |
| `firewall.json` | firewall policy, zones, filter and NAT rules, with the old WireGuard provisioner's rules | `firewall.json.migrated` |
| access resources, policies, peer bindings and active grants in the database | `access_resource`, `access_policy` and `access_grant` objects; the user on each `wg_peer` | the database rows |
| open access requests in the database | entries of the replicated store | the database rows |
| thresholds and integrations of `settings.json` | a `node_settings` object | `settings.json`, which keeps the node's write switch |

What could not be carried over is in the log and in the audit row
`firewall_migration`.[^fwmig]

## Before you upgrade

- **Interfaces with addresses are now applied.** Interfaces of the model
  that carry addresses configure their devices: check that they match
  what the device should have.
- **The old hand-written forms are gone.** Rules, routes, interfaces,
  WireGuard peers, users and settings are changed in the model now.

## Older forms within the model

Older forms move to the current ones by themselves: interfaces named by
their device become references to interface objects; aliases of
addresses and ports become hosts and services; intel aliases that named
their source by name name it by ID; secrets kept inline (a directory's
bind password, a source's key) become credentials. After the keys, an
enabled MaxMind integration of the node settings becomes one `mmdb`
intelligence source per edition, with its licence key as a credential,
and the setting is switched off; one without an account ID or key is
only switched off, with a log line. The node settings' MaxMind fields are
read-only from then on. A single
node does that when it starts; in a cluster the leader does it, through
the cluster's log, also after an import of an older snapshot.

# Citations

- `fwmig`: [The one-time migration of firewall.json](https://github.com/dateo/testudo/blob/main/internal/firewall/)
- `confcore`: [The engine's configuration core](https://github.com/dateo/testudo/blob/main/internal/engine/confcore.go)

[^confcore]: The engine's configuration core
[^fwmig]: The one-time migration of firewall.json
