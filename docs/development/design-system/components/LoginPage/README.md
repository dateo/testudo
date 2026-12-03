---
type: Design Rule
title: "LoginPage"
description: "The sign-in page of the console: who you are signing in to, how, and under which terms, in one calm screen without decoration."
status: stable
tags: [development, design-system, design-rule]
timestamp: "2026-11-24T10:57:35Z"
generated: { by: docs-agent/1, at: 2026-11-24T10:57:35Z }
---

# LoginPage

The sign-in page of the console: who you are signing in to, how, and under which terms, in one calm screen without decoration.

**Layout.** Two panes from 1024px: a brand pane (5/12, `nav-bg`) and the form pane (7/12, `bg-surface`). Below 1024px one column: a 96px `nav-bg` band with the reversed lockup, then the form. The form column is at most 380px wide, vertically centred.

**Brand pane**, top to bottom:
- `testudo-horizontal-by-dateo-reversed.svg`, 64px high, top left. No animation, no ASCII art (that lives in the TUI).
- At the bottom, the **node identity** as a property list: node name, site, HA role with its health dot, version. This answers "am I on the right box?" before typing a password.
- The **login notice** (legal banner), configurable under System → Settings, shown only when set: a bold first line and at most three lines of text.

**Form pane**:
- Heading "Sign in" (`page-title` 24px) and "to <node name>".
- **Single sign-on first** when configured: one full-width button per provider ("Continue with Microsoft Entra ID"), the provider's real mark where licensing allows, otherwise `building-2` or `key-round`. Then the divider "or with a local account". When only SSO is allowed, the local form is hidden behind "Sign in with a local account" (for break-glass).
- **Username** and **password** (40px controls), password with a show/hide toggle and a Caps Lock warning in `warning`. Autofocus on username, or on password when the username is remembered.
- One **primary** button, full width: "Sign in". Busy state "Signing in…".
- Footer line: version, "Forgot password?" (only when self-service reset exists), Docs.

**Two-factor is a second step**, never an always-visible optional field: six single-digit boxes in `data` mono, paste fills all, auto-submit on the sixth digit, "Use a recovery code" and "Back". WebAuthn/passkey offered as the first choice where enrolled.

**Errors** sit above the fields in a `banner-danger` and say what happened and what is left: wrong credentials (with attempts remaining before the pause), account locked (until when, who can unlock), session expired ("Sign in again to continue; your unsaved changes are kept"), SSO failed (provider's reason). Never reveal whether a username exists.

**Behaviour.** Respect the light/dark setting of the browser; no theme switch on this page. Enter submits; the page works without JavaScript for the local form. After sign-in, return to the page the admin came from. Rate limiting and lockout are enforced server-side; the page only reports them.

**Don't**: show marketing copy, product claims, background photos or patterns, animated logos, the old "observability console" subtitle, or a remember-me checkbox that keeps sessions for days.
