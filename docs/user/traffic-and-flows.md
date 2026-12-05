---
type: How-to
title: "Traffic and flows"
description: "Reading traffic in the console: the flow capture, the paths diagram, the flow table with the device, host and user at each end, filters, top talkers, and where to go from a flow."
status: draft
tags: [user-guide, flows, traffic, observability]
sources:
  - id: flows
    resource: "https://github.com/dateo/testudo/blob/main/internal/flows/"
    title: "The flow engine"
  - id: console
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/assets/app.js"
    title: "The Traffic page"
timestamp: "2026-12-04T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-12-04T00:00:00Z }
---

# Traffic and flows

Testudo does not store every packet. It sums them into **flows**: who
talked to whom, over which interface and zone, which service, how much,
and the DNS name that was asked for.[^flows] Each end of a flow is tied to
the device, the host and the user behind it at that moment. In the
console it is **Logs & monitoring › Traffic**.

## The page

| Tab | What it is for |
| --- | --- |
| **Overview** | Traffic at a glance for the chosen range |
| **Flows** | The capture controls, the **Paths** diagram and the flow table |
| **Top talkers** | **Top hosts** and **Top processes** by traffic |

**Flows** opens with the capture's state, then **Paths**: traffic from
zone to service to destination, the width of each band its bytes. **by**
changes what the bands are (such as *zone › service › destination*),
**weight** what they measure, **top** how many are drawn. A click on a
band filters the table to it.

![Traffic: the capture controls, paths from the zones to the services and destinations, and the flow table](images/traffic.png)

Each row of the table is a flow: protocol, interface, zone, the
**Client** and the **Server** (the device or host and its address), the
**User** when the address belongs to a VPN peer or a NAC session, the
service, the DNS name, packets and bytes. **Unknown device · Identify**
marks an internal address nobody has named yet.

## Start the flow capture

1. On **Flows**, leave the interface field empty to capture on every
   interface, or list some, comma-separated.
2. Click **Start capture**. **Stop** ends it; **Clear the flows** empties
   the table.

## Find a flow

1. Type in the filter: text, or `field:value`.
2. Narrow it with **Protocol**, **Interface**, **Zone** and **Country**.
3. Or click a band of **Paths**.

## Act on a flow

Open a row's menu (`…`):[^console]

- **Diagnose this connection** follows it through the route, zones, NAT
  and rules on this node.
- **Capture this connection** records its packets for five minutes
  (**System › Diagnostics › Captures**).
- **Save <address> as a host…** names an address; **Block <address>…**
  drafts a rule that blocks it.

## From here

- **Logs & monitoring › Sessions** shows the firewall's session table:
  every connection it tracks, before and after NAT.
- **Logs & monitoring › Replay** shows the network as it was at an
  earlier time ([Sessions and replay](sessions-and-replay.md)).
- **Logs & monitoring › Logs** has the packets that logging rules matched
  ([Logs, alerts and anomalies](logs-alerts-and-anomalies.md)).

## Troubleshooting

| Symptom | Likely cause | What to do |
| --- | --- | --- |
| *No flows yet* | The capture is off | **Start capture** |
| A flow I expected is missing | It is blocked, or uses another interface | **Diagnose this connection**, or **Which rule?** on the firewall's Rules |
| *Unknown device* on an internal address | No source named it | **Identify**, or save it as a host |
| An old flow shows a host name that no longer exists | Flows keep names as of their time | Nothing to fix ([FAQ](../faq/why-does-an-old-flow-show-a-host-name-that-no-longer-exists.md)) |
| I need the packets themselves | Testudo keeps flows, not packets | **Capture this connection** ([FAQ](../faq/does-testudo-store-every-packet.md)) |

More: [Troubleshooting](troubleshooting.md).

## Related

- [Traffic](../features/logs-monitoring/traffic.md), the feature
- [Reading flows and anomalies](../tutorials/reading-flows-and-anomalies.md), a tutorial
- [Flows](../explanations/flows.md), background
- [Diagnostics](diagnostics.md)

# Citations

- `flows`: [The flow engine](https://github.com/dateo/testudo/blob/main/internal/flows/)
- `console`: [The Traffic page](https://github.com/dateo/testudo/blob/main/internal/web/assets/app.js)

[^flows]: The flow engine
[^console]: The Traffic page
