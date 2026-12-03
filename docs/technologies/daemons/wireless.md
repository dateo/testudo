---
type: Technology
title: "Wi-Fi: iw and mdlayher/wifi"
description: "Wireless interfaces: station and survey data over nl80211, with iw for what the library does not cover."
tech: run:iw, go:github.com/mdlayher/wifi
status: draft
tags: [wireless, wifi]
sources:
  - id: wifi
    resource: "https://github.com/dateo/testudo/blob/main/internal/collectors/wifi.go"
    title: "The Wi-Fi collector"
timestamp: "2026-11-27T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T00:00:00Z }
---

# Wi-Fi: iw and mdlayher/wifi

nl80211 is the netlink family of Linux wireless drivers. mdlayher/wifi reads it from Go; `iw` is its command-line client.

## Why Testudo uses it

A node with a wireless interface should show its stations, signal and channel like any other interface data.

## How Testudo uses it

The Wi-Fi collector reads interfaces and stations with mdlayher/wifi and falls back to `iw dev <iface> ...` for the data the library does not decode.[^wifi]

## Debugging

- `iw dev`, `iw dev <iface> station dump` and `iw dev <iface> survey dump` show the same data by hand.

## Upstream

- [iw](https://wireless.docs.kernel.org/en/latest/en/users/documentation/iw.html)
- [mdlayher/wifi](https://github.com/mdlayher/wifi)

## Facts

<!-- facts -->
| Dependency | Version | Licence | Declared in |
| --- | --- | --- | --- |
| `iw` | the host's | the distribution package's | `internal/collectors/wifi.go` |
| `github.com/mdlayher/wifi` | v0.7.2 | MIT | `go.mod` |

This table is written by `make docs` from the repository.
<!-- /facts -->

# Citations

- `wifi`: [The Wi-Fi collector](https://github.com/dateo/testudo/blob/main/internal/collectors/wifi.go)

[^wifi]: The Wi-Fi collector
