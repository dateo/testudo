---
type: FAQ
title: "Does Testudo support IPv6?"
question: "Does Testudo support IPv6?"
description: "Yes: rules, NAT, routing, DHCPv6, router advertisements and prefix delegation."
status: draft
tags: [faq]
sources:
  - id: golden
    resource: "https://github.com/dateo/testudo/blob/main/internal/fwrender/testdata/site.nft"
    title: "A rendered ruleset"
timestamp: "2026-11-27T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T00:00:00Z }
---

# Does Testudo support IPv6?

**Short answer:** Yes: rules, NAT, routing, DHCPv6, router advertisements and prefix delegation.

The firewall table is `inet`, so rules cover IPv4 and IPv6 together; Testudo serves DHCPv6 and router advertisements, routes with OSPFv3 and BGP, and can ask the provider for a prefix to hand out /64s.[^golden]

**Read more:** [DHCP, router advertisements and SLAAC](../explanations/dhcp-and-slaac.md).

# Citations

- `golden`: [A rendered ruleset](https://github.com/dateo/testudo/blob/main/internal/fwrender/testdata/site.nft)

[^golden]: A rendered ruleset
