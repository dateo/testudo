---
type: Data Model Kind
title: "Holiday calendar (holiday_calendar)"
description: "HolidayCalendar is the days time steps of access policies stay closed on (public holidays of regions and dates of your own) and extra openings outside their weekly window; the kind's fields, validation, references and permissions."
tags: [model, configuration, holiday-calendar]
status: stable
timestamp: "2026-12-07T14:14:45Z"
resource: "testudo:model/holiday_calendar"
sources:
  - id: model
    resource: "https://github.com/dateo/testudo/blob/main/internal/model"
  - id: schema
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-07T14:14:45Z }
---

# Holiday calendar

HolidayCalendar is the days time steps of access policies stay closed on (public holidays of regions and dates of your own) and extra openings outside their weekly window.

| | |
| --- | --- |
| Kind | `holiday_calendar` |
| API | [`/api/v1/holiday-calendars`](../api/holiday-calendars.md) |
| Console | `access/calendars` |
| Scopes | global, site, node |
| Permission | [`access.holiday_calendar`](../permissions/access.holiday_calendar.md) |
| AI | read, risk high |

# Schema

| Field | Type | Validation | Sensitivity | Field group | AI | Meaning |
| --- | --- | --- | --- | --- | --- | --- |
| `closed` | []string | max=128,dive,max=22 | none | general | read | Days of your own that close the time steps: a date (2026-12-24) or a range of dates (2026-12-23..2027-01-02). |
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
| `open` | []string | max=64,dive,max=22 | none | general | read | Openings outside the weekly window, which win over closed days: a date with hours (2026-12-12 06:00-14:00) or a date alone for the whole day. |
| `regions` | []string | max=8,dive,oneof=DE DE-BW DE-BY DE-BE DE-BB DE-HB DE-HH DE-HE DE-MV DE-NI DE-NW DE-RP DE-SL DE-SN DE-ST DE-SH DE-TH AT CH | none | general | read | The regions whose public holidays close the time steps: DE (the nationwide holidays), a German state such as DE-BY (its own as well), AT or CH (the days every canton keeps). |

# Citations

- `model`: [internal/model](https://github.com/dateo/testudo/blob/main/internal/model)
- `schema`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
