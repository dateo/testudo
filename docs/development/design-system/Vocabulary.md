---
type: Design Rule
title: "Vocabulary"
description: "The console names what an administrator manages."
status: stable
tags: [development, design-system, design-rule]
timestamp: "2026-11-25T06:58:21Z"
generated: { by: docs-agent/1, at: 2026-11-25T06:58:21Z }
---

# Vocabulary

The console names what an administrator manages. Linux and implementation terms stay out of labels, titles, columns and messages; where an expert needs the raw view, it lives under **System › Diagnostics** and is labelled as such.

| Do not show | Show instead | Notes |
| --- | --- | --- |
| nftables ruleset, chains, tables, hooks | Firewall rules, rule sections | Raw ruleset only in Diagnostics as "Engine rule set" |
| chain names (input, forward, output) | Traffic to this firewall, Traffic through, Traffic from this firewall | Or Inbound / Outbound where it is about direction |
| accept, drop, DROP | Allow, Block | Reject stays Reject (block with reply) |
| conntrack, conntrack table | Sessions, session table | "Kill session", not "flush conntrack entry" |
| conntrack max | Session limit | |
| masquerade | Source NAT (interface address) | Port forward / Destination NAT for DNAT |
| NFLOG, log group | Logging | Per rule: Off, New connections, All |
| kernel, the kernel holds the rules | the firewall, the engine; Applied | "Applied", "Pending", "Failed" only |
| kernel writes allowed | Allow changes on this node | |
| daemon, FRR, Suricata, HAProxy, dnsmasq | Routing service, Threat prevention engine, Load balancer, DHCP/DNS service | Product names in Diagnostics and About only |
| ifname, eth0 as the name | WAN 1 · eth0 | Label first, device name second in mono |
| netlink, link flap | Link changes | |
| route table (kernel), ip rule | Routing table, Policy routing | |
| XDP, eBPF, early drop program | Early drop | |
| sysctl | Advanced network settings | |
| alias (for addresses) | Host, host group, network | "Dynamic list" for feeds, geo, cloud ranges |
| port alias | Service, service group | |
| model, object kind, ref | object, type, reference | "Used by" / "Uses" on the References tab |
| NAC, 802.1X authenticator, supplicant | Network access; switch or access point; endpoint | "Endpoint" is the device that asks to join (docs/design/nac) |
| RADIUS NAS, NAS client | RADIUS client | The switch, access point or controller that asks Testudo |
| Tunnel-Private-Group-Id, Tunnel-Type, VSA, Filter-Id | VLAN 20 (Clients); switch filter | Attribute names only in Diagnostics and the role's advanced fields |
| authorize, post-auth, unlang, rlm_rest, virtual server | (not shown) | FreeRADIUS internals stay in Diagnostics |
| VLAN assignment policy, authorization profile | Role | A role names a zone; Testudo picks the VLAN per switch and site |
| guest VLAN, auth-fail VLAN, unauthorized VLAN | Registration; Quarantine | The two built-in roles |
| enforcement mode, open mode, low-impact mode | Off, Monitor, Enforce | Per scope; Monitor allows and records what Enforce would have done |
| CoA, Change of Authorization, Disconnect-Request | Re-authenticate; Disconnect | "Change of authorization" only where the switch refused it |
| commit-confirm, rollback timer | Confirm changes, automatic rollback in 4:52 | |
| in sync, loaded, in effect | Applied | |

**Address input accepts what admins type:** `10.20.0.0/24`, `10.20.0.0 255.255.255.0`, `10.20.0.10-10.20.0.50`, FQDNs, MACs with `:`, `-` or `.`, port ranges `8000-8100` or `8000:8100`. Display is always CIDR with the mask on hover.

**Familiar interactions:** right-click opens the row menu, double-click opens the object, Delete asks to delete, Ctrl+C copies selected rows, Ctrl+K searches everything, Export offers CSV and Excel.
