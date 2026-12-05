---
type: Component
title: "internal/wifistage"
description: "Package wifistage runs the node's Wi-Fi access points (docs/decisions/0037-wifi-access-point.md): it renders one hostapd configuration per enabled radio from the model's wifi_radio and wifi_network objects, checks it in Go (hostapd has no dry run of its own), and keeps hostapd running per radio through the privileged side."
tags: [components, go, internal]
status: stable
timestamp: "2026-12-05T17:13:37Z"
resource: "testudo:go/internal/wifistage"
sources:
  - id: package
    resource: "https://github.com/dateo/testudo/blob/main/internal/wifistage/"
generated: { by: process:docgen, at: 2026-12-05T17:13:37Z }
---

# internal/wifistage

## Responsibility

Package wifistage runs the node's Wi-Fi access points (docs/decisions/0037-wifi-access-point.md): it renders one hostapd configuration per enabled radio from the model's wifi_radio and wifi_network objects, checks it in Go (hostapd has no dry run of its own), and keeps hostapd running per radio through the privileged side.[^package]

| | |
| --- | --- |
| Package | `github.com/dateo/testudo/internal/wifistage` |
| Files | 3 |

## Uses

- [internal/confstore](confstore.md)
- [internal/model](model.md)
- [internal/netops](netops.md)

## Used by

- [internal/engine](engine.md)

# Citations

- `package`: [internal/wifistage/](https://github.com/dateo/testudo/blob/main/internal/wifistage/)

[^package]: The package in the repository
