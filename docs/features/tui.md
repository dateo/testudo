---
type: Feature
title: "The terminal UI"
description: "testudo live: the engine in a terminal, with tabs for the dashboard, flows, devices, interfaces, Wi-Fi, routes, firewall, NAT, WireGuard, captures (TCPDump), talkers, probes, alerts, history, settings and health."
status: draft
tags: [tui, terminal]
sources:
  - id: chrome
    resource: "https://github.com/dateo/testudo/blob/main/internal/tui/chrome.go"
    title: "The TUI's chrome and commands"
timestamp: "2026-12-05T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-12-05T00:00:00Z }
---

# The terminal UI

`testudo live` (also plain `testudo`) runs the engine with a terminal UI
instead of the console. It is the same engine with different views.[^chrome]

# How to use it

| Key | What it does |
| --- | --- |
| `:` | the command bar: `:flows`, `:devices`, `:fw`, `:wg`, `:alerts`, `:q` |
| `/` | filter the rows of the tab |
| `?` | every key of the tab |

# The tabs

Dashboard, Flows, Devices, Interfaces, WiFi, Routes, Firewall, NAT,
WireGuard, TCPDump, Talkers, Probes, Alerts, History (sessions and
replay), Settings and Health. The TUI keeps the name TCPDump for packet
captures; the console calls them **System › Diagnostics › Captures**. Each has short aliases on the command bar,
for example `:if`, `:fw`, `:wg`, `:pcap` and `:top`.

# Limits and details

- **Fewer views than the console.** The TUI shows the running system and
  the engine's views. Most configuration happens in the console or
  through the API.
- **Privileges.** Capture needs CAP_NET_RAW. Privileged operations go
  through the helper, as in the console.

See the [CLI commands](../cli/index.md) and [the console](console.md).

# Citations

- `chrome`: [The TUI's chrome and commands](https://github.com/dateo/testudo/blob/main/internal/tui/chrome.go)

[^chrome]: The TUI's chrome and commands
