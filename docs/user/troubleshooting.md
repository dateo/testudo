---
type: Runbook
title: "Troubleshooting: from a symptom to a fix"
description: "A symptom-first guide for operators of the Testudo console: for each common problem what you see, where to look in the console and what to do, with links to the runbooks, FAQs and guides."
status: draft
tags: [user-guide, troubleshooting, runbook, support]
sources:
  - id: confirm
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/assets/config.js"
    title: "Applying, confirming and rolling back a change"
  - id: rules
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/assets/rules.js"
    title: "The Firewall rules page"
  - id: nac
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/assets/nac.js"
    title: "The Network access page"
  - id: radius
    resource: "https://github.com/dateo/testudo/blob/main/internal/fwrender/render.go"
    title: "The firewall renderer, RADIUS clients included"
  - id: pam
    resource: "https://github.com/dateo/testudo/blob/main/internal/pam/pam.go"
    title: "Privileged access"
  - id: health
    resource: "https://github.com/dateo/testudo/blob/main/internal/engine/loginid.go"
    title: "The node's identity and health badge"
  - id: analyzers
    resource: "https://github.com/dateo/testudo/blob/main/internal/analyzers/analyzers.go"
    title: "The anomaly analyzers"
  - id: logexport
    resource: "https://github.com/dateo/testudo/blob/main/internal/logexport/logexport.go"
    title: "The log exports"
timestamp: "2026-12-04T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-12-04T00:00:00Z }
---

# Troubleshooting: from a symptom to a fix

This guide starts from what you see. For each common problem it says
where to look in the console and what to do, and links the runbook, FAQ
or guide with the details. Labels in **bold** are the console's own. The
console's own tools for most problems are **System › Health**,
**System › Diagnostics** and **Logs & monitoring › Logs**.

## Signing in and lockout

### Locked out right after a change

- **You see:** the console or SSH stops answering just after you clicked **Apply**
  something.
- **Do:** wait 60 seconds. A change that alters what runs rolls back by
  itself unless it is confirmed, and the console confirms it only while
  it can still reach the firewall.[^confirm] If the change was already
  confirmed, SSH and the console port stay open under any policy (from
  the management zones, where the policy names some): sign in and
  **Revert** the record in **System › Changes › Change history**.
- **More:** [Locked out by a change](../operations/runbooks/locked-out.md),
  [I locked myself out with a confirmed change](../faq/i-locked-myself-out-with-a-confirmed-change-how-do-i-get-back-in.md).

### No sign-in works at all

- **You see:** single sign-on or directory sign-in fails for everyone.
- **Do:** sign in as a local user such as `testudo`, or with a host
  account in the group `testudo-admin`. Without a password at hand, run
  `testudo user passwd testudo` as root on the host.
- **More:** [Identity provider down](../operations/runbooks/identity-provider-down.md),
  [How do I reset the password of the user testudo?](../faq/how-do-i-reset-the-password-of-the-user-testudo.md).

### A user lost their second factor

- **You see:** the user has a new phone and cannot give the one-time code.
- **Look at:** **System › Users & authentication › Users**, the user's
  sheet, **Credentials**.
- **Do:** an administrator clicks **Remove second factor** (the user then
  signs in with the password alone until a new factor is enrolled) or
  **Replace second factor**, which shows the new code's setup once. From
  the host, as root: `testudo user totp disable <name>`.
- If the user only sees a QR code after signing in, a role or the
  **Sign-in settings** require a second factor and the user has none yet:
  they scan it and enter the first code.

### My change undid itself after a minute

- **You see:** a message *Change #N was rolled back*, and the old setting
  is back.
- **Why:** the change was not confirmed within 60 seconds. The page
  confirms by itself after a 5-second pause; a closed tab, a lost
  connection or a change that cut the page off leaves it unconfirmed.
- **Do:** make the change again and keep the page open until *Change
  confirmed*. A change another person left waiting shows in the bar at
  the top with **Confirm** and **Roll back**.
- **More:** [Why did my change undo itself after a minute?](../faq/why-did-my-change-undo-itself-after-a-minute.md).

## Firewall

### Traffic is blocked and you do not know by what

- **Look at:** **Policy › Firewall rules › Rules**, **Which rule?**:
  give the source, destination, port and protocol and click **Find**. It
  names the rule that decides (or the zone's default), why it matches,
  a NAT rule that translates first, and rules before it that would match
  under some condition; the rule is highlighted in the list.[^rules]
- **Then:** **System › Diagnostics › Diagnose connectivity** follows the
  same connection through the route, the zones, NAT, the rule,
  inspection and threat lists, and changes nothing.
- **Check:** the rule's **Hits** and **Lately**. A rule that never
  matched shows under **Rules worth a look** on the firewall's
  **Overview**. Turn on **Log** on a rule to see its packets in Logs.

![Firewall rules: the notes at the top, Which rule? and the rules by zone pair with their hits](images/firewall-rules.png)

### The rules are not applied

The notes at the top of **Rules** say what the kernel holds:

| Note | Meaning | What to do |
| --- | --- | --- |
| **Pending: applying the rules again** | The kernel differs from the model (a reboot, a hand edit); Testudo loads the rules again | Usually nothing; find who edits the table: [The kernel drifted from the model](../operations/runbooks/firewall-drift.md) |
| **The rules are not applied on this node** | The engine could not load them; the last rules that loaded stay active | Read the engine's error in the banner and in **System › Health › Subsystems** (`firewall`) |
| **Changes are off on this node** | This node's switch for kernel writes is off | Turn it on under **System › Settings › This node** |
| **No default rules** | There is no firewall policy object, so traffic no rule decides is allowed | Set the defaults with **Settings** on the Rules tab |

### A port forward works from outside but not from inside

- **Do:** turn on **NAT reflection** on the forward (**Policy › NAT &
  port forwarding**); the **Port forward…** wizard does so by default.
  Then check the filter rule from the inside zone to the server and that
  the name resolves to the current address.
- **More:** [Why does my forward not work from inside?](../faq/why-does-my-forward-not-work-from-inside.md).

## Network access control (NAC)

### A device lands in the wrong VLAN or is rejected

- **Look at:** **Policy › Network access › Sessions**, click the device.
  **Why this role** lists the policies evaluated and the one that
  matched; the sheet shows the port, the scope and its mode, and the
  zone the device arrives in. **Every decision for this endpoint in
  Logs** opens its history.[^nac]
- **Do:** policies are checked in order and the first match wins: move
  or narrow the policy that matched. A role names a zone, and the VLAN
  comes from the zone's interfaces on that site and switch; a role that
  says *no VLAN on this site yet* has nothing to hand out there.
- **Then:** after a fix, **Re-authenticate** on the session makes the
  switch ask again. The Overview's **Recent rejects with the reason**
  lists rejects.

### A switch or access point gets no answer

- **Look at:** **Policy › Network access › RADIUS clients** and
  **Settings** (the **Engine** card), and **System › Health** for
  *network access (FreeRADIUS)*.
- **Check:**
  1. The client's **Source addresses** cover the address its requests
     come from: the firewall accepts RADIUS (1812 and 1813/UDP, 2083/TCP
     for RADIUS over TLS) only from those addresses.[^radius]
  2. The **Shared secret** is the same on both sides, and the switch
     sends a Message-Authenticator: Testudo requires one.
  3. On an HA pair the switch sends to the pair's shared address: only
     the active node answers.
  4. FreeRADIUS runs: a failed engine names `/var/log/testudo-radius/radius.log`.

![RADIUS clients: the switches and access points that ask Testudo, here still empty](images/network-access-clients.png)

### Everyone gets on although a policy should reject them

- **Why:** the scope is in **Monitor** (or **Off**). Monitor never
  refuses a device; it records what Enforce would have done.
- **Look at:** **Settings › Where network access applies** for the
  mode, and the Overview's **Monitor: what would have happened**.
- **Do:** when the would-have list is right, switch the scope to
  **Enforce**. Nothing switches by itself.
- **More:** [What does Monitor mode do in network access?](../faq/what-does-monitor-mode-do-in-network-access.md).

## Privileged access

| You see | Why | What to do |
| --- | --- | --- |
| A request stays *pending* after approval, with an activation error | The requester has no WireGuard peer in the model and the policy is used from the VPN only; only HTTPS resources work without one[^pam] | Give the user a peer under **Network › VPN › Peers**, or add a **from** step with zones to the policy's workflow, then approve again ([Remote access VPN](remote-access-vpn.md)) |
| A rule between two hosts in one subnet does not hold | Their traffic never passes the firewall | Mark their bridge **Filter between ports**, or give them VLANs of their own ([FAQ](../faq/why-does-a-rule-between-two-hosts-in-one-subnet-not-hold.md)) |
| *No policy allows this request* | No access policy names the user or their groups for that resource | Add them to an access policy ([Privileged access](privileged-access.md)) |
| No **Approve** button on a request | It is your own request; nobody approves their own | Ask another approver ([Can I approve my own access request?](../faq/can-i-approve-my-own-access-request.md)) |
| The connection was cut and the grant shows *expired* | The grant's time ran out; its rules and live connections are removed | Request access again; **Window** shows the time left of an active grant |
| The connection was cut and the grant shows *waiting* | Another grant of yours became active: one resource at a time, privileged access never combines networks | Revoke the newer grant, and this one is back ([Can I have access to two resources at once?](../faq/can-i-have-two-access-grants-at-once.md)) |
| No **Request access** card | Your role may not request | Ask an administrator for a role or group that may |

## VPN

### A WireGuard tunnel is up but nothing passes

- **Look at:** **Network › VPN › Peers**, the **Handshake** column. The
  interface can be up while the tunnel is dead; the age of the last
  handshake is what counts: WARN after 180 s (with keepalive), ERROR
  after 300 s, CRITICAL when never established.
- **Do:** never established: the path to the listen port. Packets
  arrive but no handshake: the keys and the endpoint (make a new peer
  configuration if in doubt). Handshake but no traffic: the peer's
  allowed IPs, then the rules and grants for its user.
- **More:** [A WireGuard peer has no handshake](../operations/runbooks/wireguard-no-handshake.md),
  [My WireGuard interface is up: why is the tunnel dead?](../faq/my-wireguard-interface-is-up-why-is-the-tunnel-dead.md).

### An IPsec tunnel does not come up

- **Look at:** **Network › VPN › IPsec**: the **Tunnel** column says
  whether IKE is established and the tunnel is up.
- **Do:** compare the peer address, identities, pre-shared key and
  proposals with the other side. `/var/lib/testudo/ipsec/charon.log` and
  `journalctl -u testudo-ipsec` show the negotiation. A change that rolls
  back with a refused check of charon's files is an AppArmor profile
  (below).
- **More:** [Connect a site with IPsec](../how-to/connect-a-site-with-ipsec.md).

## DHCP and DNS

- **A change to DHCP, DNS, NTP or IPsec rolls back with a refused
  configuration check** that names a file under `/run/testudo-svc`:
  usually an AppArmor profile that was not reloaded. `dmesg | grep
  DENIED` names it. See [A service's configuration check is refused](../operations/runbooks/service-check-refused.md).
- **A name points at the old address:** open the entry under **Network ›
  DNS › Dynamic DNS**; its sheet says whether the provider refused it,
  the tries back off, or caches still hold the old answer. See
  [My name points at the old address](../faq/my-name-points-at-the-old-address.md).

## Health

![Health subsystems: each with its state, restarts and the last error or what it needs](images/health-subsystems.png)

- **The node shows *degraded* in the top bar:** at least one subsystem
  is not *ok*.[^health] Open **System › Health › Subsystems** and sort by
  **State**; **Last error or what it needs** says why.
- **A subsystem is degraded or failed:** follow its text. Examples:
  `firewall` with the engine's error (see Firewall above),
  `dynamic-dns` when a published address is stale, the consistency check
  when the model disagrees with the network (**Objects › Hosts & groups ›
  Consistency**), FreeRADIUS with its log. Daemon logs:
  [Where are the logs of the managed daemons?](../faq/where-are-the-logs-of-the-managed-daemons.md).

The screenshots' demo node runs without privileges, so it shows
*degraded* and "rules not applied on this node". A real node with its
privileged helper should not.

## Alerts and anomalies

![Alerts: the worst first, with slow DNS and packet loss against their thresholds](images/alerts.png)

**Logs & monitoring › Logs › Alerts** lists the worst first;
**Anomalies** has the analyzers' findings. Each message names the target
and the threshold it crossed.[^analyzers]

- **Slow DNS** (`slow DNS for <name>: … (threshold 120ms)`) or a **DNS
  failure burst**: check the resolver under **Network › DNS** and its
  upstreams; **System › Diagnostics › Probes** runs a `dns` probe by
  hand.
- **Packet loss** (`packet loss on <target>: … over last 20 probes`):
  check the path to that target with **Probes** (`icmp`, `traceroute`),
  the **Errors** column under **Network › Interfaces**, and the gateways
  under **Network › Routing**. Loss on every target at once points at
  the uplink.
- **The thresholds** (packet loss 2 %, DNS 120 ms by default) are fields
  of **System › Settings › Node settings**, global, per site or per node.

## Cluster

- **The top bar says *Member without quorum*; changes are refused:** this
  member cannot reach a majority. It keeps running its last
  configuration; traffic flows. **System › Cluster & HA** says so too.
  Restore the links between members; if most voters are gone for good,
  follow [Lost quorum](../operations/runbooks/quorum-lost.md).
- **A site is cut off:** it runs its configuration read-only. An urgent
  local change is an emergency override, shown on the cluster page until
  someone resolves it there. See [A site cut off from the cluster](../operations/runbooks/site-cut-off.md)
  and [What happens to traffic when the cluster loses its majority?](../faq/what-happens-to-traffic-when-the-cluster-loses-its-majority.md).
- **keepalived or conntrackd down on an HA pair:** [HA daemons not running](../operations/runbooks/ha-daemons.md).

## Log export to a SIEM fails

![Log export: one export over TLS, not connected, with the error of the last attempt](images/log-export.png)

- **Look at:** **System › Settings › Log export**, the **Sending**
  column: *connected* or *not connected*, how many records were sent and
  dropped, and the last error (such as `dial tcp …`).
- **Why:** records wait in a bounded queue; while the collector is away
  the oldest are dropped and counted, and Testudo connects again with a
  backoff.[^logexport]
- **Do:** check the **Collector** (`host:port`), the **Transport** the
  collector listens on, and for TLS the **CA certificates** and **Server
  name**. **Diagnose connectivity** shows whether the path is open.
- **More:** [How do I send logs to my SIEM?](../faq/how-do-i-send-logs-to-my-siem.md),
  [Send logs to a SIEM](../operations/logs-and-siem.md).

## The IPS stopped

- **What happens:** by default traffic passes uninspected while Suricata
  is down or cannot keep up. With **Fail closed** on the IPS policy
  (**Policy › Threat prevention › IPS policy**) it is dropped instead.
- **Do:** `journalctl -u testudo-ips` and `/var/lib/testudo/ips/eve.json`
  on the node.
- **More:** [What happens to traffic when the IPS stops?](../faq/what-happens-to-traffic-when-the-ips-stops.md).

## Collect information for support

- **Version:** hover over the node name in the top bar (it says
  *Testudo* and the build); the sign-in page shows it too, and **System ›
  Cluster & HA** lists each member's **Build**.
- **Health:** **System › Health › Subsystems**; **Export** saves the
  table.
- **What changed:** **System › Changes › Change history** (who changed
  what, before and after) and **Audit log**.
- **The connection:** **System › Diagnostics › Diagnose connectivity**
  for the path; **Captures** records packets on an interface with a
  filter, and its **File** column gives the capture file's path on the
  node. A connection row's menu offers **Capture this connection**.
- **From the host:** `journalctl -u testudo` for Testudo and its helper;
  `testudo doctor` runs a layered connectivity check and prints the
  first layer that fails. Incident bundles are written to
  `/var/lib/testudo/incidents/`.

## Related

- [Getting started with the console](getting-started.md): how a change is
  applied, confirmed and rolled back.
- [Runbooks](../operations/runbooks/index.md) and [FAQ](../faq/index.md).
- [Overview and health](overview-and-health.md),
  [Logs, alerts and anomalies](logs-alerts-and-anomalies.md),
  [Diagnostics](diagnostics.md).

# Citations

- `confirm`: [Applying, confirming and rolling back a change](https://github.com/dateo/testudo/blob/main/internal/web/assets/config.js)
- `rules`: [The Firewall rules page](https://github.com/dateo/testudo/blob/main/internal/web/assets/rules.js)
- `nac`: [The Network access page](https://github.com/dateo/testudo/blob/main/internal/web/assets/nac.js)
- `radius`: [The firewall renderer, RADIUS clients included](https://github.com/dateo/testudo/blob/main/internal/fwrender/render.go)
- `pam`: [Privileged access](https://github.com/dateo/testudo/blob/main/internal/pam/pam.go)
- `health`: [The node's identity and health badge](https://github.com/dateo/testudo/blob/main/internal/engine/loginid.go)
- `analyzers`: [The anomaly analyzers](https://github.com/dateo/testudo/blob/main/internal/analyzers/analyzers.go)
- `logexport`: [The log exports](https://github.com/dateo/testudo/blob/main/internal/logexport/logexport.go)

[^confirm]: Applying, confirming and rolling back a change
[^rules]: The Firewall rules page
[^nac]: The Network access page
[^radius]: The firewall renderer, RADIUS clients included
[^pam]: Privileged access
[^health]: The node's identity and health badge
[^analyzers]: The anomaly analyzers
[^logexport]: The log exports
