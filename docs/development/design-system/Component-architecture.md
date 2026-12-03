---
type: Design Rule
title: "Component architecture"
description: "How components are built so they stay small as the console grows."
status: stable
tags: [development, design-system, design-rule]
timestamp: "2026-11-24T10:57:35Z"
generated: { by: docs-agent/1, at: 2026-11-24T10:57:35Z }
---

# Component architecture

How components are built so they stay small as the console grows. These rules adopt Vercel's composition patterns (vercel-labs/agent-skills, `composition-patterns`) for the vanilla console and for any React layer the console may adopt later; `components/index.d.ts` documents the API.

## Compose, don't configure
- **No boolean-prop growth.** A component gets at most two boolean options. When a third mode appears, split it into explicit variants instead of `isEditing`, `isWizard`, `isReadOnly`: `ViewSheet`, `EditSheet`, `WizardSheet`, each composing the parts it needs.
- **Compound components** for anything with regions: `SideSheet` = `SideSheet.Nav`, `.Header`, `.Tabs`, `.Body`, `.Footer`; `DataTable` = `.Toolbar`, `.BulkBar`, `.Table`, `.Footer`; `Wizard` = `.Steps`, `.Step`, `.Review`, `.Done`. The frame owns layout and behaviour (placement, focus, scroll); the caller fills the regions.
- **Children over render callbacks.** Pass content (nodes, sub-components) into regions; avoid `renderHeader`, `renderEmpty` style options. A region left empty is omitted (an empty Footer hides).
- **Explicit variants over modes.** `KpiTile` and `KpiTile.Link`, `Button` with `variant: "primary" | "default" | "ghost" | "danger"` as one enum, not four booleans. Variants match the guide's names exactly.

## State
- **Decouple state from UI.** Each data area has one store (rules, objects, logs, live snapshot) with a single interface: `{ state, actions, meta }`. Components read `state`, call `actions`, show `meta` (loading, error, updatedAt, stale). They never call the API or the live stream directly.
- **Lift state** to the nearest shared owner: the list and its SideSheet share the selection through the page store, not by reaching into each other.
- **Stores are replaceable.** The same component works with the live store, a fixture store for previews and tests, and a paused store (Pause on live tables). This is what keeps component previews in this guide honest.
- Business logic stays in the API (the TUI and CLI use it too); stores hold view state and cached data only.

## Contracts
- Every component documents its props or options in `components/index.d.ts` and its usage rules in its card here. A new component or variant is added to the guide before it is used in more than one place.
- Props name what they mean in the guide's vocabulary (`verdict`, `state`, `kind`, `scope`), never implementation words.
- Every component renders all its states (loading, empty, error, disabled, read-only) through the shared components, never its own variants of them.
