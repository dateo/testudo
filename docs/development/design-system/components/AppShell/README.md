---
type: Design Rule
title: "AppShell"
description: "The console frame: dark sidebar with the firewall-first navigation, light top bar with scope, search, pending changes and activity, then the page."
status: stable
tags: [development, design-system, design-rule]
timestamp: "2026-11-24T10:57:35Z"
generated: { by: docs-agent/1, at: 2026-11-24T10:57:35Z }
---

# AppShell

The console frame: dark sidebar with the firewall-first navigation, light top bar with scope, search, pending changes and activity, then the page.

- **Sidebar** (`nav-bg`, `sidebar-w` 248px, collapsible to a 56px icon rail): groups in this order: Dashboard, Policy, Objects, Logs & monitoring, Network, Inventory, System. At most seven entries per group, ordered by how often admins use them, never alphabetically. Entry = 18px Lucide icon + label. Active entry: `nav-hover` ground, white label, 3px `brand` marker. Counts only for things that need attention (red).
- **Top bar** (`topbar-h`, `bg-surface`): site and node scope with HA role and health dot; command palette (`Ctrl K`) that finds pages, objects, addresses and actions; the **change set** control ("2 unsaved changes · Review · Commit"), Activity, Help, user.
- **Page**: breadcrumb (`caption`), title (`page-title`), page actions on the right (one primary), tabs under a hairline. Content max width `content-max`; page padding `space-6`.
- The sidebar stays dark in both themes, like the frame of a Windows admin tool or a firewall appliance; content follows the light/dark setting, light by default.

## Navigation as built (audit G5)

Seven groups, at most seven entries each, in the order admins use them:

| Group | Entries |
| --- | --- |
| (top) | Dashboard, then the pages pinned by the user and the last five opened |
| Policy | Firewall rules, NAT & port forwarding, Threat prevention, Zero-trust access, Guest access |
| Objects | Hosts & groups, Services & groups, Dynamic lists |
| Logs & monitoring | Logs, Traffic, Sessions, Replay |
| Network | Interfaces, Routing, DHCP, DNS, NTP, VPN, Load balancing |
| Inventory | Devices, Topology |
| System | Users & authentication, Health, Diagnostics, Changes, Cluster & HA, Certificates & credentials, Settings |

What the preview did not place lives as tabs of an entry: the four Users & authentication pages are tabs of that entry; Integrations is a tab of Settings; Schedules is not an object kind and has no entry. Between 900 and 1099 px the sidebar is the 56 px icon rail; below 900 px it opens over the page.
