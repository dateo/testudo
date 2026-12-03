---
type: Explanation
title: "Routing, OSPF and BGP"
description: "How a router picks the next hop, static routes against dynamic routing, and what OSPF and BGP are each for."
status: draft
tags: [routing, bgp, ospf, learning]
sources:
  - id: frrender
    resource: "https://github.com/dateo/testudo/blob/main/internal/frrender/render.go"
    title: "The FRR renderer"
  - id: rfc2328
    resource: "https://www.rfc-editor.org/rfc/rfc2328"
    title: "RFC 2328: OSPF version 2"
  - id: rfc4271
    resource: "https://www.rfc-editor.org/rfc/rfc4271"
    title: "RFC 4271: BGP-4"
timestamp: "2026-11-27T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T00:00:00Z }
---

# Routing, OSPF and BGP

## The idea

A router forwards each packet by its destination address. Its **routing
table** maps prefixes to next hops; the **longest matching prefix** wins,
so `10.1.2.0/24` beats `10.0.0.0/8`, and `0.0.0.0/0` (the default route)
matches what nothing else does.

## Static and dynamic

**Static routes** are written by hand: simple and predictable, but they
do not notice when a path fails. **Dynamic routing** protocols let
routers tell each other what they can reach and recompute when links
change.

## OSPF: inside one network

OSPF is a **link-state** protocol: every router floods a description of
its links, each builds the same map of the network and computes shortest
paths (Dijkstra) by link cost.[^rfc2328] It converges fast and suits one
organisation's network. Routers form **adjacencies** with their
neighbours; areas keep large networks manageable. OSPFv3 does the same
for IPv6.

## BGP: between networks

BGP is a **path-vector** protocol: a router announces prefixes with the
path of autonomous systems they came through, and each router chooses by
policy (local preference, path length, and more), not by link cost.[^rfc4271]
It runs the internet and is the tool for routing between sites, data
centres and providers. Sessions are configured neighbour by neighbour.
**BFD** detects a dead neighbour within a second, much faster than BGP's
own timers.

## In Testudo

Static routes, OSPF and BGP are model objects; the FRR renderer writes
one `frr.conf` from them and FRR installs the routes.[^frrender] The
**fabric** between sites uses BGP over tunnels, built from the model. See
[Routing](../features/network/routing.md) and [FRR](../technologies/daemons/frr.md).

# Citations

- `frrender`: [The FRR renderer](https://github.com/dateo/testudo/blob/main/internal/frrender/render.go)
- `rfc2328`: [RFC 2328: OSPF version 2](https://www.rfc-editor.org/rfc/rfc2328)
- `rfc4271`: [RFC 4271: BGP-4](https://www.rfc-editor.org/rfc/rfc4271)

[^rfc2328]: RFC 2328: OSPF version 2
[^rfc4271]: RFC 4271: BGP-4
[^frrender]: The FRR renderer
