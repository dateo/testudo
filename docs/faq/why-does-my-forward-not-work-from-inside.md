---
type: FAQ
title: "Why does my forward not work from inside?"
question: "My port forward works from the internet but not from inside by its public name. Why?"
description: "Turn on NAT reflection on the forward: inside clients then reach it by the public address, including after the line's address changes."
status: draft
tags: [faq, nat, dynamic-dns]
sources:
  - id: render
    resource: "https://github.com/dateo/testudo/blob/main/internal/fwrender/render.go"
    title: "The NAT rendering"
  - id: netns
    resource: "https://github.com/dateo/testudo/blob/main/internal/fwstage/reflection_linux_test.go"
    title: "The real-kernel test of reflection on a changing address"
timestamp: "2026-11-28T12:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-28T12:00:00Z }
---

# Why does my forward not work from inside?

**Short answer:** turn on **NAT reflection** on the forward (the port-forward
wizard does by default).

A client inside resolves the public name to the line's public address and
sends to the firewall. Without reflection only packets arriving on the WAN
side are forwarded, so the connection goes nowhere; and even when
forwarded, the server would answer the client directly and the client
would drop the reply. Reflection forwards the inside packet too and
translates its source to the firewall, so the reply comes back the same
way.[^render]

| The forward | Reflection matches |
| --- | --- |
| Names an outside address (`destination`) | That address |
| Names none (a DHCP or PPPoE line) | Any address of this node, on the forward's port and protocol (`fib daddr type local`), except the node's own configured inside addresses; it follows a new WAN address with no reload[^netns] |

Still nothing? Check the filter rule that lets the inside clients reach
the server (from the inside zone to the server, on the translated port),
and that the name resolves to the current address
([My name points at the old address](my-name-points-at-the-old-address.md)).

**Read more:** [Wizard: Port forward](../features/wizards/port-forward.md),
[Dynamic DNS](../features/network/dynamic-dns.md).

# Citations

- `render`: [The NAT rendering](https://github.com/dateo/testudo/blob/main/internal/fwrender/render.go)
- `netns`: [The real-kernel test of reflection on a changing address](https://github.com/dateo/testudo/blob/main/internal/fwstage/reflection_linux_test.go)

[^render]: The NAT rendering
[^netns]: The real-kernel test of reflection on a changing address
