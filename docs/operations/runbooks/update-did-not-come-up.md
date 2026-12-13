---
type: Runbook
title: "An update did not come up"
description: "update.rolled_back or update.failed: the appliance went back to the old version by itself, or an install stopped; what Testudo did, what was restored, and how to find out why."
status: draft
tags: [runbook, upgrade]
sources:
  - id: adr
    resource: "https://github.com/dateo/testudo/blob/main/docs/decisions/0047-appliance-updates.md"
    title: "ADR 0047: appliance updates"
  - id: ready
    resource: "https://github.com/dateo/testudo/blob/main/packaging/appliance/mkosi.extra/usr/lib/systemd/system/testudo-ready.service"
    title: "The readiness gate"
timestamp: "2026-12-12T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-12-12T00:00:00Z }
---

# An update did not come up

## Symptom

- An ERROR alert `update.rolled_back`: "<new> did not come up; the box went
  back to <old>".
- Or `update.failed` with the step that failed (fetch, signature, backup,
  room, install).
- System › Updates shows the last update with its state.

## What Testudo does

On the appliance the new version has three tries. A try counts as good
only once Testudo is ready (`testudo-ready.service`, part of
`boot-complete.target`); otherwise the box reboots. After the third try
systemd-boot boots the old version.[^ready] If the new version had
changed the configuration in a way the old one cannot read, the old one
restores the backup taken before the update and says so in the
alert.[^adr] Changes made on the new version are then lost.

## Steps

1. Read why the new version was not ready. Its journal is still on the
   box: `journalctl --list-boots`, then `journalctl -b -1 -u testudo -u
   testudo-ready`. "testudo.service failed" means the service gave up;
   "restarted 5 times" means it kept crashing; "not ready within 600s"
   means the configuration was not applied in time.
2. Check what runs now: `testudo update status`. The failed version's
   boot entry is marked bad (`bootctl list`); the next update writes over
   its slot.
3. If the configuration was restored, compare it with what you expect
   and make the changes made on the new version again.
4. For `update.failed`: fix the cause the alert names (the source, a
   release not signed by a trusted key, no room under
   `/var/lib/testudo`) and install again. Nothing was installed.
5. Report the version and the journal to whoever builds your releases.

# Citations

- `adr`: [ADR 0047: appliance updates](https://github.com/dateo/testudo/blob/main/docs/decisions/0047-appliance-updates.md)
- `ready`: [The readiness gate](https://github.com/dateo/testudo/blob/main/packaging/appliance/mkosi.extra/usr/lib/systemd/system/testudo-ready.service)

[^adr]: ADR 0047: appliance updates
[^ready]: The readiness gate
