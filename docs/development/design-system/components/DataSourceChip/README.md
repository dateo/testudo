---
type: Design Rule
title: "DataSourceChip"
description: "Where a reading came from and how old it is, on every device, section and value: \"SNMPv3 · 1 min ago\", \"SNMPv2c · community\" (warning: clear text), \"LLDP only\", \"ARP only\", \"Controller API\", \"Stale · read 3 h ago\" (danger)."
status: stable
tags: [development, design-system, design-rule]
timestamp: "2026-11-24T13:25:16Z"
generated: { by: docs-agent/1, at: 2026-11-24T13:25:16Z }
---

# DataSourceChip

Where a reading came from and how old it is, on every device, section and value: "SNMPv3 · 1 min ago", "SNMPv2c · community" (`warning`: clear text), "LLDP only", "ARP only", "Controller API", "Stale · read 3 h ago" (`danger`).

- A section is **stale** once it is older than three of its intervals; its values stay visible but the chip says so, never silently old values.
- The icon says the method (key, network, hash, plug, clock); the text says the rest.
