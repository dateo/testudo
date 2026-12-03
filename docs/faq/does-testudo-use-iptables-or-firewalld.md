---
type: FAQ
title: "Does Testudo use iptables or firewalld?"
question: "Does Testudo use iptables or firewalld?"
description: "It uses nftables; iptables is shown read-only, firewalld is not supported yet."
status: draft
tags: [faq]
sources:
  - id: ipt
    resource: "https://github.com/dateo/testudo/blob/main/internal/netops/firewall_iptables.go"
    title: "The read-only iptables view"
timestamp: "2026-11-27T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T00:00:00Z }
---

# Does Testudo use iptables or firewalld?

**Short answer:** It uses nftables; iptables is shown read-only, firewalld is not supported yet.

Testudo renders its policy into one nftables table. Rules other software loads through iptables are listed read-only, because they still see packets.[^ipt] firewalld is on the roadmap, not supported.

**Read more:** [nftables](../technologies/daemons/nftables.md), [iptables](../technologies/daemons/iptables.md).

# Citations

- `ipt`: [The read-only iptables view](https://github.com/dateo/testudo/blob/main/internal/netops/firewall_iptables.go)

[^ipt]: The read-only iptables view
