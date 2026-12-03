---
type: Design Rule
title: "FormField"
description: "Label above the control, help or error below; every form in side sheets, wizards and dialogs uses it."
status: stable
tags: [development, design-system, design-rule]
timestamp: "2026-11-24T10:57:35Z"
generated: { by: docs-agent/1, at: 2026-11-24T10:57:35Z }
---

# FormField

Label above the control, help or error below; every form in side sheets, wizards and dialogs uses it.

- Label in `label` style, sentence case, no colon; "(optional)" for optional fields instead of asterisks on required ones.
- Controls: `input`, the `ObjectPicker` for any reference, a select for short closed lists (verdict, logging, protocol). All `control-h` tall, `radius-md`.
- **Validation** after the field loses focus, then as you type: red border plus `err` text saying what is wrong and what is allowed. Server errors land on the field they belong to.
- Help text (`help`) only where the label cannot say it. No paragraphs above forms.
- Group related fields in a row (verdict and logging); progressive disclosure for rare settings ("Advanced: …" names what is inside).
- Accept what admins type: IPv4 with subnet mask or CIDR, port ranges with "-" or ":", FQDNs, MACs with ":" "-" or ".", upper or lower case.
