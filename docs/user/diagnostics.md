---
type: How-to
title: "Diagnostics: follow a connection, probe, capture packets"
description: "System › Diagnostics: Diagnose connectivity step by step, the engine's rule set with its counters, one-off probes, and packet captures with their limits."
status: draft
tags: [user-guide, diagnostics, troubleshooting, pcap, probes]
sources:
  - id: diagjs
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/assets/diagnose.js"
    title: "The Diagnose connectivity tab"
  - id: diag
    resource: "https://github.com/dateo/testudo/blob/main/internal/diagnose/diagnose.go"
    title: "The steps of a diagnosis"
  - id: index
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/assets/index.html"
    title: "The Diagnostics panes"
  - id: app
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/assets/app.js"
    title: "Probes, captures and the rule set"
  - id: tcpdump
    resource: "https://github.com/dateo/testudo/blob/main/internal/capture/tcpdump.go"
    title: "Running a capture"
timestamp: "2026-12-04T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-12-04T00:00:00Z }
---

# Diagnostics: follow a connection, probe, capture packets

When something does not connect, **System › Diagnostics** answers where
it stops. It has four tabs:[^index]

| Tab | What it is for |
| --- | --- |
| **Diagnose connectivity** | Follow one connection through this node, step by step. It changes nothing |
| **Engine rule set** | The rules as the kernel holds them, with their counters. Read-only |
| **Probes** | Run one ICMP, TCP, UDP, DNS, throughput or traceroute test from the node |
| **Captures** | Record packets to a pcap file on the node |

Start with **Diagnose connectivity**; it usually names the cause. Use a
capture only when you need the packets themselves.

## Diagnose a connection

![Diagnose connectivity: From 10.1.0.20, To 203.0.113.9, Protocol TCP, Port 443, Arrives on lan0, and the Diagnose button](images/diagnostics.png)

1. Open **System › Diagnostics › Diagnose connectivity**.
2. Fill in **From** (the client's address) and **To** (the server's).
3. Pick the **Protocol** (**TCP**, **UDP**, **ICMP** or **Any**) and
   the **Port**.
4. Optionally name the interface it **Arrives on**, such as `lan0`.
5. Click **Diagnose**.

The answer starts with a verdict, "Stopped at …" or "Nothing on this
node stops it", and whether the connection goes to, from or through
this node. Then come the steps, each marked *passes*, *stops it*, *look
here* or *not known*, with a **Show** link to the page that explains
it:[^diag]

| Step | What it checks |
| --- | --- |
| **Route** | Whether the kernel has a route to the destination; "add a route or a gateway" when not |
| **Zones** | Which zones the two ends are in |
| **Destination NAT** | A port forward that sends it elsewhere |
| **Rule base** | The rule that decides, or the policy's default |
| **Source NAT** | Whether the source is rewritten on the way out; without it, replies only come back if the far side routes the source to this node |
| **Inspection** | The IPS policy that covers these zones |
| **Intelligence** | Whether a threat list names either end |
| **Logged packets** | Packets logged lately for the pair |
| **Connections** | Sessions the kernel tracks for it now |

The address of the page carries the question
(`#/live/diagnose?src=…&dst=…&proto=tcp&port=443`), so you can send it to
a colleague and it runs again when opened.[^diagjs] **Diagnose this
connection** in the ⋮ menu of a row in Sessions or Traffic fills the
form for you. Where the assistant is switched on, **Ask about this**
hands the answer to it.

If the verdict is "Stopped at Rule base", open the rule and fix it as in
[Firewall rules and NAT](firewall-rules-and-nat.md). Logged packets only
show when the rule logs.

## Read the engine rule set

**Engine rule set** shows what the kernel actually holds:

- the mode in the heading, such as "Default deny: only what the rules
  allow passes";
- **Rules**: every rule of the table `inet testudo` with its direction,
  action, match, owner (the object it comes from) and packet and byte
  counters;
- **Per-rule counters**: the kernel's rules with the drops and rejects
  that matched most first. **Reset** sets a counter back to zero; a rule
  made outside Testudo shows "no counter";
- **NAT rules** as loaded;
- **Other programs' rule sets**: tables that other software put into
  nftables.

Nothing can be changed here. Rules are changed under Policy › Firewall
rules and NAT, and the stage loads them into the kernel. If the kernel
and the model differ, see
[firewall drift](../operations/runbooks/firewall-drift.md) and
[can I edit the nftables rules by hand?](../faq/can-i-edit-the-nftables-rules-by-hand.md)

## Run a probe

![Run probe: kind icmp, target 1.1.1.1, port 443 and the Run button](images/diagnostics-probes.png)

1. Open **Probes**.
2. Pick the **kind**: `icmp`, `tcp`, `udp`, `dns`, `throughput` or
   `traceroute`.
3. Enter the **target** (an address or name) and, for TCP and UDP, the
   **port**.
4. Click **Run**. The box below shows "running…", then the raw result,
   or the error.[^app] A probe gives up after 30 seconds.

A probe runs from the firewall itself, so it tells you whether the
firewall reaches the target, not whether a client does. To test a
client's path, use **Diagnose connectivity**. Running a probe needs
write permission on interfaces, firewall or routing.

## Capture packets

Testudo does not store packets on its own; it keeps flows and logs.
Packets are written only when someone starts a capture
([does Testudo store every packet?](../faq/does-testudo-store-every-packet.md)).

![New capture form with interface, name, size, duration and filter fields, and an empty Captures list](images/diagnostics-captures.png)

1. Open **Captures**.
2. Under **New capture**, fill in:
   - **iface**: the interface, such as `lan0`. Required.
   - **name**: a label for the file (optional).
   - **max size MiB**: 64 by default (see the note below).
   - **duration sec**: how long to record; 0 means until you stop it.
   - **proto** (**any**, `tcp`, `udp`, `icmp`), **src host**, **dst
     host**, **src port**, **dst port**: blank means any.
   - **raw filter (BPF)**: an extra tcpdump filter, joined to the fields
     above with "and".
3. Click **Start capture**.

The capture appears under **Captures** with its **State**, **Interface**,
**Size**, **Filter** and **File**. **Stop** ends a running capture;
**Download** saves a finished one's file to your computer;
**Remove** deletes a finished one and its file, after you confirm.

For a single connection, **Capture this connection** in the ⋮ menu of a
row in Logs & monitoring › Traffic, Logs or Sessions records that pair
for five minutes, up to 50 MiB. Sessions do not know the interface, so
that capture listens on all of them (`any`).

### Where the file is, and its limits

- The file is written on the node, by default under
  `/var/lib/testudo/captures/<session>/`, named
  `tcpdump-<id>-<name>-<time>.pcap`.[^tcpdump] The **File** column shows
  the full path, with a copy button. **Download** hands out the file of a
  finished capture (`.pcap`, for Wireshark); every download is recorded
  in the audit log with who took it.
- **max size MiB** bounds the capture: when the file reaches it, the
  capture stops and its **State** reads *full (max size)*. 0 means no
  limit; then set a **duration** or a narrow filter, and watch the disk
  on System › Health.
- Starting, stopping, downloading and removing captures needs permission
  on the firewall or interfaces: the packets are what you could capture
  yourself. The node needs `tcpdump` installed.

## Troubleshooting

| Symptom | Likely cause | What to do |
| --- | --- | --- |
| "Stopped at Route" | No route or gateway to the destination | Add one under Network › Routing ([Routing](routing.md)) |
| "Stopped at Rule base" | A rule or the default policy drops it | Fix or add the rule; switch on its logging to see the packets |
| Nothing stops it, but it still fails | The fault is beyond this node, or replies take another way | Check **Source NAT** and the far side's route back; run a probe or a capture |
| "The diagnosis could not be asked: the node does not answer" | The console lost the node | Check the connection, then try again |
| A capture fails with "tcpdump not on PATH" | tcpdump is not installed | Install it (`apt install tcpdump`) |
| A capture fails with "interface required" | **iface** was left empty | Name the interface |
| A capture never ends | Duration 0 and no stop | Click **Stop**; set a duration next time |
| A probe answers but clients still fail | The probe runs from the firewall, not the client | Use **Diagnose connectivity** with the client's address |

More in [Troubleshooting](troubleshooting.md) and the
[runbooks](../operations/runbooks/index.md).

## Related

- [Sessions and replay](sessions-and-replay.md)
- [Traffic and flows](traffic-and-flows.md)
- [Firewall rules and NAT](firewall-rules-and-nat.md)
- [Overview, Compare sites and Health](overview-and-health.md)
- Feature reference: [Diagnostics](../features/system/diagnostics.md)
- Background: [zones and policies](../explanations/zones-and-policies.md),
  [flows](../explanations/flows.md)

# Citations

- `diagjs`: [The Diagnose connectivity tab](https://github.com/dateo/testudo/blob/main/internal/web/assets/diagnose.js)
- `diag`: [The steps of a diagnosis](https://github.com/dateo/testudo/blob/main/internal/diagnose/diagnose.go)
- `index`: [The Diagnostics panes](https://github.com/dateo/testudo/blob/main/internal/web/assets/index.html)
- `app`: [Probes, captures and the rule set](https://github.com/dateo/testudo/blob/main/internal/web/assets/app.js)
- `tcpdump`: [Running a capture](https://github.com/dateo/testudo/blob/main/internal/capture/tcpdump.go)

[^diagjs]: The Diagnose connectivity tab
[^diag]: The steps of a diagnosis
[^index]: The Diagnostics panes
[^app]: Probes, captures and the rule set
[^tcpdump]: Running a capture
