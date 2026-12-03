---
type: Design Rule
title: "Product and company websites"
description: "testudo's product site and dateo.io follow the same tokens, logo rules and Taste rules as the console, with these additions for marketing pages."
status: stable
tags: [development, design-system, design-rule]
timestamp: "2026-11-24T10:57:35Z"
generated: { by: docs-agent/1, at: 2026-11-24T10:57:35Z }
---

# Product and company websites

testudo's product site and dateo.io follow the same tokens, logo rules and Taste rules as the console, with these additions for marketing pages. Build them with the Taste Skill (page kind: software) and pass its finish gate before release.

- **Kind**: software. The product's own subject leads: the real Testudo console as live HTML inside one app frame (a rule table with hit counts, the zone matrix, a Diagnose result), never a generic dashboard picture or loose UI fragments.
- **Hero**: the h1 says what Testudo is in plain words ("A firewall that shows you your network"), one sub-line for whom, one primary action (Download or Request a demo) and one secondary (Docs). The hero stands alone on the first screen and enters once on load.
- **One section per screen** at 1440 × 900: each section one or two screens tall, one idea each, 60–80 words outside the product UI.
- **Sections**, in this order unless the brief says otherwise: the product at work; policy and objects (rules, groups, policy sets); visibility (Sankey, topology, logs); network functions (routing, VPN, DHCP/DNS); operations (cluster, change sets, rollback); integrations with real vendor icons; pricing or editions; docs and community; footer with "Testudo is a product of dateo".
- **Effects**: at most one tech effect on the page (a subtle data-flow ground behind the hero or one diagram that pulses along the Sankey paths), and one or two dealt moments; everything else static.
- **Logos**: Testudo leads on its site with "by dateo" in the header lockup; dateo leads on dateo.io and shows Testudo with its own symbol in the product section. Never one merged mark.
- **Proof**: numbers only with their source (benchmark setup, hardware, version); customer logos only with permission; no invented quotes.
- **Check before release** at 1440, 1024, 768 and 390 wide: equal edges, no empty visual, every image renders, hover on every link and card, keyboard walk, contrast 4.5:1, copy lint clean.
