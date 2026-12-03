---
type: Technology
title: "OUI vendor lookup"
description: "The manufacturer of a device from its MAC address prefix."
tech: go:github.com/endobit/oui
status: draft
tags: [discovery, inventory]
sources:
  - id: vendor
    resource: "https://github.com/dateo/testudo/blob/main/internal/discovery/vendor.go"
    title: "Vendors"
timestamp: "2026-11-27T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T00:00:00Z }
---

# OUI vendor lookup

The first three bytes of a MAC address (the OUI) are registered by the IEEE to a manufacturer. endobit/oui is the registry compiled into Go.

## Why Testudo uses it

"Ubiquiti" or "HP" next to an unknown address is often the first hint of what a device is.

## How Testudo uses it

Discovery normalises the MAC address and looks up its prefix, with a cache; locally administered addresses (randomised MACs) have no vendor.[^vendor]

## Debugging

- A wrong vendor: the registry is as current as the module's version in the facts below.

## Upstream

- [endobit/oui](https://github.com/endobit/oui)
- [IEEE registration authority](https://standards.ieee.org/products-programs/regauth/)

## Facts

<!-- facts -->
| Dependency | Version | Licence | Declared in |
| --- | --- | --- | --- |
| `github.com/endobit/oui` | v0.7.0 | Apache-2.0 | `go.mod` |

This table is written by `make docs` from the repository.
<!-- /facts -->

# Citations

- `vendor`: [Vendors](https://github.com/dateo/testudo/blob/main/internal/discovery/vendor.go)

[^vendor]: Vendors
