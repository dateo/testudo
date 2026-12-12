---
type: Technology
title: "systemd-sysupdate and udev (udevadm)"
description: "Write a checked release into the other root slot and its kernel into the ESP; udevadm waits for the slot's new name."
tech: run:udevadm
status: draft
tags: [updates, appliance]
sources:
  - id: netops
    resource: "https://github.com/dateo/testudo/blob/main/internal/netops/update.go"
    title: "The privileged side of updates"
  - id: adr
    resource: "https://github.com/dateo/testudo/blob/main/docs/decisions/0047-appliance-updates.md"
    title: "ADR: appliance updates"
timestamp: "2026-12-12T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-12-12T00:00:00Z }
---

# systemd-sysupdate and udev (udevadm)

systemd-sysupdate installs versioned files and partitions from transfer definitions. udev names block devices, among them `/dev/disk/by-partlabel/*`.

## Why Testudo uses it

The appliance has two root slots. A release goes into the slot that does not run, and its kernel (UKI) into the ESP with three boot tries; systemd-boot and boot counting take it from there.[^adr]

## How Testudo uses it

Testudo checks a release's signature and checksums first, into `<storage>/updates/<version>/`. A transient unit then runs `systemd-sysupdate --definitions=/usr/lib/testudo/sysupdate.d --transfer-source=<that directory> update <version>`, so sysupdate reads only the checked files.[^netops] It unpacks the xz-compressed root image into the slot and relabels the slot `testudo_<version>`.

udev renames the slot's link a moment later. Testudo runs `udevadm settle` and waits for `/dev/disk/by-partlabel/testudo_<version>`, then mounts the slot to carry over the box's identity (SSH host keys, machine ID, root's password and keys).

## Debugging

- `journalctl -u testudo-update-image` shows the last image install.
- `lsblk -o NAME,PARTLABEL` shows the slots; `ls /boot/EFI/Linux` the kernels and their tries (`+3-0`).
- `bootctl status` shows the current entry and whether boot counting is on.

## Upstream

- [systemd-sysupdate](https://www.freedesktop.org/software/systemd/man/latest/systemd-sysupdate.html)
- [udevadm](https://www.freedesktop.org/software/systemd/man/latest/udevadm.html)

## Facts

<!-- facts -->
| Dependency | Version | Licence | Declared in |
| --- | --- | --- | --- |
| `udevadm` | the host's | the distribution package's | `internal/netops/update.go` |

This table is written by `make docs` from the repository.
<!-- /facts -->

# Citations

- `netops`: [The privileged side of updates](https://github.com/dateo/testudo/blob/main/internal/netops/update.go)
- `adr`: [ADR: appliance updates](https://github.com/dateo/testudo/blob/main/docs/decisions/0047-appliance-updates.md)

[^netops]: The privileged side of updates
[^adr]: ADR: appliance updates
