---
type: Overview
title: "Product principles"
description: "The rules that shape every part of Testudo: one model rendered into the system, changes confirmed or rolled back, observations resolved against the model, flows over packets, privilege separation and attributable actions."
status: draft
tags: [principles]
sources:
  - id: fwstage
    resource: "https://github.com/dateo/testudo/blob/main/internal/fwstage/stage.go"
    title: "The firewall stage and its drift check"
  - id: privsep
    resource: "https://github.com/dateo/testudo/blob/main/internal/privsep/"
    title: "The privileged helper"
  - id: vendor
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/assets/vendor/README.md"
    title: "The vendored front-end libraries"
  - id: oldreadme
    resource: "https://github.com/dateo/testudo/blob/main/docs/references/history/readme-before-prompt-18.md"
    title: "The README before prompt 18 (its design philosophy)"
timestamp: "2026-11-27T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T00:00:00Z }
---

# Product principles

1. **One model, rendered.** Every object of the network is in one
   replicated configuration model. The kernel and the daemons get their
   configuration rendered from it and are never the only copy: a drift
   check loads the model again, and nothing changes the system behind
   it.[^fwstage] See [the configuration pipeline](../architecture/config-pipeline.md).
2. **Confirm or roll back.** A change applies at once and rolls back by
   itself unless it is confirmed. A mistake that cuts you off undoes
   itself.
3. **Observations against the model, as of their time.** A flow, a lease
   or a scan result is resolved to the device, host and user that had the
   address then, not today. See [flows](../explanations/flows.md).
4. **Flows over packets.** Testudo keeps summaries of conversations and
   captures packets only on purpose, around an incident.[^oldreadme]
5. **Live first, replayable after.** What can be watched live can be
   replayed later from what was kept.
6. **Least privilege.** The engine runs without root; a small helper holds
   the privileges and does narrow, audited operations.[^privsep] Private
   keys, password hashes and secrets stay in the secret store, never in the
   model, the logs or the database. See [the security model](../architecture/security-model.md).
7. **Every action has a person.** Changes, grants and overrides name the
   human behind them, next to the process that carried them out.
8. **Self-contained.** One binary; the console loads nothing from the
   internet and works on isolated networks.[^vendor]
9. **Modular subsystems.** Collectors, analysers and stages talk through
   the event bus and the model; one can change without the others.
10. **Clear words.** The console names what an administrator manages, not
    how Linux does it; see the [vocabulary](../development/design-system/Vocabulary.md).

The name: *Testudo* is Latin for tortoise and the Roman shield formation,
a shell of interlocking shields without gaps; see [what the name means](the-name.md). Testudo is a product
**by dateo**.

# Citations

- `fwstage`: [The firewall stage and its drift check](https://github.com/dateo/testudo/blob/main/internal/fwstage/stage.go)
- `privsep`: [The privileged helper](https://github.com/dateo/testudo/blob/main/internal/privsep/)
- `vendor`: [The vendored front-end libraries](https://github.com/dateo/testudo/blob/main/internal/web/assets/vendor/README.md)
- `oldreadme`: [The README before prompt 18 (its design philosophy)](https://github.com/dateo/testudo/blob/main/docs/references/history/readme-before-prompt-18.md)

[^fwstage]: The firewall stage and its drift check
[^oldreadme]: The README before prompt 18 (its design philosophy)
[^privsep]: The privileged helper
[^vendor]: The vendored front-end libraries
