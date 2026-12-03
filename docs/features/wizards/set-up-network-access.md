---
type: Feature
title: "Wizard: Set up network access"
description: "Switches and access points ask Testudo who may join: their shared secret, the methods, registration and quarantine, started in Monitor."
status: draft
tags: [console, wizard]
sources:
  - id: wizards
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/assets/wizards.js"
    title: "The wizards"
timestamp: "2026-11-27T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T00:00:00Z }
---

# Wizard: Set up network access

Switches and access points ask Testudo who may join: their shared secret, the methods, registration and quarantine, started in Monitor.[^wizards]

# How it works

1. Start it from the page of a kind it makes, from [Network access](../policy/network-access.md), or from the search (Ctrl K).
2. Answer its steps; each says what it will make.
3. The review lists every object it creates or changes, with the impact, as one change set.
4. Create and apply: one change, confirmed like any other.

# What it makes

[radius_client](../../model/radius_client.md), [credential](../../model/credential.md), [nac_scope](../../model/nac_scope.md), [nac_policy](../../model/nac_policy.md), [nac_role](../../model/nac_role.md)

Every object of a run carries the wizard's name as a label and refers to the first one, so each shows the others among its references.

# Permissions

Creating each of them: [`nac.nac_policy`](../../permissions/nac.nac_policy.md), [`nac.nac_role`](../../permissions/nac.nac_role.md), [`nac.nac_scope`](../../permissions/nac.nac_scope.md), [`nac.radius_client`](../../permissions/nac.radius_client.md), [`objects.credential`](../../permissions/objects.credential.md). A user without them does not see the wizard.

# Citations

- `wizards`: [The wizards](https://github.com/dateo/testudo/blob/main/internal/web/assets/wizards.js)

[^wizards]: The wizards
