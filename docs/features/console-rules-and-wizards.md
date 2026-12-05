---
type: Feature
title: "The rule table and the wizards"
description: "How the console shows and edits filter rules (by direction and zone pair, hits, flags, drag to reorder, drafted where they land) and how its wizards make several objects as one change."
status: stable
tags: [features, feature]
timestamp: "2026-12-05T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-12-05T00:00:00Z }
---

# The rule table and the wizards

Part of [the web console](console.md).

## The rule table

```text
┌ Rules ─ [lan → wan ▾] [Policy lookup: src __ dst __ port __ (Find)] ────────────┐
│ ▾ lan → wan                                                                     │
│ ≡ 10  allow-web   office-nets → any   tcp 80,443   accept  log  12,401  2s ago ▁▃▅│
│ ≡ 20  block-smb   any → any           tcp 445      drop         0      never   ⚠ │
│ ▾ wan → dmz                                                                     │
│ ≡ 30  publish     any → web-1         tcp 443      accept       880   now  NAT ↗  │
└─────────────────────────────────────────────────────────────────────────────────┘
```

One rule base (ADR P4, docs/design/policy/adr-policy.md): one table in
sections by a rule's exact From and To zones, where "This firewall" is a
zone on either side, each section marked To this firewall, Through or From
this firewall and closed by what its traffic falls to. A segmented filter
(All traffic, Through, To this firewall, From this firewall) narrows the
one table and is kept in the address. From and To show zones, interfaces,
addresses, countries (ISO code and name), regions and AS numbers as pills,
excluded ones dashed with "not". The search matches all of them;
`country:germany`, `zone:dmz`, `interface:eth0`, `as:AS14061`, `tag:` and
`ticket:` become filter chips. Order is one sequence per kernel chain:
moving a rule into another section asks first and gives it that section's
zones. A rule that never matched is flagged, a disabled one is greyed
out, a rule a NAT rule leads to shows it. The policy lookup answers which
rule a connection meets first and what of its interfaces and locations
decided.

The rule editor (ADR P6) opens in the SideSheet: the rule in words at the
top, the action as a segmented control (Allow, Allow + inspect, Block,
Reject), From and To as two equal blocks (zones, interfaces, addresses,
locations with Only from / Not from), the service, a line on what the rule
as edited does to the connections of the last 24 hours (POST
/api/v1/rule-impact), then the rule's name and notes, and "Schedule,
logging, rate limit, connection states, tunnel, expiry" folded away.

Users and groups (docs/design/identity/adr-identity-rules.md): a rule's
From block names users, groups, WireGuard devices or Any signed-in user;
it matches only traffic Testudo can tie to one of them, and the editor
says who matches right now and who cannot (a member without a device). A
user's Access tab shows what they can reach and through which rule and
group, Check a connection as them, their devices and sign-ins; a group's
Members tab its members and who cannot match; Users & authentication,
Signed-in addresses, who is at which address, from which source and how
sure, the peers bound to nobody, and the rules for users with how many
they match. A single sign-on registers the person as a remote user, with
the groups its claims map to.

Every list field is a ListInput (docs/design/components/ListInput): chips
checked by the server's own rule, an ordered list where the order counts,
a key-value editor for maps, a summary with Edit list above 20 values.

## Rules, drafted where they land

A rule's form asks From and To first ("This firewall" as either end);
the direction follows. In the rule table every zone pair offers Add rule
here and every rule Add after: a row marks the place, the form opens
beside the table and says while it is filled in where the rule lands,
whether an earlier rule already matches all of it and which later rules
it would take all traffic from. Applying inserts it and numbers the
direction's rules ten apart, in one change. Block on a live row drafts a
drop rule at the top the same way.

Before a change that could cut traffic, the console asks the server
(`POST /api/v1/impact`) which of the connections open now it would stop:
the Changes page for change sets, and the delete of a rule, zone, alias,
NAT rule or the policy at the step where its name is typed.

## Wizards

```text
① What  ──  ② Where  ──  ③ Who may  ──  ④ Summary
```

Each step validates on its own and proposes existing objects; the summary
lists every object to be made with its references and the difference; the
result is one change, committed and confirmed as one.

The wizards: port forward; publish a web service (certificate, pool,
HTTPS service, router by host name, the rule for clients); publish from a
home line; load balancing; internet access for a zone; site-to-site VPN
(IPsec, its zone, rules both ways, a key made in the browser); remote
access VPN (WireGuard, key made on the node); threat protection (IPS,
threat lists, early drop on the uplinks); a new network segment; Wi-Fi
network, Guest Wi-Fi and Enterprise Wi-Fi; set up network access; first
setup. The server's plan checks every object before the summary. Each
has its page under [Wizards](wizards/index.md).

A wizard starts where its task starts: a button in the header of the
tabs of the kinds it makes, and from the search (Ctrl K) as a "Guided"
result. **Port forward…** is on NAT rules; **Internet access for a
zone…** on Rules and NAT rules; **New network segment…** on Interfaces
and VLANs; the Wi-Fi wizards on Wi-Fi radios and Wi-Fi networks, Guest
Wi-Fi also on Captive portals and Vouchers; **Publish a web service…**,
**Publish from a home line…** and **Load balancing…** on Load balancer
services, Publish from a home line also on Dynamic DNS; **Remote access
VPN…** on Tunnels and Peers; **Site-to-site VPN…** on IPsec; **Threat
protection…** on Intelligence sources, IPS policy and Early drop; **Set
up network access…** on the RADIUS clients, Roles, Policies and scopes of
Network access, Enterprise Wi-Fi also on RADIUS clients. A role that
cannot write the kind does not see the button.
