---
type: Design Rule
title: "PortTile"
description: "One port of a network device, as a tile on its FrontPanel (docs/design/network-devices, artboard NetDevice-Components)."
status: stable
tags: [development, design-system, design-rule]
timestamp: "2026-11-24T13:25:16Z"
generated: { by: docs-agent/1, at: 2026-11-24T13:25:16Z }
---

# PortTile

One port of a network device, as a tile on its FrontPanel (docs/design/network-devices, artboard NetDevice-Components).

- **Border and fill** say the state: up (`success` border, `success-soft` fill), no link (neutral), disabled (dashed border, no fill), errors (`danger` border, `danger-soft` fill). Colour is never alone: the state is also in the tile's accessible name and its tooltip ("Gi1/0/14, up, 1 Gbit/s, VLAN 20").
- **Stripe** at the bottom: the colour of the port's VLAN (VlanChip's colour); a trunk shows the stripe of its native VLAN and a small T.
- **Dot** top right: PoE is delivering power.
- **Ring** (2 px `brand`): the selected port.
- **Uplink / SFP**: wider tile, its label in `data` style (Te1, Te2). **LAG member**: the tag "LAG" top right.
- The number is the port's position as printed on the device, never its ifIndex.
- A real `<button>` with `aria-pressed` for the selected one; arrow keys move along the panel.
