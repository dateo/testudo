---
type: Explanation
title: "Network address translation"
description: "Source NAT, masquerading, destination NAT and one-to-one NAT: what each rewrites, where in the packet's path, and how Testudo renders them."
status: draft
tags: [nat, firewall, learning]
sources:
  - id: golden
    resource: "https://github.com/dateo/testudo/blob/main/internal/fwrender/testdata/site.nft"
    title: "A rendered ruleset (golden file)"
  - id: fwrender
    resource: "https://github.com/dateo/testudo/blob/main/internal/fwrender/render.go"
    title: "The firewall renderer"
  - id: rfc3022
    resource: "https://www.rfc-editor.org/rfc/rfc3022"
    title: "RFC 3022: Traditional NAT"
timestamp: "2026-11-27T12:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T12:00:00Z }
---

# Network address translation

## The idea

NAT rewrites addresses (and often ports) of packets as they pass. It
exists because IPv4 addresses are scarce: many private addresses
(10.0.0.0/8, 172.16.0.0/12, 192.168.0.0/16) share one public address on
the way out. It is also how a server inside is published on a public
address. Connection tracking remembers each translation, so replies are
translated back.[^rfc3022]

## The kinds

| Kind | Rewrites | When | Typical use |
| --- | --- | --- | --- |
| Source NAT (SNAT) | the source, to a fixed address | after routing (postrouting) | a mail server always leaves from its own public address |
| Masquerade | the source, to the address of the outgoing interface | postrouting | a LAN out through a DHCP uplink |
| Destination NAT (DNAT) | the destination | before routing (prerouting) | a port forward to a server inside |
| One-to-one NAT | both: in with DNAT, out with SNAT | both | a public address that belongs to one host inside |

## In Testudo

NAT rules render into two chains of the same table as the filter:
`prerouting` at the `dstnat` priority and `postrouting` at `srcnat`.[^golden]
A port forward is a DNAT rule plus a filter rule that lets the sources in
([Publish a server](../how-to/publish-a-server.md)). A port forward can
name a **host** instead of an address and follows it when it moves.

**Hairpin NAT.** A client inside that uses the public address of a server
inside would get an answer from the server's private address and drop it.
Testudo adds a masquerade for translated traffic that did not come in
through the WAN, so the reply goes back through the firewall.[^fwrender]

## IPv6

IPv6 has enough addresses that NAT is rarely needed; a port forward on
IPv6 usually only opens the server's own address. Testudo renders IPv4
and IPv6 rules from the same object where both apply.

Related: [NAT & port forwarding](../features/policy/nat.md),
[How a packet crosses Testudo](../tutorials/how-a-packet-crosses-testudo.md).

# Citations

- `golden`: [A rendered ruleset (golden file)](https://github.com/dateo/testudo/blob/main/internal/fwrender/testdata/site.nft)
- `fwrender`: [The firewall renderer](https://github.com/dateo/testudo/blob/main/internal/fwrender/render.go)
- `rfc3022`: [RFC 3022: Traditional NAT](https://www.rfc-editor.org/rfc/rfc3022)

[^rfc3022]: RFC 3022: Traditional NAT
[^golden]: A rendered ruleset (golden file)
[^fwrender]: The firewall renderer
