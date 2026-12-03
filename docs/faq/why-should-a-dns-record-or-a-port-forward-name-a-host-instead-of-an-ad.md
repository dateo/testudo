---
type: FAQ
title: "Why should a DNS record or a port forward name a host instead of an address?"
question: "Why should a DNS record or a port forward name a host instead of an address?"
description: "So it follows the host when the address changes."
status: draft
tags: [faq]
sources:
  - id: journeys
    resource: "https://github.com/dateo/testudo/blob/main/docs/development/testing/journeys.md"
    title: "Journeys"
timestamp: "2026-11-27T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T00:00:00Z }
---

# Why should a DNS record or a port forward name a host instead of an address?

**Short answer:** So it follows the host when the address changes.

A DNS record, a DHCP reservation and a port forward that name a host are rendered with the host's current address. A copy of the address would keep answering with an address the host no longer has.[^journeys]

**Read more:** [From discovery to policy](../tutorials/from-discovery-to-policy.md).

# Citations

- `journeys`: [Journeys](https://github.com/dateo/testudo/blob/main/docs/development/testing/journeys.md)

[^journeys]: Journeys
