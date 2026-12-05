---
type: Feature
title: "Devices"
description: "Devices: where to see every device on the network, with what each source said about it, scans, merges and suggestions."
status: draft
tags: [console, inventory]
resource: "testudo:console/live/devices"
sources:
  - id: nav
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/assets/index.html"
    title: "The console's navigation"
  - id: page
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/assets/devicesheet.js"
    title: "The page"
timestamp: "2026-12-05T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-12-05T00:00:00Z }
---

# Devices

Devices: every machine seen on the network with what each source said about it, scans, merges and suggestions.[^page]

# Why

An address should become a device you can name, locate and turn into a host.

# How to use it

1. Open Devices; a device's sheet lists every field with its source and all evidence.
2. Scan a network with nmap (profiles say how intrusive they are).
3. Merge devices that are one machine; separate them again any time.
4. Make a host with DNS and DHCP from a device.

# Where

| | |
| --- | --- |
| Navigation | Inventory › Devices (`#/live/devices-overview`) |
| Tabs | Overview, Devices, Scans, Schedules, Merges |
| Kinds of the model | [scan_schedule](../../model/scan_schedule.md), [device_merge](../../model/device_merge.md) |
| Permissions | [`discovery.device_merge`](../../permissions/discovery.device_merge.md), [`discovery.scan_schedule`](../../permissions/discovery.scan_schedule.md) |

# Limits and details

Who uses a device needs permission to see personal data.

# Citations

- `nav`: [The console's navigation](https://github.com/dateo/testudo/blob/main/internal/web/assets/index.html)
- `page`: [The page](https://github.com/dateo/testudo/blob/main/internal/web/assets/devicesheet.js)

[^page]: The page
