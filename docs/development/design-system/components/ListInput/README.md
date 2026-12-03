---
type: Design Rule
title: "ListInput"
description: "The input for every field that holds a list of typed values: ports, addresses, domains, servers, email addresses."
status: stable
tags: [development, design-system, design-rule]
timestamp: "2026-11-24T15:06:07Z"
generated: { by: docs-agent/1, at: 2026-11-24T15:06:07Z }
---

# ListInput

The input for every field that holds a **list of typed values**: ports,
addresses, domains, servers, email addresses. It replaces every "one per
line" text box (ADR P1, [../../policy/adr-policy.md](../../../../decisions/0024-policy.md);
the fields: [../../list-fields.md](../../list-fields.md)). Values that refer to
objects (hosts, services, groups) use the [ObjectPicker](../ObjectPicker/README.md)
instead.

- **Chips at once.** A value becomes a chip on Enter, comma, space or paste;
  a paste splits on new lines, commas, semicolons and spaces (an "address
  mask" pair and "a - b" stay one value).
- **Checked and normalised by the server's rule.** The schema names the
  value type (`list=port-range`) and the rule the server applies
  (`dive,portrange`); the component checks each value with the same rule
  (`internal/model/testdata/listvalues.json` holds both sides to the same
  good and bad values). It stores one form: `8000:8100` → `8000-8100`,
  `192.168.10.0 255.255.255.0` → `192.168.10.0/24` (the chip says "from
  255.255.255.0"), upper case → lower case, an IDN → punycode (the chip
  shows the name and the punycode).
- **Known values carry their name**: a port its service (`4500 IPsec NAT-T`),
  an address its host, a range "range".
- **A bad value stays**, red, with the reason under the field ("70000 is not
  a port. Ports are 1–65535; ranges like 8000-8100 are allowed.") and blocks
  saving. A value the server refuses is marked on its chip.
- **Duplicates go** with a note ("1 duplicate removed"); a paste reports what
  it did ("Pasted "53, 123, 500": 3 values, 0 invalid, 0 duplicates").
- **Suggestions** while typing: catalogue entries that start with the text,
  then the typed value "as typed".
- **Keyboard**: Backspace on the empty input removes the last chip; ← and →
  move between chips; Delete or Backspace removes the focused chip; Ctrl+V
  pastes many; ↑ ↓ and Enter pick a suggestion; Esc closes it.

## Variants

| Variant | When | Shape |
| --- | --- | --- |
| **ListInput** | a set of values | chips in a picker box |
| **OrderedList** | the service uses the order (DNS and NTP servers, RADIUS servers, IPsec proposals, search domains) | rows with a drag handle and their rank (Primary, Second, Third…); Alt+↑ ↓ moves a row; a note per row (its latency, say) |
| **KeyValue** | a map (`labels`, middleware settings, fence agent options) | two columns, Add and remove; a key appears once |
| **Large-list summary** | more than 20 values | the count, invalid values and duplicates removed, with **Edit list** (a panel docked right: search, "Invalid only", add, paste, import TXT or CSV, export), **Import** and **Export** |

## States

Empty (placeholder by type: "Add port or range…"), filled, invalid (red
border, the first three reasons under the field), read-only (no input, no
remove buttons), full (an ordered list at its `max` says "The list is full").

## Do and don't

- Do give every list field a type in the schema; a test refuses `widget=list`
  without `list=`.
- Do keep the server's rule the one rule; the console only mirrors it.
- Don't put references into a ListInput: hosts, services and groups are
  ObjectPicker fields.
- Don't wrap the list in a text box with "one per line"; a test refuses
  that text in the console.

Implementation: `internal/web/assets/components/list-input.js`
(`ListInput`, `OrderedList`, `KeyValue`, `check`, `split`), styles in
`forms.css`; the gallery's ListInput section shows every variant.
