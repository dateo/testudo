---
type: How-to
title: "Traffic and flows"
description: "Reading traffic in the console: the paths diagram, the flow table with the device, host and user at each end, filters, and where to go from a flow."
status: draft
tags: [user-guide, flows, traffic, observability]
sources:
  - id: flows
    resource: "https://github.com/dateo/testudo/blob/main/internal/flows/"
    title: "The flow engine"
timestamp: "2026-12-04T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-12-04T00:00:00Z }
---

# Traffic and flows

Testudo does not store every packet. It sums them into **flows**: who
talked to whom, over which interface and zone, which service, how much,
and the DNS name that was asked for.[^flows] Each end of a flow is tied to
the device, the host and the user behind it at that moment. In the
console it is **Logs & monitoring › Traffic**.

## The paths

**Flows** opens with **Paths**: traffic from zone to service to
destination, the width of each band its bytes. A click on a band filters
the table to it. **Start capture** turns the flow capture on when it is
off.

![Traffic: paths from the zones to the services and destinations, and the flow table](images/traffic.png)

## The flow table

Each row is a flow: protocol, interface, zone, the **client** and the
**server** (the device or host and its address), the **user** when the
address belongs to a VPN peer or a NAC session, the service, the DNS name,
packets and bytes. **Unknown device · Identify** marks an internal
address nobody has named yet.

The filter takes text or `field:value`; the **Protocol**, **Interface**,
**Zone** and **Country** buttons narrow it further.

## From here

- **Top talkers** ranks hosts, processes and services by traffic.
- **Sessions** shows the firewall's session table: every connection it
  tracks, before and after NAT.
- **Replay** shows the network as it was at an earlier time.
- **Logs** has the packets that logging rules matched and the audit trail.

## Related

- [Does Testudo store every packet?](../faq/does-testudo-store-every-packet.md)
- [Reading flows and anomalies](../tutorials/reading-flows-and-anomalies.md), a tutorial
- [Why does an old flow show a host name that no longer exists?](../faq/why-does-an-old-flow-show-a-host-name-that-no-longer-exists.md)

# Citations

- `flows`: [The flow engine](https://github.com/dateo/testudo/blob/main/internal/flows/)

[^flows]: The flow engine
