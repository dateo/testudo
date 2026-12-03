---
type: Design Rule
title: "PathHop"
description: "One device on the path from where something is plugged in to the firewall: its kind icon, name and place (rack, site), then the ports it enters and leaves by and what the link carries (\"Te1/1/1 › eth2 · trunk 10, 20, 30 · 10 Gbit/s\")."
status: stable
tags: [development, design-system, design-rule]
timestamp: "2026-11-24T13:25:16Z"
generated: { by: docs-agent/1, at: 2026-11-24T13:25:16Z }
---

# PathHop

One device on the path from where something is plugged in to the firewall: its kind icon, name and place (rack, site), then the ports it enters and leaves by and what the link carries ("Te1/1/1 › eth2 · trunk 10, 20, 30 · 10 Gbit/s"). Hops stack with a vertical rule between them; the last one is Testudo with the interface and zone the VLAN arrives in.
