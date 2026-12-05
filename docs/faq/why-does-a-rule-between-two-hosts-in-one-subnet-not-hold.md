---
type: FAQ
title: "Why does a rule between two hosts in one subnet not hold?"
question: "Why does a rule between two hosts in one subnet not hold?"
description: "Their traffic never reaches the firewall unless they are on a bridge of the firewall marked Filter between ports; otherwise give them separate VLANs or Wi-Fi client isolation."
status: draft
tags: [faq]
sources:
  - id: adr
    resource: "https://github.com/dateo/testudo/blob/main/docs/decisions/0041-access-from-zones-and-many-targets.md"
    title: "ADR: access from zones, many targets, filtered bridges"
timestamp: "2026-12-06T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-12-06T00:00:00Z }
---

# Why does a rule between two hosts in one subnet not hold?

**Short answer:** Their traffic never reaches the firewall unless they are on a bridge of the firewall marked Filter between ports; otherwise give them separate VLANs or Wi-Fi client isolation.

Hosts in one subnet on one switch send their frames to each other directly. The firewall sees only traffic it routes or bridges itself.

- **On a bridge of the firewall:** mark it **Filter between ports**. The traffic between its ports then meets the rules, from the bridge's zone to the same zone.[^adr]
- **Behind another switch:** put the hosts in VLANs of their own, so traffic between them is routed through the firewall.
- **On Wi-Fi:** turn on the network's **Client isolation**.

**Read more:** [Firewall rules: hosts on one segment](../features/policy/firewall-rules.md#hosts-on-one-segment).

# Citations

- `adr`: [ADR: access from zones, many targets, filtered bridges](https://github.com/dateo/testudo/blob/main/docs/decisions/0041-access-from-zones-and-many-targets.md)

[^adr]: ADR: access from zones, many targets, filtered bridges
