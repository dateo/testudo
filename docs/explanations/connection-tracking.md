---
type: Explanation
title: "Connection tracking"
description: "How the kernel remembers connections so that a firewall can be stateful, what the states mean, and how Testudo uses and syncs the table."
status: draft
tags: [conntrack, firewall, learning]
sources:
  - id: golden
    resource: "https://github.com/dateo/testudo/blob/main/internal/fwrender/testdata/site.nft"
    title: "A rendered ruleset (golden file)"
  - id: harender
    resource: "https://github.com/dateo/testudo/blob/main/internal/harender/render.go"
    title: "The HA renderer"
  - id: pam
    resource: "https://github.com/dateo/testudo/blob/main/internal/pam/"
    title: "Access grants"
  - id: ctman
    resource: "https://conntrack-tools.netfilter.org/manual.html"
    title: "conntrack-tools manual"
timestamp: "2026-11-27T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T00:00:00Z }
---

# Connection tracking

## The idea

A stateless filter looks at each packet alone. To let replies of an
outgoing web request back in, it would have to accept every packet from
port 443, which also lets in packets nobody asked for. A **stateful**
firewall remembers the connections it has seen and accepts what belongs
to them. In Linux this memory is **connection tracking** (conntrack): a
table of flows, each with its two directions, protocol, ports and a state.

## The states

| State | Means |
| --- | --- |
| `new` | the first packet of a connection |
| `established` | packets have been seen in both directions |
| `related` | a new connection that belongs to an existing one, such as an ICMP error or an FTP data channel |
| `invalid` | a packet that fits no known connection and cannot start one |

## In Testudo

Every filter chain starts the same way: accept `established,related`,
drop `invalid`; only then come the rules. So a rule only ever decides about
the **first** packet of a connection (`ct state new`), and its reply is
accepted without a rule of its own.[^golden] Destination NAT is recorded in
the table too: the forward chain accepts what a port forward translated
(`ct status dnat`). Timeouts for established TCP and UDP streams are set
per chain.

Testudo uses the table in three more places:

- **Flows.** Tracked connections are one source of flows; see
  [flows](flows.md).
- **HA.** conntrackd copies the table to the standby of a pair, so
  established connections survive a failover.[^harender] See
  [VRRP and high availability](vrrp-and-ha.md).
- **Teardown.** When an access grant ends, its connections are deleted
  from the table, so an open SSH session ends with the grant instead of
  living on.[^pam]

## Try it

`conntrack -L` lists the table, `conntrack -E` prints events as they
happen.[^ctman]

# Citations

- `golden`: [A rendered ruleset (golden file)](https://github.com/dateo/testudo/blob/main/internal/fwrender/testdata/site.nft)
- `harender`: [The HA renderer](https://github.com/dateo/testudo/blob/main/internal/harender/render.go)
- `pam`: [Access grants](https://github.com/dateo/testudo/blob/main/internal/pam/)
- `ctman`: [conntrack-tools manual](https://conntrack-tools.netfilter.org/manual.html)

[^golden]: A rendered ruleset (golden file)
[^harender]: The HA renderer
[^pam]: Access grants
[^ctman]: conntrack-tools manual
