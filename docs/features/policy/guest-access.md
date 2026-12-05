---
type: Feature
title: "Guest access"
description: "Guest access: a captive portal and voucher batches for visitors."
status: draft
tags: [console, policy]
resource: "testudo:console/live/guests"
sources:
  - id: nav
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/assets/index.html"
    title: "The console's navigation"
  - id: page
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/assets/config.js"
    title: "The page"
timestamp: "2026-12-05T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-12-05T00:00:00Z }
---

# Guest access

Guest access: a captive portal and voucher batches for visitors.[^page]

# Why

Visitors get the internet without the inside network, after accepting terms or with a voucher.

# How to use it

1. Create a captive portal on the guest zone.
2. Make a voucher batch and hand out its codes.

# Where

| | |
| --- | --- |
| Navigation | Policy › Guest access (`#/live/ov-guest`) |
| Tabs | Overview, Captive portals, Vouchers |
| Kinds of the model | [captive_portal](../../model/captive_portal.md), [voucher_batch](../../model/voucher_batch.md) |
| Permissions | [`access.captive_portal`](../../permissions/access.captive_portal.md), [`access.voucher_batch`](../../permissions/access.voucher_batch.md) |

# Limits and details

Signing out ends the device's session on both members of a pair.

# Citations

- `nav`: [The console's navigation](https://github.com/dateo/testudo/blob/main/internal/web/assets/index.html)
- `page`: [The page](https://github.com/dateo/testudo/blob/main/internal/web/assets/config.js)

[^page]: The page
