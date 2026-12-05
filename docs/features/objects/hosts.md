---
type: Feature
title: "Hosts & groups"
description: "Hosts and host groups: the servers, machines, networks and groups of them that rules, records and reservations refer to."
status: draft
tags: [console, objects]
resource: "testudo:console/live/objects"
sources:
  - id: nav
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/assets/index.html"
    title: "The console's navigation"
  - id: page
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/assets/hostrelated.js"
    title: "The page"
timestamp: "2026-12-05T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-12-05T00:00:00Z }
---

# Hosts & groups

Hosts and host groups: the machines and networks rules, records and reservations refer to.[^page]

# Why

A rule about "nas" stays right when nas moves; a host is the one place its address lives.

# How to use it

1. Create a host with its addresses, DNS names and MAC; the form offers its DNS records, reverse entries, DHCP reservation, services, groups and NAC endpoint.
2. Apply: ticked objects are reviewed and applied with the host as one change.
3. **Objects › Hosts & groups › Consistency** lists where the model disagrees with itself, with fixes.

# Where

| | |
| --- | --- |
| Navigation | Objects › Hosts & groups (`#/live/ov-hosts`) |
| Tabs | Overview, Hosts, Host groups, Consistency |
| Kinds of the model | [host](../../model/host.md), [host_group](../../model/host_group.md) |
| Permissions | [`objects.host`](../../permissions/objects.host.md), [`objects.host_group`](../../permissions/objects.host_group.md) |

# Limits and details

Deleting a host offers to detach or delete what derives from it.

# Citations

- `nav`: [The console's navigation](https://github.com/dateo/testudo/blob/main/internal/web/assets/index.html)
- `page`: [The page](https://github.com/dateo/testudo/blob/main/internal/web/assets/hostrelated.js)

[^page]: The page
