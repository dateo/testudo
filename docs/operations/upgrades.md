---
type: How-to
title: "Upgrade Testudo"
description: "Install signed releases from System › Updates or testudo update: a backup first, the appliance into its other slot and back by itself when the new version does not come up; other installs by package; one cluster member at a time."
status: draft
tags: [upgrade]
sources:
  - id: adr
    resource: "https://github.com/dateo/testudo/blob/main/docs/decisions/0047-appliance-updates.md"
    title: "ADR 0047: appliance updates"
  - id: update
    resource: "https://github.com/dateo/testudo/blob/main/internal/update/manager.go"
    title: "The update manager"
  - id: order
    resource: "https://github.com/dateo/testudo/blob/main/internal/update/order.go"
    title: "The order of cluster members"
  - id: web
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/web.go"
    title: "The readiness endpoint"
timestamp: "2026-12-12T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-12-12T00:00:00Z }
---

# Upgrade Testudo

A node installs **signed releases** of Testudo. Its **update policy** says
where they are and when it may take them. Every update takes a backup
first.[^adr]

## Before the first update: an update policy

Without an update policy a node checks nothing. Make one under
Settings › Update policies (or `POST /api/v1/update-policies`):

| Field | Means |
| ----- | ----- |
| `channel` | `stable`, `beta`, or a version to stay on such as `1.4.2` |
| `source` | `https://…` of the releases, or `file:///…` for a local source (a stick, a mirror) |
| `check_interval` | how often to look; empty is 24 hours |
| `window_days`, `window_from`, `window_to`, `window_tz` | the maintenance window; empty is always |
| `auto_install` | install by itself in the window (off by default) |
| `reboot` | `in_window` (default) or `manual`: when an installed image boots |

A policy applies globally, to a site or to one node; the narrowest one
wins. Changing it needs `system:write`.

A node trusts the release keys in `/usr/share/testudo/update-keys/*.pub`.
A release that is not signed by one of them, or a file whose checksum
does not match, is refused before anything is installed.

## Install an update

**System › Updates** (Settings › Updates) shows:

- the running version and the slots;
- the newest release of the channel, its notes and the key that signed it;
- the last update and the newest backup;
- **Install now**, **Install in the window**, **Reboot into …** and
  **Roll back to …**.

The same from the host:

```sh
testudo update status
testudo update check
testudo update apply                 # the newest; reboots into it at once
testudo update apply --window        # install now, boot in the window
testudo update apply --version 1.4.2
testudo update rollback
```

An update goes like this:[^update]

1. **Backup.** `<storage>/backups/before-<from>-<to>-<time>.tbk`,
   encrypted with the passphrase in `<storage>/backups/passphrase`. The
   last five are kept. The update is refused when the storage has no room
   for the backup and the release.
2. **Fetch and check.** The release goes to `<storage>/updates/<version>/`
   and is checked against its signed `SHA256SUMS`.
3. **Install.**
   - **The appliance with two slots** (a disk of 32 GB or more): the
     root image goes into the other slot and the kernel into the ESP with
     three tries. root's password and SSH keys, the SSH host keys and
     the machine ID go with it. Then it reboots, at once or in the
     window.
   - **Other installs** (one slot, a Debian host): the package is
     installed and Testudo restarts.
4. **Ready.** The new version counts as installed once `/readyz` answers
   (the configuration is applied again).[^web] On the appliance that
   also blesses the boot. A version that does not get ready within ten
   minutes, or whose service gives up, reboots; after three tries the box
   boots the old version again and raises `update.rolled_back`. See
   [An update did not come up](runbooks/update-did-not-come-up.md).

Every step is an audit entry (`update.started`, `update.backup`,
`update.installed`, `update.rebooting`, `update.completed`,
`update.failed`, `update.rollback`, `update.rolled_back`).

## Roll back

- **The appliance**: **Roll back to …** (or `testudo update rollback`)
  marks the running version bad and reboots into the other slot. If the
  newer version had changed the configuration in a way the older one
  cannot read, the older one restores the backup taken before the
  update; changes made since are lost. It goes only to an older version:
  after a roll back the newer one stays in the other slot, marked bad,
  and comes back only as an update.
- **A package install**: install the old package again, then restore the
  backup taken before the update:

  ```sh
  apt install --allow-downgrades ./testudo_<old>_amd64.deb
  systemctl stop testudo
  testudo backup restore --in /var/lib/testudo/backups/before-<old>-<new>-<time>.tbk \
    --passphrase-file /var/lib/testudo/backups/passphrase --force
  systemctl start testudo
  ```

## In a cluster

Members take an update one at a time, in a fixed order:[^order]

1. the standby of an HA pair before its preferred node;
2. the others by ID;
3. the leader last.

With `auto_install`, a member waits until every member before it runs
the release and every member is in the group and healthy; System ›
Updates says what it waits for. A pair that fences on the cluster's
majority (`fence_on_cluster`) is never down twice at once that way.
**Install now** is not held back: you are the one ordering.

A change that needs the new version is refused ("finish the upgrade
first") until every voter runs it.

## Publishing releases

Where releases are built:

```sh
testudo update keygen --out release                 # once; release.pub goes into the image
RELEASE=1 UPDATE_KEYS=keys/ sh scripts/build-appliance.sh
testudo update sign --key release.key dist/appliance/release/<v>/SHA256SUMS
testudo update index --key release.key --channel stable dist/appliance/release
```

Copy `dist/appliance/release` to the source: `stable/index.json` (and its
`.sig`) and one directory per release.

The first start of a new version migrates the model where needed and
logs each migration; [Upgrade from before the model](upgrade-from-before-the-model.md)
lists them.

# Citations

- `adr`: [ADR 0047: appliance updates](https://github.com/dateo/testudo/blob/main/docs/decisions/0047-appliance-updates.md)
- `update`: [The update manager](https://github.com/dateo/testudo/blob/main/internal/update/manager.go)
- `order`: [The order of cluster members](https://github.com/dateo/testudo/blob/main/internal/update/order.go)
- `web`: [The readiness endpoint](https://github.com/dateo/testudo/blob/main/internal/web/web.go)

[^adr]: ADR 0047: appliance updates
[^update]: The update manager
[^order]: The order of cluster members
[^web]: The readiness endpoint
