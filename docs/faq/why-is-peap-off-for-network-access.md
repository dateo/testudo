---
type: FAQ
title: "Why is PEAP off for network access?"
question: "Why is PEAP off for network access?"
description: "MSCHAPv2 inside PEAP can be cracked offline when a device trusts the wrong server; EAP-TLS cannot."
status: draft
tags: [faq]
sources:
  - id: wizards
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/assets/wizards.js"
    title: "The wizards"
timestamp: "2026-11-27T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T00:00:00Z }
---

# Why is PEAP off for network access?

**Short answer:** MSCHAPv2 inside PEAP can be cracked offline when a device trusts the wrong server; EAP-TLS cannot.

With PEAP and MSCHAPv2, a device that does not check the server's certificate can be lured to a fake access point, which captures an exchange that can be cracked offline. Testudo leaves PEAP off unless turned on in the settings, for devices without certificates.[^wizards]

**Read more:** [802.1X, EAP and MAC authentication](../explanations/8021x-and-eap.md).

# Citations

- `wizards`: [The wizards](https://github.com/dateo/testudo/blob/main/internal/web/assets/wizards.js)

[^wizards]: The wizards
