---
type: Architecture Decision
title: "ADR: appliance updates; signed A/B images, a backup first, back by itself"
description: "The appliance updates as one signed image into its free root slot with systemd-sysupdate, boots it with three tries and blesses it only once Testudo is ready, so a version that does not come up boots the old slot again; a backup is taken first and restored when the old version finds a model it cannot read; boxes without slot B take the signed package the same way; an update_policy says when."
status: draft
tags: [upgrade, appliance, operations]
timestamp: "2026-12-12T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-12-12T00:00:00Z }
---

# ADR: appliance updates; signed A/B images, a backup first, back by itself

Status: **accepted 2026-12-12** (issue #180).

## Why

An appliance was updated by hand: a package with `apt install`, Debian
underneath with `apt upgrade`, and nothing to go back to but the old
package. Nothing checked who made the package, nothing took a backup
first, and a version that did not come up stayed down until someone
came. The image reserved a second root slot for this from the start.

## Decisions

1. **One version is the whole box.** A release is the appliance image
   (its root partition and its unified kernel image, UKI), the package,
   and `release.json`. Everything Testudo runs is in the image. Debian's
   security fixes come with a rebuilt image, not with `apt` on the box.

2. **Releases are signed with Ed25519, and Testudo checks them itself.**
   A release directory holds its files, `SHA256SUMS`, and
   `SHA256SUMS.sig`. A channel's `index.json` names its releases and is
   signed the same way (`index.json.sig`). The public keys are in the
   package (`/usr/share/testudo/update-keys/*.pub`). Checking is pure Go
   (`internal/update`): no `gpg` on the box, and nothing runs before the
   check passes. The private key never touches a box:
   `testudo update sign` runs where the release is built. Testudo never
   installs an older version than it runs, except by rolling back to the
   other slot.

3. **A/B with systemd-sysupdate.** Root A is labelled `testudo_<version>`
   and slot B starts as `_empty`; both are root partitions. A UKI names
   its own root (`root=PARTLABEL=testudo_<version>`), so each slot boots
   its own kernel with its own root. Testudo downloads and checks a
   release into `<storage>/updates/<version>/`. `systemd-sysupdate` then
   writes the root image into the other slot and the UKI into the ESP as
   `testudo-fw6d_<version>+3.efi`, from that local directory only. The
   running version is protected (`ProtectVersion=%A`). The root image is
   xz-compressed (`.root.raw.xz`): systemd 257's import unpacks xz and
   gzip into a partition, and writes a zstd file into it as it is. The
   running version is the booted image's `IMAGE_VERSION`, not the
   package's: each slot carries its own.

4. **Back by itself.** systemd-boot tries a new UKI three times.
   `boot-complete.target` requires `testudo-ready.service`: it waits up
   to ten minutes for `/readyz` on the control socket, which answers once
   the configuration is applied again, and fails at once when
   `testudo.service` has given up or has restarted five times (a crash
   loop, 2 s apart, never trips systemd's start limit). If Testudo never gets ready, the unit
   fails, the box reboots (`FailureAction=reboot`), and the boot is not
   blessed. After the third try systemd-boot boots the old slot. The new
   version counts the update as completed only once it is ready, the same
   signal that blesses the boot: a version that runs but never gets ready
   does not record a success the old version would then believe.

5. **The state partition is shared; the old version restores the
   backup.** Migrations stay one-way, and version N does not learn to
   read N+1's model. Before every update Testudo writes a backup to
   `<storage>/backups/`, named after the version it was taken on. If N
   starts and finds a model written by a newer version (its store
   refuses to open), it restores the newest backup taken on N before
   that update. It then starts with that model and raises
   `update.rolled_back`, which says when the backup was taken.
   Configuration changes made on N+1 are lost; the alert says so. Backups
   are encrypted with a passphrase that the node keeps in
   `<storage>/backups/passphrase` (0600). The last five are kept, and an
   update is refused when the backup and the release do not fit.

6. **What a slot carries over.** The image's `/etc` is the new
   version's. Before rebooting, Testudo copies these into the new slot:
   - root's password hash;
   - root's `authorized_keys`;
   - the SSH host keys;
   - `/etc/machine-id`;
   - the root-password-expired marker.

   Everything else of Testudo's lives on the state partition.

7. **Roll back** marks the running UKI as bad (`+0-<done>`). systemd-boot
   then sorts it last and boots the other slot, and step 5 restores the
   backup there. The next update writes into the slot that was rolled
   back from. Back means older: the version a roll back or a failed boot
   left stays in the other slot, marked bad, and going there again is an
   update, not a roll back.

8. **Boxes without slot B** (16 GB disks, installs that are not the
   appliance) take the signed package of the same release. The flow is
   the same: check it, back up, then
   `apt-get install ./testudo_<version>.deb` in a transient unit
   (`testudo-update.service`), which outlives Testudo's restart. Rolling
   back is documented: install the old package, then restore the backup.

9. **`update_policy`** (global, per site, per node; the narrowest
   applies; `system:write`) holds:
   - the channel (`stable`, `beta`, or a pinned version) and the source
     URL (`https://` or, for a local source, `file://`);
   - the check interval and the maintenance window (days, from–to, time
     zone);
   - `auto_install` (off by default) and `reboot` (`in_window` or
     `manual`).

   Without a policy a node checks nothing.

10. **One member at a time.** In a cluster the members take an update
    in one fixed order: the standby of an HA pair (its second node)
    before the preferred one, the leader last, the others by ID. A member
    installs by itself only when every member before it already runs the
    release, and every member is in the group with its configuration
    applied. A member that is updating still reports the old build until
    it is back, so the next one waits: never two at once, which a pair
    with `fence_on_cluster` needs, and one voter at a time across sites.
    The order needs no new replicated command; it reads the builds the
    members report to the leader (`internal/update.Turn`). Install now in
    the console is an administrator's decision and is not held back. The
    existing gate ("finish the upgrade first") still refuses model
    changes that need the new version.

11. **Every step is an audit entry**: `update.available`,
    `update.started`, `update.backup`, `update.installed`,
    `update.rebooting`, `update.completed`, `update.failed`,
    `update.rollback` (asked for) and `update.rolled_back` (back on the
    old version). `update.available` and `update.completed` are INFO
    alerts, a manual roll back a WARN, `update.failed` and a version that
    did not come up an ERROR.

## Consequences

- An appliance image built before this change has root A labelled
  `root-a` and slot B as `linux-generic`: it has no slots Testudo knows
  and takes its updates by package. Writing the image again with the
  installer stick gives it the A/B layout (its state partition stays).
- A release takes 1.5 GB or so of space during an update (root image
  compressed, then written to the slot). Backups and releases are pruned.

## Open

- Where releases are published (GitHub Releases or a mirror of our own),
  and who holds the signing key. Until decided, the default source is
  empty: a node checks nothing until its policy names one.
- Delta updates for slow lines.
