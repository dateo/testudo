---
type: How-to
title: "Threat prevention: IPS, signatures, applications and early drop"
description: "Policy › Threat prevention in the console: the overview, the IPS policy with its mode, zones and fail-closed switch, signature sources, application rules, early drop on the uplinks, and what happens when the IPS stops."
status: draft
tags: [user-guide, ips, threat-prevention, suricata, xdp]
sources:
  - id: model
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/entities.go"
    title: "The IPS policy, rule source, application rule and early drop kinds"
  - id: page
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/assets/config.js"
    title: "The console's object pages"
  - id: wizards
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/assets/wizards.js"
    title: "The Threat protection wizard"
  - id: rules
    resource: "https://github.com/dateo/testudo/blob/main/internal/ips/rules.go"
    title: "How the IPS policy changes the sources' rules"
  - id: fwrender
    resource: "https://github.com/dateo/testudo/blob/main/internal/fwrender/render.go"
    title: "The firewall renderer"
  - id: overview
    resource: "https://github.com/dateo/testudo/blob/main/internal/overview/defs/threat.json"
    title: "The Threat prevention overview"
timestamp: "2026-12-04T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-12-04T00:00:00Z }
---

# Threat prevention: IPS, signatures, applications and early drop

Threat prevention stops known attacks and hostile sources before they
reach your servers. It has two parts. The **IPS** (intrusion prevention,
run by [Suricata](../technologies/daemons/suricata.md)) looks into
forwarded traffic and compares it with published signatures. **Early
drop** throws away packets from listed networks in the network driver,
before the firewall sees them at all.[^model] In the console it is
**Policy › Threat prevention**.

The IPS inspects only traffic the packet filter has already let through.
It does not replace firewall rules: it looks more closely at what they
allow.

## The page

Threat prevention has five tabs:

| Tab | What it is for |
| --- | --- |
| **Overview** | Threats blocked, lists in use, when lists last updated, IPS policies; charts of threats over time, top rules, attacked hosts and origins |
| **IPS policy** | Which zones the IPS inspects, inline or as a copy, and what it drops |
| **Signature sources** | The published rule sets Suricata uses |
| **Applications** | Allow or block connections by application and server name |
| **Early drop** | Drop listed networks and unwanted ports on the uplinks, in the driver |

Each object tab is a table with filters, **Columns**, **Export** (CSV or
JSON of the rows shown) and a **Create …** button; clicking a row opens
the object in a side sheet.[^page]

![Threat prevention overview: a row of lists that failed to update, then the cards Threats blocked, Lists in use, Lists updated and IPS policies, and empty charts](images/threat-prevention.png)

The overview answers "what attacks were stopped, and are the signatures
current?".[^overview] A row at the top names any threat list that failed
to update; each item opens **Objects › Dynamic lists › Intelligence
sources**. In the screenshot every list failed because the demo node has
no internet access; on a real node such a row needs attention (see
[Troubleshooting](#troubleshooting)). The charts fill from the logs of the
category *threat*; with no alerts in the chosen range they stay empty.

## Turn it on with the wizard

The quickest start is the **Threat protection…** button, on the **IPS
policy**, **Early drop** and Intelligence sources tabs.[^wizards] It asks
four things:

1. **Inspect**: the zones whose traffic the IPS inspects, and **What the
   IPS does**: *Drops what its rules drop (inline)* or *Only reports (a
   copy)*.
2. **Threat lists**: free threat lists to add as intelligence sources, and
   which categories of DNS names to drop (command and control, malware,
   phishing, botnets).
3. **Early drop**: the **Uplink devices** (such as `eth0`) and how many
   new connections one source may open per second. Leave the uplinks
   empty to skip early drop.
4. **Review**: the objects it will make. Create them; the change applies
   with the usual confirmation.

It makes an IPS policy called `threat-protection`, one intelligence
source per list, and with uplinks a list `threat-sources` (categories c2,
botnet and attacker) and an early-drop filter `early-drop`. The same
steps with more detail are in
[Turn on threat protection](../how-to/turn-on-threat-protection.md).

## Set up an IPS policy by hand

![IPS policy tab: one policy branch-uplink, enabled, mode ips, zone wan, not fail closed, applied not on this node](images/ips-policy.png)

1. Open **IPS policy** and click **Create intrusion prevention**.
2. Give it a **Name** and tick **Enabled**.
3. Choose the **Mode**:
   - **ips**: inline. Traffic waits for Suricata, and what the rules drop
     is dropped.
   - **ids**: Suricata inspects a copy. It only reports; nothing is
     dropped.
4. Under **Zones**, pick the zones to protect. Forwarded traffic from or
   to these zones is inspected.
5. Decide on **Fail closed** (see [When the IPS stops](#when-the-ips-stops)).
6. Optional:
   - **Rule sources**: which signature sources to use; empty uses every
     enabled source.
   - **Drop**: which rules drop in ips mode: `all`, `sid:<n>`,
     `classtype:<name>` or `msg:<prefix>`.
   - **Disable** and **Enable**: rules to turn off, or rules a source ships
     turned off that should run.
   - **Threat domains**: categories of the intelligence sources whose DNS
     names are looked for in DNS questions, TLS server names and HTTP
     hosts.
   - **Home networks**: your own ranges; empty is the private ranges.
   - **Workers** and **First queue**: for busy links; empty is one worker
     on queue 0.
7. Save. The change applies at once and must be confirmed within 60 s
   ([how a change is applied](getting-started.md#how-a-change-is-applied)).

**Most signatures only alert, even in ips mode.** Published rule sets
mark most rules *alert*. In ips mode only those your **Drop** list names
are turned into drops; rules a source already ships as *drop* keep
dropping.[^rules] Start with alerts, read them in the logs for a while,
then add `classtype:` or `sid:` entries to **Drop**, or `all` once you
trust the set. The **Threat domains** are the exception: in ips mode
their matches are dropped from the start.

A filter rule can also send its own traffic to the IPS: the rule action
**Allow + inspect** allows the connection and hands it to the IPS where it
runs inline; otherwise it simply allows
([Firewall rules and NAT](firewall-rules-and-nat.md)).[^fwrender]

The **Applied** column says whether the node runs the policy. In the
screenshot it reads *not on this node* because the demo node runs without
privileges; on a real node it should read applied.

## Add a signature source

**Signature sources** lists the rule sets Suricata loads, such as
Emerging Threats Open. **Create IPS rule source** asks for:

1. the **URL** of a `.rules` file or an archive of them (`{token}` stands
   for the token),
2. a **Credential** if the provider needs an oinkcode or access token
   (kept under **System › Certificates & credentials**),
3. the **Refresh** interval: empty is daily, never more often than hourly,
4. the **License** the rules come under.

The **Rules** column shows how many rules the node loaded and when, or
*not fetched yet*. In a cluster, members copy the leader's rule files
instead of downloading them themselves.

## Allow or block applications

**Applications** decides by what the IPS recognises on a connection: the
application (such as `tls`, `ssh`, `bittorrent-dht`) and the server name
the client asks for (TLS and QUIC server names, HTTP hosts).[^model]
**Create application rule** asks for:

- the **Action**, *accept* or *drop*;
- the **Applications**; empty is any application where server names are
  seen;
- the **Server names**: `example.com` matches the name and its
  subdomains, `*.example.com` only the subdomains;
- optionally **Source** and **Destination** (lists, hosts, host groups)
  or **Source networks** and **Destination networks**.

An accept wins over a drop, and a connection it accepts skips the other
IPS rules. Application rules work only where the IPS inspects inline;
with an ids policy a drop only alerts. The IPS sees the handshake, not
the content of encrypted traffic
([Does the IPS see inside encrypted traffic?](../faq/does-the-ips-see-inside-encrypted-traffic.md)).

## Drop hostile networks early

![Early drop tab: empty, with the button Create early drop and the Threat protection wizard button](images/early-drop.png)

Early drop runs in the network driver (XDP), before the packet filter
and connection tracking. It is the first line against floods from
hostile networks. **Create early drop** asks for:

1. **Interfaces**: usually the uplinks.
2. **Mode**: *native* (in the driver), *generic* (after it, on any
   device) or empty (tries native first).
3. **Drop from**: lists of addresses and networks, such as an intel list
   of threat categories, a URL table or a host group.
4. Optional ports: **TCP ports** and **UDP ports** to drop (only ports
   nothing behind the interface uses), and **UDP source ports** that
   reflection floods come from, such as 11211 (memcached) or 19
   (chargen). Never list 53 or 123 there if the node or its clients ask
   DNS or NTP servers outside.
5. **Connection attempts per second**: how many TCP connection attempts
   one source (an IPv4 address or an IPv6 /64) may make each second;
   empty is no limit.

The **State** column shows on which interfaces the filter is attached,
how many networks and ports it holds, and how many packets it dropped
(listed, by port, over the rate). Each list's page under **Dynamic lists ›
External data** also counts what it dropped early.

## When the IPS stops

If Suricata stops or cannot keep up:

- **Without Fail closed** (the default), traffic passes uninspected. The
  network keeps working; you lose inspection until the IPS is back.
- **With Fail closed**, the queued traffic is dropped instead. Nothing
  passes uninspected, and nothing passes at all while the IPS is down.[^fwrender]

Suricata runs as its own service and keeps inspecting while Testudo
itself restarts. Early drop is different: when Testudo stops, the filter
lets everything through again.[^model] See
[What happens to traffic when the IPS stops?](../faq/what-happens-to-traffic-when-the-ips-stops.md).

## Troubleshooting

| Symptom | Likely cause | What to do |
| --- | --- | --- |
| "List … failed to update" on the overview | The node cannot reach the list's URL, or the source needs a key | Open the list under **Dynamic lists › Intelligence sources**; the **Records** column shows the error. See [Services and dynamic lists](services-and-dynamic-lists.md#when-a-list-fails-to-update). |
| **Applied** says *not on this node* | The policy is for another site or node, or this node cannot apply it | Open the policy: its sheet says why. Check that Suricata is installed ([Suricata](../technologies/daemons/suricata.md)). |
| Alerts but nothing is blocked | The policy is in ids mode, or the matching rules are not in **Drop** | Switch to ips, or add `sid:`, `classtype:` or `all` to **Drop**. |
| A wanted connection is blocked | A drop rule or an application rule matches it | Find the rule in **Logs** (category threat); add it to **Disable**, or add an accepting application rule. |
| Everything through the zone stops | Fail closed is on and Suricata is down | Check `testudo-ips.service`; turn Fail closed off if availability matters more. |
| Early drop shows an interface *not attached* | The interface is missing on this node, or its driver does not take the filter | Check the interface name; try **Mode** *generic*, which works on any device. |
| Signature source *not fetched yet* | The download has not run or failed | Check the URL and credential; the error appears in the **Rules** column. |

## Related

- [Turn on threat protection](../how-to/turn-on-threat-protection.md)
- [Threat prevention (feature)](../features/policy/threat-prevention.md)
- [Intrusion detection and prevention](../explanations/ids-and-ips.md)
- [Services and dynamic lists](services-and-dynamic-lists.md): the threat
  lists and intel aliases early drop and the IPS use.
- [Firewall rules and NAT](firewall-rules-and-nat.md)

# Citations

- `model`: [The IPS policy, rule source, application rule and early drop kinds](https://github.com/dateo/testudo/blob/main/internal/model/entities.go)
- `page`: [The console's object pages](https://github.com/dateo/testudo/blob/main/internal/web/assets/config.js)
- `wizards`: [The Threat protection wizard](https://github.com/dateo/testudo/blob/main/internal/web/assets/wizards.js)
- `rules`: [How the IPS policy changes the sources' rules](https://github.com/dateo/testudo/blob/main/internal/ips/rules.go)
- `fwrender`: [The firewall renderer](https://github.com/dateo/testudo/blob/main/internal/fwrender/render.go)
- `overview`: [The Threat prevention overview](https://github.com/dateo/testudo/blob/main/internal/overview/defs/threat.json)

[^model]: The IPS policy, rule source, application rule and early drop kinds
[^page]: The console's object pages
[^wizards]: The Threat protection wizard
[^rules]: How the IPS policy changes the sources' rules
[^fwrender]: The firewall renderer
[^overview]: The Threat prevention overview
