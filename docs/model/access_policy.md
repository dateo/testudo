---
type: Data Model Kind
title: "Access policy (access_policy)"
description: "AccessPolicy says who may request access to a resource and under which conditions; the kind's fields, validation, references and permissions."
tags: [model, configuration, access-policy]
status: stable
timestamp: "2026-12-12T14:53:40Z"
resource: "testudo:model/access_policy"
sources:
  - id: model
    resource: "https://github.com/dateo/testudo/blob/main/internal/model"
  - id: schema
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-12T14:53:40Z }
---

# Access policy

AccessPolicy says who may request access to a resource and under which conditions.

| | |
| --- | --- |
| Kind | `access_policy` |
| API | [`/api/v1/access-policies`](../api/access-policies.md) |
| Console | `access/policies` |
| Scopes | global, site, node |
| Permission | [`access.access_policy`](../permissions/access.access_policy.md) |
| AI | read, risk high |

# Schema

| Field | Type | Validation | Sensitivity | Field group | AI | Meaning |
| --- | --- | --- | --- | --- | --- | --- |
| `meta.created_at` | time.Time | - | none | meta | read | When the object was created; set by the server. |
| `meta.created_by` | string | - | none | meta | read | The person or process that created the object; set by the server. |
| `meta.description` | string | max=512 | none | general | read | Free text for people: what the object is for. Empty says nothing. |
| `meta.id` | string | required,uuid4 | none | meta | read | The object's identifier (a UUID), stable for its whole life; references and kernel rules name it. |
| `meta.labels` | map[string]string | max=32,dive,keys,objname,endkeys,max=128 | none | meta | read | Key and value pairs for grouping and filtering objects; Testudo itself reads none of them. |
| `meta.made_with` | *OwnerRef | omitempty | none | meta | read | MadeWith is the object this one was made with: the main object of a wizard's result (its NAT rule owns the filter rule that lets the traffic in), or what generated it. Empty for what people made. |
| `meta.made_with.id` | string | required,uuid4 | none | general | read | The identifier of the object named. |
| `meta.made_with.kind` | Kind | required,max=64 | none | general | read | The kind of the object named, such as nat_rule. |
| `meta.name` | string | required,objname | none | general | read | Unique per type; letters digits dot dash underscore. |
| `meta.overrides` | []Override | dive | none | scope | read | Values that replace the object's own fields at one site or node; empty means the same everywhere. |
| `meta.overrides.scope` | Scope | required,scope,ne=global | none | general | read | The site or node where the values apply. |
| `meta.overrides.values` | map[string]interface {} | required,min=1 | none | general | read | The fields replaced there and their values, by JSON name. |
| `meta.scope` | Scope | required,scope | none | scope | read | Global or one site or one node. |
| `meta.updated_at` | time.Time | - | none | meta | read | When the object last changed; set by the server. |
| `meta.updated_by` | string | - | none | meta | read | The person or process that last changed the object; set by the server. |
| `meta.version` | int64 | min=0 | none | meta | read | Counts the object's changes; a write must name the version it read (If-Match). |
| `resource` | Ref[AccessResource] | required | none | general | read | The resource this policy lets people ask for. |
| `sessions` | int | omitempty,min=1,max=16 | none | general | read | How many console sessions one grant may have open at once through the managed remote gateway; empty is one. |
| `steps` | []AccessStep | required,min=2,max=16,dive | none | general | read | The workflow: checks that must all pass, in order, from who may ask to the longest grant. A step with a guard (when) applies only when the guard holds and is skipped otherwise. |
| `steps.calendar` | Ref[HolidayCalendar] | - | none | general | read | time: a holiday calendar whose closed days keep the window shut and whose extra openings open it. |
| `steps.compliant` | bool | - | none | general | read | device: the MDM says the device meets its compliance policies (ADR 0044); needs require_mdm. |
| `steps.days` | []string | max=7,dive,oneof=mon tue wed thu fri sat sun | none | general | read | time: the weekdays the access may start on (mon to sun); empty is every day. |
| `steps.disabled` | bool | - | none | general | read | A switched-off step is kept but not checked, for a test; who and grant cannot be switched off. |
| `steps.disk_encrypted` | bool | - | none | general | read | device: the device's storage must be encrypted. |
| `steps.else` | *ElseStep | omitempty | none | general | read | What the step checks instead for the people its guard leaves out: signed_in_through, second_factor or approval. Without it they skip the step. |
| `steps.else.sources` | []string | max=7,dive,oneof=local host oidc ldap radius tacacs saml | none | general | read | signed_in_through: the identity sources a person must sign in through. |
| `steps.else.type` | string | required,oneof=signed_in_through second_factor approval | none | general | read | The check instead: signed_in_through (an identity source), second_factor or approval. |
| `steps.end_time` | string | max=5 | none | general | read | time: when the window closes, HH:MM; empty is midnight at the end of the day, and a time before start_time runs into the next day. |
| `steps.everyone` | bool | - | none | general | read | who: every signed-in user, besides the users and groups named. |
| `steps.exclusive_with` | []Ref[AccessResource] | max=32 | none | general | read | grant: resources that are one at a time with this policy's and with each other: a person holds at most one grant in force of them, and a later one waits; its time starts when it comes into force. Empty: grants combine. |
| `steps.groups` | []Ref[Group] | max=64 | none | general | read | who: groups whose members may ask for the resource. |
| `steps.managed` | bool | - | none | general | read | device: the device must be under management (MDM), as the app sees it. |
| `steps.max_duration` | string | omitempty,duration | none | general | read | grant: the longest a grant lasts, for example 4h. |
| `steps.max_report_age` | string | omitempty,duration | none | general | read | device: how old the posture report may be; empty is 1h. |
| `steps.min_os_version` | string | max=32 | none | general | read | device: the oldest operating system version allowed, such as 17.4. |
| `steps.not_jailbroken` | bool | - | none | general | read | device: the MDM has not found the device jailbroken or rooted (ADR 0044); needs require_mdm. |
| `steps.os` | string | omitempty,oneof=ios android macos windows linux | none | general | read | device: the operating system the device must run; empty lets any system through. |
| `steps.require_mdm` | bool | - | none | general | read | device: only the posture an MDM connection reports counts, not the phone's own report (ADR 0044). |
| `steps.screen_lock` | bool | - | none | general | read | device: the device must have a passcode or screen lock. |
| `steps.sources` | []string | max=7,dive,oneof=local host oidc ldap radius tacacs saml | none | general | read | signed_in_through: the identity sources a person must sign in through, such as oidc or ldap. |
| `steps.start_time` | string | max=5 | none | general | read | time: when the window opens on those days, HH:MM; empty is 00:00. |
| `steps.time_zone` | string | omitempty,tzname | none | general | read | time: the IANA time zone the days and hours are in, such as Europe/Berlin. |
| `steps.type` | string | required,oneof=who signed_in_through from device time second_factor approval grant | none | general | read | What the step checks: who (the people), signed_in_through (their identity source), from (the VPN or zones), device (the posture the Testudo app reports), time (weekdays and hours), second_factor, approval, or grant (its longest duration). |
| `steps.users` | []Ref[User] | max=256 | none | general | read | who: users who may ask for the resource. |
| `steps.when` | *StepGuard | - | none | general | read | The step is checked only when its guard holds and is skipped otherwise; who and grant have no guard. |
| `steps.when.signed_in_through` | []string | max=7,dive,oneof=local host oidc ldap radius tacacs saml | none | general | read | The step applies only to people who sign in through one of these identity sources. |
| `steps.zones` | []Ref[Zone] | max=32 | none | general | read | from: the zones the access may be used from, by the devices Testudo ties to the person; without a from step, only their WireGuard peers (ADR 0041). |

# References

- `resource` (gives_access: gives access to)
- `steps.calendar` (closes_on: closes on the days of)
- `steps.exclusive_with` (one_at_a_time_with: is one at a time with)
- `steps.groups` (lets_in: lets in)
- `steps.users` (lets_in: lets in)
- `steps.zones` (matches_from: matches traffic from)

# Citations

- `model`: [internal/model](https://github.com/dateo/testudo/blob/main/internal/model)
- `schema`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
