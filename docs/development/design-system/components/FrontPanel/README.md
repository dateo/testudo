---
type: Design Rule
title: "FrontPanel"
description: "The device as printed on its front: PortTiles in their physical order."
status: stable
tags: [development, design-system, design-rule]
timestamp: "2026-11-24T13:25:16Z"
generated: { by: docs-agent/1, at: 2026-11-24T13:25:16Z }
---

# FrontPanel

The device as printed on its front: PortTiles in their physical order.

- **Layouts**: 8 ports in one row; 24 + 4 uplinks; 48 + 4 in two rows, odd numbers on top and even below, as printed on most switches. A stack shows one panel per member, labelled "1/", "2/".
- **Order** comes from where the device says the port is (ENTITY-MIB), else from the port name (Gi1/0/14: member 1, port 14), else the ifIndex; the panel says so in its caption when the order is only a guess.
- **Colour by**: a SegmentedControl in the panel's head switches what the tiles show: status (default), VLAN, PoE, speed, traffic (% of link speed). The legend below always matches.
- Uplinks (SFP and 10G+) stand apart on the right.
- Clicking a tile selects it and opens the port in the SideSheet; the selection is in the address.
