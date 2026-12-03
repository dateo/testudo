---
type: Design Rule
title: "VlanChip and VLAN cell"
description: "VlanChip: a VLAN by number and name, with its colour square: \"■ 20 Clients\"."
status: stable
tags: [development, design-system, design-rule]
timestamp: "2026-11-24T13:25:16Z"
generated: { by: docs-agent/1, at: 2026-11-24T13:25:16Z }
---

# VlanChip and VLAN cell

**VlanChip**: a VLAN by number and name, with its colour square: "■ 20 Clients". One colour per VLAN everywhere: `chart-((id mod 8)+1)`; the number is always printed beside the colour, so two VLANs that share a colour stay apart. A zone keeps its own colour; a VLAN chip never takes a zone's.

**VLAN cell** of the VLAN × port matrix: `U` untagged (access; filled in the VLAN's colour), `T` tagged (trunk; outlined), `!` missing (dashed `danger` outline: Testudo needs the VLAN on this port and the device does not carry it), empty when the port does not carry it. A cell is a button that opens the port.
