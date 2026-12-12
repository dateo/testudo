---
type: How-to
title: "Privileged access: request, approve and revoke"
description: "Privileged access management (PAM) in the console: resources and access policies, just-in-time requests, approval by someone else, active grants, revoke, break-glass and the access-event log."
status: draft
tags: [user-guide, pam, privileged-access, zero-trust, access-grant]
sources:
  - id: pam
    resource: "https://github.com/dateo/testudo/blob/main/internal/pam/pam.go"
    title: "Privileged access"
  - id: page
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/assets/app.js"
    title: "The Zero-trust access page: requests and grants"
timestamp: "2026-12-04T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-12-04T00:00:00Z }
---

# Privileged access: request, approve and revoke

Testudo's privileged access management (PAM) gives administrators access
to a server only when they need it, for a limited time, approved by
someone else and recorded. Nobody holds standing access to a database
or a hypervisor: they ask, an approver says yes, the firewall opens the
way for that person's VPN devices only, and closes it again on its own.
In the console it is **Policy › Zero-trust access**.[^page] The background
is in [privileged access](../architecture/privileged-access.md).

## The page

| Tab | What it is for |
| --- | --- |
| **Overview** | Active grants, waiting requests, break-glass grants in force, and what ends in the next 24 hours |
| **Grants** | The **Request access** form and every request with its state: *pending*, *active*, *denied*, *expired*, *revoked* |
| **Resources** | The targets: an SSH or RDP server, an HTTPS service or a network |
| **Access policies** | Who may ask for a resource, for how long at most, and whether a request needs an approver and a second factor |

![Zero-trust access overview: active grants, the request queue and grants ending soon](images/zero-trust-overview.png)

The requester reaches a resource through their WireGuard peer, or, for a
policy [used from zones](#where-access-is-used-from), from their devices
in those zones. Without either, a person can be granted only HTTPS
resources, which are reached through the proxy
([Remote access VPN](remote-access-vpn.md)).[^pam]

## Describe a resource

**Resources** lists what can be asked for. At Brightwater the ERP
database, the file and backup servers are SSH resources, the jump host
is RDP, and the hypervisors' and switches' management networks are
network resources.

![Resources: SSH, RDP and network targets with their DNS names](images/zero-trust-resources.png)

1. On **Resources**, click **Create access resource**.
2. Choose the type, the target (an address, a network or a host object)
   and the port.
3. Click **Apply**.

An SSH or RDP resource can be reached by its name
(`erpdb01.corp.example`) once a grant is active.

### Several hosts as one resource

A network resource can open more than one target. Under **More
targets**, name hosts, host groups, aliases, or typed addresses and
networks such as `10.20.0.0/24`. At Brightwater, `erp-data` opens both
database hosts and the backup network on port 5432.

- A grant opens all the targets together. For [one at a
  time](#several-grants-at-once), the resource counts as one.
- Such a resource is reached at its targets' own addresses: it has no
  DNS names and no virtual address.
- Only network resources have more targets. A brokered SSH or RDP
  session, or a web application, has one target.

## Say who may ask

1. On **Access policies**, create a policy for one resource.
2. Build its **workflow**: the steps a person passes, in order. It
   starts with **who** (the users and groups that may ask) and ends with
   **grant** (the longest grant, `max_duration`, such as `4h`). In
   between, add the steps you need:
   - **signed in through**: the identity sources allowed, such as OIDC
     or LDAP;
   - **from**: the zones the access is used from;
   - **device**: the state of the phone the access is used from, as the
     Testudo app reports it (see [Device posture](#device-posture));
   - **time**: the days and hours the access may be used (see
     [Time windows](#time-windows));
   - **second factor**: a code at the time of asking;
   - **approval**: an approver's yes. Without it a request is granted at
     once.[^pam]
3. Optional: give a step a guard, **Only when**, so it applies only to
   people who sign in through certain sources. For example, a second
   factor only when signed in through `local` or `ldap`: people who sign
   in through OIDC bring their provider's second factor and skip it.
   Under **Otherwise**, the people the guard leaves out can get another
   check instead of skipping the step: for example an approval for
   everyone who does not sign in through `local`. The editor draws it
   beside the step.
4. Click **Apply**.

A workflow with no second factor or approval left on a person's path is
standing access for that person: the packet filter lets them in without a
request. With guards, one policy can be standing access for some people
and a request for others.

### Device posture

A **device** step lets only a paired phone in a given state through:
the system (`ios` or `android`; leave it empty when any system will
do), the oldest version of that system allowed, such as `17.4`, and whether it needs a screen lock, encrypted storage or
management. The Testudo app reports this state, signed with its device
key; a report older than the step's **longest report age** (1 hour if you
leave it empty) does not count.

- The step applies to everyone the policy names. It takes no guard.
- Access under it is used from the phone's own VPN peer only, so it
  cannot be combined with a **from** step. The same person's laptop gets
  nothing from the policy.
- Testudo checks the step again every few seconds while access lasts.
  When the phone falls below it, for example its report ages out, its
  connections to the resource are cut and the grant is logged as
  *paused*, with the reason. When the phone meets the step again, the
  grant is *resumed*.
- **Try it** in the editor judges the person's phones as they reported
  last.
- A resource reached through the web proxy (https) cannot be used under a
  device step: a browser reports no posture.

#### Posture from an MDM

The app reports what the phone says about itself. A modified app could
claim more than is true. If your company runs **Microsoft Intune** or
**Jamf Pro**, Testudo can take the phone's state from the MDM instead.
The MDM enrolled the phone and checks it against its own compliance
policies.

To set it up:

1. In the MDM, give Testudo read access.
   - Intune: register an app in Microsoft Entra ID. Give it the
     application permission `DeviceManagementManagedDevices.Read.All`,
     grant admin consent, and create a client secret.
   - Jamf Pro: create an API role with the privilege *Read Mobile
     Devices*, and an API client with that role and a client secret.
2. In Testudo, make a **password** credential with the client secret.
3. Under the *MDM connections* tab of *Zero-trust access*, make a
   connection:
   - Intune: the tenant ID, the application (client) ID and the
     credential.
   - Jamf Pro: the server URL (`https://…`), the client ID and the
     credential. Jamf Pro has no compliance verdict for phones of its
     own. To use **Compliant in the MDM**, name a smart group whose
     members count as compliant.
4. Use **Test** on the credential to check that Testudo can log in.
5. Deploy the Testudo app as a managed app, with an app configuration
   that sets the key `testudo.mdm_serial` to the device's serial number:
   - Intune: an app configuration policy for managed devices, value
     `{{serialnumber}}`.
   - Jamf Pro: App Config, value `$SERIALNUMBER`.

On the device step, turn on **Only as an MDM sees it**. Then only the
MDM's record counts, and two more checks become available:

- **Compliant in the MDM**: the MDM says the phone meets its policies.
- **Not jailbroken**: the MDM has not found the phone jailbroken.

How it works:

- The app sends the serial number with its signed report. Testudo looks
  it up in the enabled connections, at most every 5 minutes for one
  phone. The cluster's leader looks up every phone again every 15
  minutes, so a phone that falls out of compliance is paused within
  that time.
- The record counts only if its user is the phone's own Testudo user,
  by username or email. If two paired phones report the same serial
  number, neither gets the MDM's record.
- The age of an MDM record is the time the phone last contacted the
  MDM. If the MDM cannot be reached, the last record still counts until
  it is older than the step allows.
- Intune does not report whether a passcode is set. Require one in the
  Intune compliance policy and check **Compliant in the MDM** instead
  of **Screen lock**.

### Time windows

A **time** step opens the access only on some days between two times,
for example `mon` to `fri`, from `08:00` until `18:00`, in
`Europe/Berlin`.

- The time zone is required: every firewall of a cluster decides by it,
  whatever zone its own clock is in.
- An **Until** earlier than **From** runs past midnight: `fri` from
  `22:00` until `06:00` is open until Saturday 06:00.
- Leave **From** and **Until** empty for the whole day, and **Days**
  empty for every day.
- The step applies to everyone the policy names. It takes no guard.
- When the window closes, Testudo cuts the connections to the resource,
  and grants under the policy are *paused*; the person's phone gets a
  notice. When the window opens again, they resume. A request outside
  the window fails.

#### Holidays and company closures

Pick a **Holiday calendar** on the time step to keep the window shut on
public holidays and on your own closed days. Make the calendar under
the *Holiday calendars* tab of *Zero-trust access*; several policies can share it.

- **Regions** add the public holidays of `DE` (nationwide), a German
  state (`DE-BY`, `DE-NW`, …: nationwide days plus the state's own),
  `AT` or `CH`. Holidays of only part of a state, such as Assumption
  Day in parts of Bavaria, are not included: add them as closed days.
- **Closed** adds days such as `2026-12-24`, or ranges such as
  `2026-12-28..2027-01-01`.
- **Open** adds extra openings, such as a Saturday shift:
  `2026-12-12` for the whole day, or `2026-12-12 06:00-14:00`. An
  opening wins over the weekly window, holidays and closed days.
- An overnight window belongs to the day it opens: one that opens on a
  holiday stays shut after midnight too.
- If the calendar is deleted, the step stays shut until you pick
  another one or remove it.

### Resources that pause standing access

Tick **Pauses standing access** on a resource, and while a person's grant
to it is in force, their standing access is paused: the packet filter
stops rendering it and its live connections are cut. Their other grants
stay. DNS, DHCP and the portal keep working. New resources pause nothing;
a resource that was exclusive before the upgrade (not **May be
combined**) pauses standing access
([ADR 0045](../decisions/0045-grants-in-force-together.md)).

### One at a time

The grant step of a policy can name resources under **One at a time
with**. The policy's resource and those resources are then one at a time
for each person: see [several grants at once](#several-grants-at-once).

### Where access is used from

By default access is used from the people's VPN (WireGuard) devices
only. A **from** step in the workflow widens this to their devices in the zones you
name. Testudo ties a device to a person by 802.1X or RADIUS accounting,
by the captive portal, or by a WireGuard peer.

- A device with no known user never matches.
- One zone or several: a person in `lan` can reach a server in `dmz` or
  in `lan` itself.
- A grant under the policy follows it. A break-glass grant stays on the
  VPN.
- Names of resources are answered on the VPN only, so from a zone use
  the targets' addresses.

Between two hosts on the same segment the traffic does not pass the
firewall unless the segment is a bridge of the firewall marked **Filter
between ports**: see [Firewall rules](../features/policy/firewall-rules.md#hosts-on-one-segment).

![Access policies: each resource with the groups that may ask for it](images/zero-trust-policies.png)

## Request access

On **Grants**, the **Request access** card asks for:

1. the **resource**,
2. the **duration** in minutes (at most what the policy allows),
3. a **ticket / change ref**, optional,
4. a **justification** of a few words, required.

**Request** sends it. Without an approver in the policy the grant is
active at once; otherwise it waits as *pending*. A pending request of
your own can be taken back with **Withdraw**.

![Grants: requests waiting for approval, active grants with their time left, and a denied one with its reason](images/zero-trust-grants.png)

The Testudo app on a paired phone asks the same way and lists your
grants, *waiting* ones too
([pair a phone](users-groups-and-roles.md#pair-a-phone-with-the-testudo-app)).
It offers only the resources a policy lets you request.

## Open a session in the browser

With a **remote gateway** (**Remote gateways** tab), the Testudo console opens
an active SSH or RDP grant in the browser. You do not need an SSH client,
a key of your own or a VPN on that machine.[^session]

- **Managed**: the gateway runs guacd on the appliance, on loopback only.
  **Open session** on your active grant opens the session in its own tab.
  It shows the remote screen, the time the grant has left, and a
  **Clipboard** panel that works both ways.
- **External**: a Guacamole of your own. Testudo copies the resource's
  **Template** connection there for each grant, and **Open session**
  opens it in that Guacamole.

To make the appliance's gateway:

1. On **Remote gateways**, click **Create remote gateway**.
2. Choose **managed**. Turn on **Record sessions** and set the days to
   keep them, and a size cap if you want one.
3. Click **Apply**.

Only the grant's own user can open its session, and only while the grant
is in force. Testudo makes the connection itself, so the browser never
names a host or a login.

- **SSH** logs in as the resource's login with a key made for this
  session alone, certified by Testudo's SSH CA until the grant ends. The
  target must trust the CA (`TrustedUserCAKeys`, shown on **Grants**).
- **RDP** asks you for the password in the session. Testudo does not keep
  it.
- The session closes when the grant ends or is revoked, and after the
  gateway's idle timeout (15 minutes unless set).
- A grant has one session at a time, unless its access policy allows
  more (**Sessions per grant**). The gateway caps sessions per person
  (4) and per node (32).
- With recording on, each session is recorded under its grant.
  **Recordings** on a grant plays them back for anyone who may view
  access, and each playback is written to the audit log. Recordings past
  the gateway's retention are deleted every hour.

## Approve or deny

1. Open the request in the **Overview**'s request queue or on **Grants**.
2. Click **Approve**, or **Deny** with a reason the requester sees.

Nobody approves their own request, whatever their role: the console
shows no **Approve** on your own requests.[^pam]

When a grant is approved, Testudo renders firewall rules for the
requester's devices to the resource on every member of the cluster. The
**Window** column shows how long the grant has left; at the end the rules
go and live connections are cut. With an active SSH grant the requester
can **Sign SSH key** for exactly its window.

## Several grants at once

A person's grants are all in force at the same time: each opens its own
resource for its own time, beside their standing access
([ADR 0045](../decisions/0045-grants-in-force-together.md)).

A policy can make resources **one at a time** (the grant step's **One at
a time with**). Of a person's grants to those resources, the one in force
first holds:

- A later grant **waits**. It opens nothing, has no brokered session, and
  **Grants** and the app show it as *waiting*, with the grant it waits
  for and the policy.
- Its time does not run while it waits. When the grant in its way ends
  (it expires or is revoked), the waiting one comes into force, with its
  full time from then and a brokered session.

The access-event log records `waiting` when a grant has to wait and
`started` when it comes into force.

## Revoke a grant

1. On **Grants**, click **Revoke** on an active grant.
2. Give a reason and confirm.

Its rules are removed and its open connections are killed, not left to
time out.

## Break glass

**Break glass** is the emergency path for administrators: access without
a policy or an approver, for at most 4 hours.

1. Fill in the **Request access** card, with a justification.
2. Click **Break glass** and type `break glass` to confirm.

It raises a WARN alert and shows on the Overview, so it is never silent.

## The access-event log

Every request, approval, denial, revoke and expiry, every switch
between grants (`suspended`, `resumed`), and every console session
opened, closed or refused (`session_open`, `session_close`,
`session_refused`, with the target), is written to a hash-chained
access-event log, one chain per member (**Logs ›
Authentication & access**): an edited or deleted entry breaks the chain,
and the console says so. Each entry names the person who acted.

## Troubleshooting

| Symptom | Likely cause | What to do |
| --- | --- | --- |
| An approved request stays *pending* with an activation error | The requester has no WireGuard peer in the model, and the policy is used from the VPN only | Give the user a peer under **Network › VPN › Peers**, or add a **from** step with zones to the policy's workflow, then approve again |
| A grant used from a zone opens nothing from the desk | Testudo does not know who is at that device | Check **Identity**: the device must be tied to the user by 802.1X, RADIUS accounting or the captive portal |
| *No policy allows this request* | No access policy names the user or their groups for the resource | Add them to an access policy |
| *No policy allows this request*, but a policy names the user | Its device step fails: none of their phones reported a state that meets it lately | Open the policy, pick the person under **Try it**: the device step says why. Update the phone or open the Testudo app so that it reports again |
| A grant is logged as *paused* | The phone fell below the policy's device step, or the time step's window closed | Read the reason in the access log; the grant resumes once the phone meets the step again or the window opens |
| A device step with **Only as an MDM sees it** fails with *the Testudo app reports no serial number from an MDM* | The app gets no `testudo.mdm_serial` from its managed configuration | Deploy the app as a managed app with the app configuration of [Posture from an MDM](#posture-from-an-mdm) |
| It fails with *… gives serial … to …, not to …* | The MDM's user of the phone is not the Testudo user | Make the username or email the same in the MDM and in Testudo |
| It fails with *no MDM knows serial …* or *the MDM could not be asked* | The phone is not in the MDM, or the connection's ID, secret or permission is wrong | Check the phone in the MDM, and use **Test** on the connection's credential |
| *No policy allows this request* in the evening | The policy's time step is outside its window | Ask again in the window, or ask an administrator to widen it |
| *No policy allows this request* on a working day | The time step's holiday calendar closes the day (the access log says *closed: …*), or the calendar is missing | Ask an administrator for an extra opening in the calendar, or to fix the step's calendar |
| No **Approve** button | It is your own request | Ask another approver ([FAQ](../faq/can-i-approve-my-own-access-request.md)) |
| Connections were cut; the grant shows *expired* | Its time ran out | Request access again |
| The grant shows *waiting* | A policy makes its resource one at a time with a grant of yours in force | End the other grant, and this one comes into force with its full time ([FAQ](../faq/can-i-have-two-access-grants-at-once.md)) |
| No **Request access** card | Your role may not request | Ask an administrator for a role that may |
| **Open session** says *Not allowed* | The grant is not yours, has ended, or waits for another one | Open the session from your own active grant |
| It says *Too many sessions* | The grant's session is already open (in another tab), or you are at the gateway's per-person cap | Close the other session; ask for **Sessions per grant** in the policy if you need two |
| It says *The gateway does not answer* | guacd is not running on this node | **Overview › Health** has *remote-gateway*; `testudo-box-check` says whether guacd is installed and listening |
| An SSH session closes at once | The target does not trust Testudo's SSH CA, or the resource's login does not exist there | Add the CA line to the target's `TrustedUserCAKeys`; check **Login** on the resource |

More: [Troubleshooting](troubleshooting.md).

## Related

- [Grant just-in-time access](../how-to/grant-just-in-time-access.md): the
  same steps from the API and the CLI.
- [Zero-trust access](../features/policy/zero-trust-access.md), the feature.
- [Can I approve my own access request?](../faq/can-i-approve-my-own-access-request.md)
- [Does Testudo keep the passwords of target servers?](../faq/does-testudo-keep-the-passwords-of-target-servers.md)
- [Users, groups and roles](users-groups-and-roles.md): who is an approver.

# Citations

- `pam`: [Privileged access](https://github.com/dateo/testudo/blob/main/internal/pam/pam.go)
- `page`: [The Zero-trust access page: requests and grants](https://github.com/dateo/testudo/blob/main/internal/web/assets/app.js)
- `session`: [Console sessions through the remote gateway](https://github.com/dateo/testudo/blob/main/internal/web/remotesession.go)

[^pam]: Privileged access
[^page]: The Zero-trust access page: requests and grants
[^session]: Console sessions through the remote gateway
