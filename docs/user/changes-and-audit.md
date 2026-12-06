---
type: How-to
title: "Changes, history and the audit log"
description: "System › Changes in the console: how a change is applied, confirmed or rolled back, change sets that apply several changes as one, the change history with Revert, and the audit log of who did what from where."
status: draft
tags: [user-guide, changes, audit, commit-confirm, rollback]
sources:
  - id: page
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/assets/config.js"
    title: "Change sets, history, audit log and the confirmation bar"
  - id: engine
    resource: "https://github.com/dateo/testudo/blob/main/internal/confapply/engine.go"
    title: "Applying, confirming and rolling back a change"
  - id: siem
    resource: "https://github.com/dateo/testudo/blob/main/docs/operations/logs-and-siem.md"
    title: "Send logs to a SIEM"
timestamp: "2026-12-04T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-12-04T00:00:00Z }
---

# Changes, history and the audit log

Every change in Testudo, from a firewall rule to a user's role, is a
record in the configuration's history: who made it, when, and the
values before and after. A change that could cut you off undoes itself
unless it is confirmed. **System › Changes** is where you prepare
several changes together, look back at what changed, undo it, and see
who did what.[^page]

## The page

| Tab | What it is for |
| --- | --- |
| Change sets | Changes prepared but not applied yet, to review and apply together |
| Change history | Every applied change, newest first, each with **Revert** |
| Audit log | Who did what and from where: sign-ins, permission decisions, applies |

## How a change is applied

Every form has two buttons: **Apply** and **Add to change set…**.
**Apply** puts the change live at once. What happens next depends on
what the change touches:[^engine]

1. **Nothing running changes** (a host's description, an adopted
   switch, a marked finding): the change applies directly. A message says
   *Change N applied directly: nothing running changes*, with **Undo**.
2. **Something running changes**, or the change touches who may sign in
   or the cluster: it applies with a **60-second confirmation**. This
   covers the firewall rules, routing, interfaces, DHCP, DNS and NTP, the
   IPS, high availability, IPsec, load balancing, WireGuard and early
   drop, and changes to users, groups, roles, API tokens, identity
   providers, sites, nodes, HA pairs and node settings. In a cluster
   every change waits for confirmation.

When a change waits, a bar at the top says *Applied. Confirming in 5 s
(rolls back by itself at … otherwise)*, with **Roll back now**. If the
page still reaches the firewall after those five seconds, that proves
the change has not locked you out, and the console confirms it for you
(*Change confirmed*).[^page]

If nothing confirms the change within 60 seconds, the firewall rolls it
back by itself. The rollback is a new record in the history, made by
`system:rollback`. The change is also rolled back if Testudo restarts
before it is confirmed, and if any part fails to apply or to come up
healthy afterwards: the previous configuration is restored.[^engine]

While one change waits for confirmation, no other change is accepted.
Confirm or roll back first.

## Prepare several changes as one

A change set holds changes without applying them, so related changes
(a new zone, its interface and its rules) go live together, in one
transaction and with one confirmation.

1. On **Change sets**, type a name in **Name of a new change set…** and
   click **Create**. You can also do it from any form: **Add to change
   set…** offers your sets and **Create and add**.
2. Make the changes in their forms with **Add to change set…** instead
   of **Apply**. While your sets hold changes, the header shows
   **Drafts · N changes**; its menu reviews each set.
3. Back on **Change sets**, tick the sets to apply, then:
   - **Review combined diff**: every change, whether it will need the
     confirmation and why, and the rendered configuration per part;
   - **Which connections would stop**: puts every connection open now
     to the policy as it would be, and lists those that would stop and
     those that would pass, with the rule before and after.
4. Optionally add a **Note for the history**, then click **Apply
   selected**. The confirmation works as above.[^page]

**Discard** drops a set without applying it; a set with several changes
asks you to type its name. A set that no longer fits the configuration,
because someone changed the same objects meanwhile, says *No longer
applies* and why.

![Change sets: no change sets yet, with the field to name one and the Create button](images/change-sets.png)

## See what changed and undo it

**Change history** lists the newest 50 records. Each shows its number
and type (such as `#159 commit`), the time, who made it and the note,
and a row per object: `create`, `update` or `delete`, the kind, the name
and, for an update, the fields that changed.[^page]

To undo one:

1. Click **Revert** on the record.
2. The dialog says how many object changes a new change will undo.
   Click **Revert**.
3. The revert is a new change: it applies like any other, with the
   confirmation if it touches what runs.

![Change history: Brightwater's latest commits, each with Revert: the log export siem, the certificate portal-corp-example, the authority brightwater-nac and the adopted network devices](images/changes.png)

A revert works only while nothing has touched the same objects since
that record; otherwise it is refused. Revert the later records first,
newest first. A revert shows in the history as its own record of type
`revert`.

## Read the audit log

**Audit log** shows the newest 300 entries with **Time**, **Who**,
**What**, **Detail** and **Result**.[^page] It names people, so only
administrators and the `auditor` role read it. The same goes for the
**Configuration & audit** and **Signed-in addresses** logs. `read-only`
and the other roles that read everything do not see it: the console
shows them neither the tab nor those log categories. A role of your
own reads it with `*:view.personal` or `system.*:view.personal`. Among
the entries:

- `login`: a sign-in, with its source (such as `local`), the role,
  whether a second factor was used, and the address it came **from**;
- `authz`: a permission decision: the action, whether it was allowed,
  the permission and the resource;
- `config_applied_direct` and the other apply entries: the history
  record a change became. The values before and after are in **Change
  history** under that record number.

A result other than `ok` shows in red.

![Audit log: sign-ins of testudo from 127.0.0.1, permission decisions, and the records 155 to 159 applied directly](images/audit-log.png)

Two more logs sit elsewhere:

- The **access-event log** of privileged access (requests, approvals,
  revokes) is hash-chained per member, so an edited or deleted entry
  shows: **Logs › Logs**, category **Authentication & access**
  ([Privileged access](privileged-access.md)).
- Privileged changes to the host itself are under **Logs › Logs**,
  category **Configuration & audit**.

The configuration's history is hash-chained too: every node checks the
chain hourly and alerts when it breaks, and `testudo config verify`
checks it by hand.[^siem] To keep the audit log outside the firewall,
send the `audit` and `config` categories to your SIEM
([Settings and integrations](settings-and-integrations.md)).

## Troubleshooting

| Symptom | Likely cause | What to do |
| --- | --- | --- |
| A change undid itself after a minute | Nothing confirmed it: the page lost the firewall, or the tab was closed | Make it again and keep the page open; see [Why did my change undo itself?](../faq/why-did-my-change-undo-itself-after-a-minute.md) |
| A save is refused: a change is waiting for confirmation | Another change, perhaps someone else's, is in its 60 seconds | Wait for it to be confirmed or rolled back |
| You locked yourself out and the change rolled back | That is the safeguard working | Fix the change so it keeps your access, then apply it again |
| You locked yourself out with a confirmed change | It was confirmed from another session before you noticed | See [Locked out](../operations/runbooks/locked-out.md) and [the FAQ](../faq/i-locked-myself-out-with-a-confirmed-change-how-do-i-get-back-in.md) |
| A change set says *No longer applies* | The same objects changed since it was made | Discard it and make the changes again |
| In a cluster a change cannot be confirmed yet | The rollout's canary has not applied it | Wait for the canary; see [Cluster and HA](cluster-and-ha.md) |

## Related

- [Getting started](getting-started.md): the first look at applying a
  change.
- [Can I edit the nftables rules by hand?](../faq/can-i-edit-the-nftables-rules-by-hand.md)
- [Firewall drift](../operations/runbooks/firewall-drift.md)
- [Back up and restore](../operations/backup-and-restore.md)
- Feature reference: [Changes](../features/system/changes.md)

# Citations

- `page`: [Change sets, history, audit log and the confirmation bar](https://github.com/dateo/testudo/blob/main/internal/web/assets/config.js)
- `engine`: [Applying, confirming and rolling back a change](https://github.com/dateo/testudo/blob/main/internal/confapply/engine.go)
- `siem`: [Send logs to a SIEM](https://github.com/dateo/testudo/blob/main/docs/operations/logs-and-siem.md)

[^page]: Change sets, history, audit log and the confirmation bar
[^engine]: Applying, confirming and rolling back a change
[^siem]: Send logs to a SIEM
