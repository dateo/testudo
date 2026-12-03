---
type: FAQ
title: "My name points at the old address"
question: "My dynamic DNS name still points at the old address. Why?"
description: "The entry's sheet says why: stopped by the provider, failing with back-off, no address on the interface, the HA partner updates, or the DNS answer is still cached."
status: draft
tags: [faq, dynamic-dns]
sources:
  - id: runner
    resource: "https://github.com/dateo/testudo/blob/main/internal/ddns/runner.go"
    title: "The update loop's decisions"
  - id: engine
    resource: "https://github.com/dateo/testudo/blob/main/internal/engine/dynamicdns.go"
    title: "The loop on the node"
timestamp: "2026-11-28T12:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-28T12:00:00Z }
---

# My name points at the old address

**Short answer:** open the entry under Network › DNS › Dynamic DNS; its
sheet says which of these it is.

| The sheet says | Why | What to do |
| --- | --- | --- |
| **stopped: badauth** (or `nohost`, `abuse`, HTTP 401/403) | The provider refused the account or the name; Testudo sends nothing more until the entry or its credential changes[^runner] | Fix the credential's value (or the name) and save: one update goes out at once |
| **2 failed · … · next try 12:05** | The provider or the network failed; the tries back off (1, 2, 5, 10, 30 min) | Wait, or **Update now** |
| **no address: …** | The interface has no address (the PPPoE link is down) or the lookup failed | Check the interface under Network › Interfaces |
| **the HA partner holds the address** | On an HA pair only the active node updates[^engine] | Look at the partner's sheet |
| The published address is the new one | DNS caches still hold the old answer for the record's TTL | Wait the TTL out; set a shorter `ttl` where the provider takes one |
| A private or `100.64.x.x` address | The line is behind a router or the carrier's NAT | Take the address from a lookup (router), or ask for a public address (CGNAT) |

While the published address differs from the current one for more than
15 minutes, Alerts shows an ERROR and System › Health the subsystem
`dynamic-dns` as degraded.

**Read more:** [Dynamic DNS](../features/network/dynamic-dns.md).

# Citations

- `runner`: [The update loop's decisions](https://github.com/dateo/testudo/blob/main/internal/ddns/runner.go)
- `engine`: [The loop on the node](https://github.com/dateo/testudo/blob/main/internal/engine/dynamicdns.go)

[^runner]: The update loop's decisions
[^engine]: The loop on the node
