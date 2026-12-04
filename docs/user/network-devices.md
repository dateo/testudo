---
type: How-to
title: "Network devices: discover, adopt and check switches"
description: "Inventory › Network devices in the console: SNMP profiles and their credentials, discoveries, adopting a switch, device classes, the checks against Testudo with intended findings, firmware baselines and wireless controllers."
status: draft
tags: [user-guide, inventory, snmp, switches, discovery]
sources:
  - id: infra
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/infra.go"
    title: "SNMP profiles, discoveries, network devices and their checks"
  - id: tabs
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/assets/config.js"
    title: "The tabs of the Network devices page"
  - id: pages
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/assets/netdev-pages.js"
    title: "All devices and the device page"
  - id: overview
    resource: "https://github.com/dateo/testudo/blob/main/internal/overview/defs/netdev.json"
    title: "The Network devices overview"
timestamp: "2026-12-04T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-12-04T00:00:00Z }
---

# Network devices: discover, adopt and check switches

Testudo reads your switches, routers and access points over SNMP and
LLDP: their ports, VLANs, MAC tables, neighbours, PoE and firmware. It
then compares what they report with what the firewall knows, and tells
you where the two disagree, such as a VLAN missing on a trunk or a host
on the wrong VLAN. It only reads: Testudo never changes a network
device. Where a fix belongs on the device, it shows the command for you
to copy. In the console this is **Inventory › Network devices**.[^tabs]
The background is in
[discovery and inventory](../architecture/discovery-and-inventory.md).

## The page

The tabs across the top are:[^tabs]

| Tab | What it is for |
| --- | --- |
| Overview | Do the devices answer, and where do they and Testudo disagree? |
| All devices | Every device read so far, worst first |
| Physical topology | The map of switches and links (opens Inventory › Topology in its physical view) |
| SNMP profiles | How to ask devices: SNMP version, user and keys |
| Discovery | Where to look for devices, and how often |
| Device classes | Your word on what a device is, and the name it shows |
| Adopted | Devices you have taken into the inventory by name |
| Intended findings | Findings of the checks you marked as intended |
| Firmware | The firmware you expect per vendor and model |
| Controllers | Wireless controllers the access point views read |

**Overview** has four figures (**Network devices**, **Reachable**,
**Firmware current**, **Ports in use**), the **Devices** table worst
first, devices **By kind**, what **Changed since yesterday** on the
devices, and **Firmware** against your baselines. Its **Discover
devices** button opens the Discovery tab.[^overview]

![Network devices, Adopted tab: four Brightwater devices at hq (core-sw01, two access switches and an access point), each with its management address and the SNMP profile switches-v3](images/network-devices.png)

## Store the SNMP keys as credentials

An SNMP profile never holds a password itself; it names
[credentials](certificates-and-credentials.md). For SNMPv3 with
authentication and privacy you need two:

1. Open **System › Certificates & credentials › Credentials** and click
   **Create credential**.
2. Give it a name (`snmp-auth`), the **Type** `password`, and the
   authentication password. Apply.
3. Do the same for the privacy password (`snmp-priv`).

The value is stored on the node and never shown again.

## Create an SNMP profile

**SNMP profiles › Create SNMP profile** asks for:[^infra]

- **Version**: `v3` with authentication and privacy; `v2c` only for gear
  that knows nothing else.
- **User**: the SNMPv3 user the devices are polled as (`testudo-ro`).
- **Security level**: empty is `authPriv`; `authNoPriv` needs no privacy
  password.
- **Authentication**: empty is SHA; Brightwater uses `SHA-256`. MD5 is
  not offered.
- **Authentication password** and **Privacy password**: the two
  credentials.
- **Privacy**: empty is AES. The `-C` variants are the key extension
  Cisco uses; DES is not offered.
- **Context**, **Port** (empty is 161), **Timeout** (empty is 2s) and
  **Retries** (empty is 1) only when a device needs them.

For v2c the profile names a credential with the **Community (v2c)**
instead. SNMPv3 without the authentication password, `authPriv` without
the privacy password, or v2c without a community are refused when you
save.

![SNMP profiles: the profile switches-v3, SNMPv3 as user testudo-ro with authPriv and SHA-256, used by four objects](images/snmp-profiles.png)

## Find devices with a discovery

**Discovery › Create infrastructure discovery** says where to start and
how far to go:[^infra]

1. **Start at**: addresses or networks of at most a /22 whose devices are
   asked first, such as the management network `10.20.5.0/24`.
2. **Only within**: the networks a poll may go to. A neighbour outside
   them is drawn on the map but not asked. Empty means the seeds.
3. **SNMP profiles**: tried in order; the first that answers is kept for
   the device.
4. **Every**: such as `15m`; at least `5m`.
5. **Follow neighbours**: also ask the management addresses that LLDP and
   CDP name.
6. **Devices at most**: empty is 256.
7. **Allow SNMPv2c**: without it a v2c profile is never used. v2c sends
   its community in clear text.
8. **Check for community public**: once a day each device found is asked
   with the community `public`; an answer is a finding. Needs **Allow
   SNMPv2c**.

Make sure **Enabled** is on, then apply. A discovery can be global or
for one site or node. The devices it finds appear under **All devices**
after the first poll.

## Adopt a switch

A device a discovery found is read while it lies inside a discovery's
networks. Adopting it gives it a name, a site, a role and a profile of
its own, and it is then read even outside those networks, by the node
of its site.[^infra]

1. Open **Adopted** and click **Create network device**.
2. **Name**: what the inventory calls it (`core-sw01`).
3. **Device**: its LLDP chassis id (a MAC) or its management address.
4. **Management address**: the address it is polled at (`10.20.5.2`).
5. **Site**: the node of this site reads it; empty is any node that has
   a discovery for it.
6. **SNMP profile**: `switches-v3`. A v2c profile also needs **Allow
   SNMPv2c** here.
7. **Role** (core, distribution, access, access point, router, firewall,
   other): the checks use it.
8. **Building** and **Floor**: group it on the topology. Empty takes
   them from the device's sysLocation, such as `Building B / Floor 2`.
9. Optional: **Vendor adapter** (empty chooses it from what the device
   reports) and, under **Intervals**, how often to read the state
   (default 1m) and the configuration (default 15m).
10. Click **Apply**.

Adopting changes nothing that runs on the firewall, so the change
applies directly, without the 60-second confirmation
([how a change is applied](getting-started.md#how-a-change-is-applied)).

## Read a device

Click a device in **All devices** to open its page. A switch has the
tabs **Overview**, **Ports**, **Neighbours**, **VLANs**, **Addresses**,
**Configuration** and **History**; an access point has **Radios** and
**Clients** instead of the port views.[^pages] The header shows the kind,
**Reachable** or **Unreachable since** (after three missed polls), the
model and firmware, and how it is read. **Read now** reads every section
at once.

**Ports** draws the front panel; **Colour by** switches between
**Status**, **VLAN**, **PoE**, **Speed** and **Traffic**. Click a port
to see what is connected to it.

## Act on a finding

**Checks against Testudo** on a device's Overview lists where the device
and the firewall disagree: each finding says what Testudo knows, what
the device says and what follows from it. A finding may offer:[^pages]

- a command to copy and run on the device (Testudo does not run it);
- a link to the Testudo object to change;
- **Mark as intended**, for a difference you want. It asks why, and the
  finding stays visible, marked as intended, instead of being raised.
  Nothing on the device or the firewall changes.

Marked findings are listed under **Intended findings**, with the
**Check**, what it is **About**, **Why** and an optional **Until**.
Delete one to raise the finding again.

## Tell Testudo what a device is

**Device classes** correct what the map guesses. **Device** matches a
MAC, chassis id, address or system name; **Class** (router, switch,
printer, camera and so on) picks the icon and the checks that apply;
**Name on the map** replaces what the device calls itself.[^infra]

## Set firmware baselines

Testudo runs offline and looks no release up. Under **Firmware**, add
one baseline per vendor and model: **Vendor** as the device reports it
(`Cisco`), **Models** as a pattern (`C9300-*`), **At least version**, and
**End of support**. Older firmware, or any device after its end of
support date, becomes a finding and shows on the Overview.[^infra]

## Read a wireless controller

**Controllers** reads access points from a UniFi Network controller or
UniFi OS console, read-only: **Address** (`https://…`), the controller's
**Site** (empty is `default`), a **User** with read-only rights and a
**Password** credential. **Certificate fingerprint** pins a self-signed
certificate; empty trusts the system's authorities.[^infra]

## Troubleshooting

| Symptom | Likely cause | What to do |
| --- | --- | --- |
| **All devices** says no device was found | No discovery, or it is disabled | Create one under **Discovery** and check **Enabled** |
| A device answers ping but is never read | The profile's user, keys or security level do not match the device; or it is a v2c profile without **Allow SNMPv2c** | Check the profile against the device's SNMP configuration |
| **Read now** says the node does not read that device | No discovery covers it and it is not adopted, or another site's node reads it | Adopt it with the right **Site** |
| A neighbour is drawn but has no details | It lies outside **Only within** | Widen the networks or adopt the device |
| A device shows **Unreachable since** | Three polls in a row got no answer | Check the path and any ACL on the device; **Read now** tries again |
| A finding you accept keeps coming back | It is not marked | **Mark as intended**, with a reason |

## Related

- [Devices, hosts and groups](devices-and-hosts.md): the end devices the
  network sees.
- [Network access control](network-access-control.md): switches as
  RADIUS clients.
- [Certificates and credentials](certificates-and-credentials.md)
- Feature reference: [Network devices](../features/inventory/network-devices.md),
  [Topology](../features/inventory/topology.md)

# Citations

- `infra`: [SNMP profiles, discoveries, network devices and their checks](https://github.com/dateo/testudo/blob/main/internal/model/infra.go)
- `tabs`: [The tabs of the Network devices page](https://github.com/dateo/testudo/blob/main/internal/web/assets/config.js)
- `pages`: [All devices and the device page](https://github.com/dateo/testudo/blob/main/internal/web/assets/netdev-pages.js)
- `overview`: [The Network devices overview](https://github.com/dateo/testudo/blob/main/internal/overview/defs/netdev.json)

[^infra]: SNMP profiles, discoveries, network devices and their checks
[^tabs]: The tabs of the Network devices page
[^pages]: All devices and the device page
[^overview]: The Network devices overview
