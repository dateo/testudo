---
type: How-to
title: "Publish a server"
description: "Forward a port from outside to a server inside: the NAT rule and the filter rule, with the Port forward wizard."
status: draft
tags: [nat, port-forward]
sources:
  - id: wizards
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/assets/wizards.js"
    title: "The wizards"
  - id: fwrender
    resource: "https://github.com/dateo/testudo/blob/main/internal/fwrender/render.go"
    title: "The firewall renderer"
timestamp: "2026-11-27T12:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T12:00:00Z }
---

# Publish a server

Make a server inside reachable on a port from outside (destination NAT).
For a web site with HTTPS, a certificate and several servers, use
[Publish a web service](publish-a-web-service.md) instead.

## With the wizard

Start **Port forward** from Policy › [NAT & port forwarding](../features/policy/nat.md)
or the search (Ctrl K).[^wizards]

1. **What:** a name, TCP or UDP, the port outside, the server's address
   inside and the port on the server (empty: the same).
2. **Where:** the zone the connections come from (the uplink's zone is
   preselected) and, optionally, the address outside; empty forwards the
   port on every address of the zone.
3. **Who may:** hosts, host groups, threat or GeoIP lists, or typed
   addresses that may connect (empty: anyone), and whether to make the
   filter rule too.
4. **Review**, create and apply; confirm within 60 seconds.

## What it makes

- a [NAT rule](../model/nat_rule.md) of type `dnat` from the zone, port and
  address outside to the server and its port;
- a [filter rule](../model/filter_rule.md) `<name>-in` that accepts the sources from
  that zone to the server's address and port.

Both render into the one table `inet testudo`.[^fwrender] The filter rule
records that it was made with the NAT rule, so each shows the other.

A country or region in **Who may** also lets in the servers anyone can
rent there. When more than 5 % of it is hosting and cloud networks, the
rule table marks the filter rule **Includes data centres**; one click
leaves those network kinds out of the rule (`exclude_network_kinds`).

## Better: name the server

Make the server a [host](../features/objects/hosts.md) first. A NAT rule can then
translate to the host (`translate_host`), and follows it when its address
changes.

## Check it

From outside, connect to the port. The NAT rule's and the filter rule's
counters rise. Nothing: the sources of the filter rule, then whether the
server's own firewall and its default route (back through Testudo) allow
the answer.

# Citations

- `wizards`: [The wizards](https://github.com/dateo/testudo/blob/main/internal/web/assets/wizards.js)
- `fwrender`: [The firewall renderer](https://github.com/dateo/testudo/blob/main/internal/fwrender/render.go)

[^wizards]: The wizards
[^fwrender]: The firewall renderer
