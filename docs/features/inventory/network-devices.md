---
type: Feature
title: "Network devices"
description: "Network devices: switches, routers and access points read over SNMP and LLDP, their ports, VLANs, MAC tables and checks against Testudo."
status: draft
tags: [console, inventory]
resource: "testudo:console/live/netdev-overview"
sources:
  - id: nav
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/assets/index.html"
    title: "The console's navigation"
  - id: page
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/assets/netdev-pages.js"
    title: "The page"
timestamp: "2026-12-05T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-12-05T00:00:00Z }
---

# Network devices

Network devices: switches, routers and access points read over SNMP and LLDP, their ports, VLANs, MAC tables and checks against Testudo.[^page]

# Why

Where the network devices and the firewall disagree (a VLAN missing on a trunk, a host on the wrong VLAN) should be found, not guessed.

# How to use it

1. Add an SNMP profile and a discovery range; adopt the devices found.
2. A device's page shows its front panel, ports, neighbours and checks with fixes.

# Where

| | |
| --- | --- |
| Navigation | Inventory › Network devices (`#/live/netdev-overview`) |
| Tabs | Overview, All devices, Physical topology, SNMP profiles, Discovery, Device classes, Adopted, Intended findings, Firmware, Controllers |
| Kinds of the model | [snmp_profile](../../model/snmp_profile.md), [infra_discovery](../../model/infra_discovery.md), [device_class](../../model/device_class.md), [network_device](../../model/network_device.md), [check_exception](../../model/check_exception.md), [firmware_baseline](../../model/firmware_baseline.md), [wireless_controller](../../model/wireless_controller.md) |
| Permissions | [`discovery.check_exception`](../../permissions/discovery.check_exception.md), [`discovery.device_class`](../../permissions/discovery.device_class.md), [`discovery.firmware_baseline`](../../permissions/discovery.firmware_baseline.md), [`discovery.infra_discovery`](../../permissions/discovery.infra_discovery.md), [`discovery.network_device`](../../permissions/discovery.network_device.md), [`discovery.snmp_profile`](../../permissions/discovery.snmp_profile.md), [`discovery.wireless_controller`](../../permissions/discovery.wireless_controller.md) |

# Limits and details

Testudo never changes a network device; it offers the command to copy.

# Citations

- `nav`: [The console's navigation](https://github.com/dateo/testudo/blob/main/internal/web/assets/index.html)
- `page`: [The page](https://github.com/dateo/testudo/blob/main/internal/web/assets/netdev-pages.js)

[^page]: The page
