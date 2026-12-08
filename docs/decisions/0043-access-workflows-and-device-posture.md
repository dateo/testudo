---
type: Architecture Decision
title: "ADR: access workflows, device posture and exclusive resources"
description: "An access policy becomes a linear workflow of checks (who, how they signed in, from which device in which state, with which factor, approved by whom), each of which may apply only when a guard holds (no second factor after OIDC, one after a local sign-in), checked again while the access lasts and drawn in a visual workflow editor; device posture comes from the Testudo client, and new resources are exclusive: while one is in use, the device reaches nothing else."
status: draft
tags: [pam, access, ztna, posture, identity, console]
timestamp: "2026-12-07T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-12-07T00:00:00Z }
---

# ADR: access workflows, device posture and exclusive resources

Status: **proposed 2026-12-07**. Decision 4 (exclusive resources) is
superseded by [ADR 0045](0045-grants-in-force-together.md): a resource
that was not combinable now pauses its holder's standing access, and
grants combine unless a policy makes them one at a time. It builds on
[privileged access](../user/privileged-access.md),
[ADR 0023](0023-identity-rules.md) (identity rules),
[ADR 0040](0040-pam-one-resource-at-a-time.md) (one resource at a time),
[ADR 0041](0041-access-from-zones-and-many-targets.md) (access from zones)
and [ADR 0042](0042-ios-app.md) (the iOS app).

## Why

Zero-trust access means that every condition must hold, for the whole
time the access lasts. For example: *the person is in the group
`db-admins`, signed in through OIDC or LDAP, with a second factor, from a
managed device with macOS 15.2 or later. Somebody else approves. While
they use the database, they reach nothing else.*

An access policy can say part of this today:

| Condition | Today |
| --- | --- |
| Who: users, groups, everyone | yes |
| Second factor, approval, longest grant | yes |
| Where from: VPN or zones | yes (ADR 0041) |
| How they signed in (OIDC, LDAP, …) | no; `User.source` exists, but no policy reads it |
| Device state (OS version, managed, disk encrypted, …) | no |
| Checked again while the access lasts | no; checked only at the request |
| A, but nothing else | grants only (ADR 0040); standing access stays |
| Built in the console | flat form; the conditions are not readable as a flow |

The inventory knows an `os_family` per device, but only from nmap, DHCP
fingerprints, LLDP and TTL. A device can fake these. They are guesses,
not evidence, so they must never let anybody in.

## Decisions

1. **An access policy is a workflow of steps.** A policy keeps its
   resource and gets an ordered list `steps`. Every step is one check of
   a fixed type. All steps must pass, in order. The first one that fails
   stops the request and names itself in the access log. There are no
   branches and no OR between steps. A second path to the same resource
   is a second policy, so every policy reads as one sentence.

   | Step | Checks | Replaces |
   | --- | --- | --- |
   | `who` | users, groups, everyone | `users`, `groups`, `everyone` |
   | `signed_in_through` | identity sources (`oidc`, `ldap`, `saml`, …), optionally one provider | new |
   | `from` | VPN, or zones (ADR 0041) | `from_zones` |
   | `device` | posture rules, see 2 | new |
   | `second_factor` | a factor at the time of asking, optionally no older than N minutes | `requires_mfa` |
   | `approval` | approvers (users or groups), how many, never the requester | `requires_approval` |
   | `time` | weekdays and hours, time zone | new |
   | `grant` | longest grant, exclusive or not (see 4) | `max_duration` |

   The old fields migrate into steps once, through the model's normal
   upgrade path. Nothing reads them afterwards (no compatibility layer).

   **A step can apply only when something holds.** Every step except
   `who` and `grant` may carry a guard, `when`. It reads facts that are
   known before the step runs: the identity source and provider, the zone,
   the posture source and the device's managed state. A step whose guard
   does not hold is *skipped*, not failed, and the access log says so.
   For example:

   ```yaml
   steps:
     - who: { groups: [db-admins] }
     - signed_in_through: { sources: [oidc, ldap, local] }
     - second_factor: {}
       when: { signed_in_through: [local, ldap] }   # OIDC brings its own MFA
     - device: { os: macOS, version: ">= 15.2", managed: true }
     - approval: { groups: [db-owners] }
     - grant: { max_duration: 4h }
   ```

   The order stays linear. A guard can only skip its own step, or give
   the people it leaves out one other check in its place (its otherwise
   branch, delivery item 6); it cannot jump or loop. A guard joins its conditions
   with AND, and a list in one condition means any of its values. This
   covers "OIDC without a second factor, local sign-in with one". It still
   lets every request be read top to bottom.

2. **Device posture comes only from sources that vouch for it.** A
   `device` step holds rules such as `os = macOS, version >= 15.2`,
   `managed = true`, `disk_encrypted = true`, `firewall_on = true`, and a
   longest age for the posture report. A posture source sets these
   attributes:
   - **The Testudo client, first.** The iOS app (ADR 0042) and later desktop
     clients report posture, signed with the device key that they paired.
     This is the only posture source of the first release.
   - **MDM, later.** Intune, Jamf and others, through external data
     (ADR 0032). The device would be matched by serial number, by MAC
     address or by the certificate that 802.1X used. This needs a decision
     of its own.

   Inventory guesses (nmap, DHCP fingerprint, TTL) are shown next to the
   posture, but no step reads them. A device without a report that is
   fresh enough fails the step.

   As delivered, the step checks `os` (empty lets any system through),
   `min_os_version` (only with an `os`),
   `screen_lock`, `disk_encrypted`, `managed` and `max_report_age`
   (default 1 h). `firewall_on` waits for a desktop client. The values
   are what the app reports about its own phone; the device key vouches
   that the report comes from the paired phone and was not replayed, not
   that the phone tells the truth. The app sends the report to
   `POST /api/v1/me/devices/current/posture`, signed over the report's
   values and the time, one per line, so that the JSON encoder does not
   matter (2 minutes of clock skew, each signature once).
   The node keeps the latest report per device in the replicated store
   and forgets it when the phone is unpaired.

   Two limits follow from where a report can come from:
   - **No guard on a device step.** It applies to everyone the policy
     names; a guard would let a person skip it by how they signed in.
   - **VPN only.** Only the WireGuard peer of a paired phone carries a
     report, so a device step cannot be combined with a `from` step, and
     only the phone's own peer passes it: the same person's laptop does
     not.

   The packet filter enforces the step. A rule of a policy with a device
   step lists the phones' peers of the people it names and also needs
   the source address in the policy's gate set (`gs4_…`/`gs6_…`). The
   engine fills that set with the peers whose phone's latest report meets
   the step now. A grant under such a policy uses the same set. The web
   proxy (https resources) has no packet filter rule behind it and a
   browser session reports no posture, so it lets nobody in under a
   device step.

3. **Checked again while the access lasts.** The engine evaluates every
   active grant and every standing access again when their inputs change:
   a posture report, a group change from the directory, the device's
   zone, the time window. When a step fails, the access is *paused*: its
   rules stop rendering and its connections are cut, as for a waiting
   grant in ADR 0040. When the step passes again before the grant ends,
   the access resumes. The access log records `paused` and `resumed`,
   with the step that failed.

4. **Exclusive resources, on by default.** A resource is exclusive
   unless it is marked **May be combined** (`combinable`). The zero value
   is exclusive, so new resources are; the upgrade to schema 7 marks
   existing resources combinable, so it cuts no sessions. An exclusive
   resource extends ADR 0040 to standing access. While a person's grant
   to it is in force, their devices reach nothing else through Testudo: no
   other grant, no standing access, and the live connections of their
   standing access are cut. They keep DNS, DHCP and the portal. A
   combinable resource keeps the rule of ADR 0040: one grant in force, and
   standing access stays.

5. **A visual workflow editor in the console.** The policy editor is a
   canvas. It draws the workflow as a flow from the person to the
   resource:

   `who → signed in through → from → device → second factor → approval → grant`

   - Every step is a node. Steps are dragged in from a palette and moved
     along the flow; the canvas keeps them in one line, because the
     order is the model.
   - A step with a guard is drawn with a bypass edge around it, labelled
     with its guard: *"signed in through OIDC: skip"*. So the canvas shows
     every path a request can take, while the model stays a list.
   - Every node shows its condition as a sentence, for example *"macOS
     15.2 or later, managed, report under 1 h"*. Clicking it opens its
     settings and guard beside the canvas.
   - Steps can be switched off for a test; they are drawn dashed.
   - One person's path is lit up live: which steps passed, were skipped
     or failed, taken from the access log of their last request.
   - **Try it** runs the workflow for a chosen person and device against
     the live model. It lights the path on the canvas: which step passes,
     is skipped or fails, and why. It makes no grant.
   - The editor is a dedicated component, not the form generated from
     struct tags (ADR 0003). The steps stay plain model data, so the API,
     the TUI and the YAML import see the same thing.

## Delivery

1. **Workflow and exclusive resources** (schema 7): the steps `who`,
   `signed_in_through`, `from`, `second_factor`, `approval` and `grant`,
   guards on `signed_in_through`, `combinable`, and the person's path
   through the workflow in the access log. The identity source is the
   user's `source`, so a guard decides the same at a request and in the
   packet filter: a policy can be standing access for OIDC users and a
   request with a second factor for local ones.
2. **The visual workflow editor** and **Try it**
   (`POST /api/v1/access-policies/try`; the component is described in
   [WorkflowEditor](../development/design-system/components/WorkflowEditor/README.md)).
3. **Device posture** from the Testudo client: the `device` step, the
   signed posture report, and checking again while access lasts
   (decision 3). Every 5 seconds the grant loop judges the gate sets
   again. A report ages out, or a new one falls below the step: the set
   is reloaded, the phone's connections to the resource are cut, and
   each grant whose user has no phone that passes is logged as `paused`
   with the reason (for example *"ios 16.7 is older than 17.4"*), and as
   `resumed` when one passes again. A request under such a policy, and
   **Try it**, judge the person's phones as they reported last.
4. **Time windows**: the `time` step, with the re-evaluation of 3. It
   names `days` (`mon` to `sun`, empty for every day), `start_time` and
   `end_time` (`HH:MM`; an end before the start runs past midnight,
   counted from the day it opened) and a required `time_zone`. The zone
   is the step's own, not the node's, so every member of a cluster
   decides the same. Like the device step it takes no guard.
   - The gate set of a policy with a time step holds anyone
     (`0.0.0.0/0`, `::/0`) while the window is open and nothing outside
     it; with a device step too, the passing phones only inside the
     window. The rules keep listing their sources, so "anyone" opens
     nothing beyond them. A time step works from zones as well.
   - When the window closes, the set empties, the connections of the
     people the policy names to the resource are cut, and their grants
     under it are logged `paused` (*"outside its hours: mon, tue, wed,
     thu, fri 08:00-18:00 Europe/Berlin"*); they resume when it opens.
     The phone gets a *paused* notice and a push; only the cluster's
     leader logs the pause, so there is one per grant.
   - A request, **Try it**, the proxy and the name lookups judge the
     window at the moment they run.
5. **Holiday calendars**: a time step may name a `holiday_calendar`,
   a shared object (the *Holiday calendars* tab of *Zero-trust access*) with `regions`, `closed` and
   `open` dates.
   - `regions` are public-holiday regions computed in code: `DE` (the
     nationwide days), the German states `DE-BW` … `DE-TH` (nationwide
     days plus their own), `AT` and `CH` (only the days every canton
     keeps). Holidays of part of a state (Assumption Day in some
     Bavarian towns, Augsburg's Peace Festival) are not computed: add
     them to `closed`.
   - `closed` adds days (`2026-12-24`) or ranges
     (`2026-12-28..2027-01-01`); `open` adds openings on a day
     (`2026-12-12`, or with hours `2026-12-12 06:00-14:00`) that win
     over everything else, also on a day the weekly window does not
     cover.
   - A closed day keeps shut the window that opened on it, so an
     overnight window from a holiday stays shut after midnight, and one
     opening the evening before a holiday runs to its end.
6. **Otherwise branches** (2026-12-07): a guarded step may carry `else`,
   the check the people its guard leaves out get instead of skipping the
   step, such as a second factor for local sign-ins and an approval for
   everyone else:

   ```json
   {"type": "second_factor", "when": {"signed_in_through": ["local"]},
    "else": {"type": "approval"}}
   ```

   - The branch is one of `signed_in_through` (with `sources`),
     `second_factor` or `approval`: the checks a guard may lead to. It
     has no guard or branch of its own.
   - It needs a guard, differs from its step, and counts as that step
     type's one check in the workflow (rules `needs_guard`, `else_same`,
     `once`).
   - `Evaluate` runs it, so a request, standing access and **Try it**
     decide the same; its result carries `branch: "else"` and the
     branch's type, and the access log reads *"approval (otherwise)"*.
   - The editor draws the branch as a node of its own beside the step,
     on the bypass labelled *otherwise*; a guard without a branch reads
     *"if signed in through local"* on the step and *"otherwise: skip"*
     on the bypass. The panel sets it under **Otherwise**.
   - Tests: `TestWorkflowElse` (model) and the e2e spec *access workflow:
     an otherwise branch*.
   - A calendar that cannot be found closes the step (*"its holiday
     calendar is missing"*): it fails closed, like a missing zone.
     The reason of a closed day reads *"closed: Christmas Day (DE-BY)"*.

## Consequences

- One evaluator (`internal/pam`, with a pure function in
  `internal/model`) decides a request and every check after it, the same
  way on every member.
- Posture needs a client or an MDM. A site with neither cannot use
  `device` steps; the builder says why.
- Exclusive access can cut a person's other sessions, including standing
  access. The editor warns about this while the resource is exclusive.
- Tests that hold the rules: `TestWorkflowSteps` and `TestWorkflowRules`
  (model), `TestMigrateWorkflow` (schema 7), `TestAccessStepGuards` and
  `TestExclusiveResource` (rendering), `TestPoliciesByPath` and
  `TestExclusiveEndsStanding` (engine), `TestAccessTry` (API) and the
  journey `access-workflow.spec.mjs` (editor). Device posture adds
  `TestDeviceStep`, `TestDeviceStepRules` (model), `TestMobilePosture`
  (signed report), `TestAccessDeviceStep` (rendering),
  `TestPostureElements`, `TestJudgePosture` and `TestPoliciesDeviceStep`
  (engine) and `TestAccessTryDevice` (API). Time windows add
  `TestTimeStep`, `TestTimeStepRules` (model), `TestAccessTimeStep`
  (rendering), `TestJudgeGatesWindow` (engine), `TestAccessUnderGates`
  (proxy) and `TestPostureNotices` (notices). Holiday calendars add
  `TestEasterSunday`, `TestPublicHolidays`, `TestHolidayCalendarStep`
  and `TestHolidayCalendarRules` (model).
- OR between whole paths was considered and refused: a guard on a step
  covers the cases asked for, and a second path is a second policy. One
  step's otherwise branch (delivery item 6) is the exception: a check
  in place of a skip, on the same line.
- MDM as a posture source is deferred to its own decision.
