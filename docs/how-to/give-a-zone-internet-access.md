---
type: How-to
title: "Give a zone internet access"
description: "Let a zone such as the guest network reach the internet through the uplink: source NAT and the rules, for all traffic or only the web and DNS."
status: draft
tags: [nat, egress]
sources:
  - id: wizards
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/assets/wizards.js"
    title: "The wizards"
timestamp: "2026-11-27T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T00:00:00Z }
---

# Give a zone internet access

## With the wizard

Start **Internet access for a zone** from Policy › [NAT & port forwarding](../features/policy/nat.md).[^wizards]

1. **Who:** the zone that goes out and the zone of the uplink.
2. **What:** everything, or only the web and DNS (TCP 80 and 443, UDP
   53); and whether to translate the addresses behind the uplink's
   address (source NAT), or not because they are public.
3. **Review**, create and apply.

## What it makes

- a NAT rule of type `masquerade` on the uplink's zone (unless the
  addresses are public);
- one filter rule for everything, or one for TCP 80 and 443 and one for
  UDP 53, from the zone to the uplink's zone.

A zone's own default action is unchanged: whatever no rule accepts is
dropped (zones the wizards make drop by default).

# Citations

- `wizards`: [The wizards](https://github.com/dateo/testudo/blob/main/internal/web/assets/wizards.js)

[^wizards]: The wizards
